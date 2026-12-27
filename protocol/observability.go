package protocol

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/conf"
	"github.com/ahwhy/yCmdb/metrics"
	"github.com/ahwhy/yCmdb/version"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcenter/apps/token"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
	"github.com/rs/xid"
)

var serviceStartTime = time.Now()

// unmatchedRoute 未匹配到任何 RESTful 路由时使用的指标标签。
// 使用固定值而不是真实 URL 路径, 避免 404 扫描等请求造成 Prometheus 标签基数爆炸。
const unmatchedRoute = "unmatched"

// statusRecorder 记录真实写出的 HTTP 状态码。
// go-restful 在路由匹配失败(404/405/415)时会把响应直接写到原始 ResponseWriter 上,
// 此时容器过滤器拿到的 *restful.Response 仍是默认的 200, 需要借助它拿到真实状态码。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(r.ResponseWriter).Hijack()
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

type statusRecorderKey struct{}

// withStatusRecorder 为后续处理链路注入状态记录器, 供访问日志过滤器读取真实状态码。
func withStatusRecorder(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		ctx := context.WithValue(r.Context(), statusRecorderKey{}, rec)
		next.ServeHTTP(rec, r.WithContext(ctx))
	})
}

// ActorFilter 从 mcenter 校验通过后的 token 中取出用户名, 注入到请求上下文,
// 供 store 层写入审计字段(create_by/update_by/detete_by)。
// 未开启认证的路由或未携带 token 时使用默认操作人 "system"。
func ActorFilter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	if v := req.Attribute(token.TOKEN_ATTRIBUTE_NAME); v != nil {
		if tk, ok := v.(*token.Token); ok && tk.Username != "" {
			ctx := store.WithActor(req.Request.Context(), tk.Username)
			req.Request = req.Request.WithContext(ctx)
		}
	}
	chain.ProcessFilter(req, resp)
}

// NewObservabilityFilter 记录 HTTP 访问日志与 Prometheus 指标。
// 应作为最外层过滤器注册, 以便鉴权失败(401/403)等响应也能被统计和记录。
func NewObservabilityFilter() restful.FilterFunction {
	log := zap.L().Named("http.access")
	return func(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
		start := time.Now()

		requestID := req.HeaderParameter("X-Request-Id")
		if requestID == "" {
			requestID = xid.New().String()
		}
		resp.Header().Set("X-Request-Id", requestID)

		chain.ProcessFilter(req, resp)

		duration := time.Since(start)
		method := req.Request.Method
		route := req.SelectedRoutePath()
		status := resp.StatusCode()
		if route == "" {
			route = unmatchedRoute
			if rec, ok := req.Request.Context().Value(statusRecorderKey{}).(*statusRecorder); ok && rec.status != 0 {
				status = rec.status
			}
		}

		metrics.HTTPRequestsTotal.WithLabelValues(method, route, strconv.Itoa(status)).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(method, route).Observe(duration.Seconds())

		user := ""
		if v := req.Attribute(token.TOKEN_ATTRIBUTE_NAME); v != nil {
			if tk, ok := v.(*token.Token); ok {
				user = tk.Username
			}
		}

		log.Infow("http request",
			logger.Field{Key: "request_id", Value: requestID},
			logger.Field{Key: "method", Value: method},
			logger.Field{Key: "route", Value: route},
			logger.Field{Key: "path", Value: req.Request.URL.Path},
			logger.Field{Key: "status", Value: status},
			logger.Field{Key: "duration_ms", Value: float64(duration.Microseconds()) / 1000.0},
			logger.Field{Key: "client_ip", Value: clientIP(req.Request)},
			logger.Field{Key: "user", Value: user},
		)
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := strings.TrimSpace(strings.Split(xff, ",")[0]); ip != "" {
			return ip
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// healthCheckFunc 健康检查依赖项探测函数, 返回 nil 表示正常。
type healthCheckFunc func(context.Context) error

// newHealthHandler 构建 /healthz 处理器, 探测失败时返回 503。
func newHealthHandler(check healthCheckFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		body := map[string]interface{}{
			"status":         "ok",
			"version":        version.Short(),
			"uptime_seconds": int64(time.Since(serviceStartTime).Seconds()),
			"checks":         map[string]string{"mysql": "ok"},
		}

		if err := check(ctx); err != nil {
			zap.L().Named("health").Errorw("health check failed",
				logger.Field{Key: "error", Value: err.Error()})
			body["status"] = "unavailable"
			body["checks"] = map[string]string{"mysql": "unhealthy"}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(body)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(body)
	}
}

// defaultHealthCheck 默认检查 MySQL 连通性。
// 注意首次调用时 GetDB 会带 5s 超时尝试建连, 之后复用连接池。
func defaultHealthCheck(ctx context.Context) error {
	db, err := conf.C().MySQL.GetDB()
	if err != nil {
		return err
	}
	return db.PingContext(ctx)
}

// newHTTPHandler 组合 /healthz、/metrics 与 RESTful 业务容器。
// /healthz 与 /metrics 不经过 mcenter 鉴权, 便于探针与 Prometheus 直接抓取;
// 生产环境应通过防火墙/反向代理限制 /metrics 的访问来源。
func newHTTPHandler(container http.Handler, check healthCheckFunc, metricsHandler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/healthz", newHealthHandler(check))
	if metricsHandler != nil {
		mux.Handle("/metrics", metricsHandler)
	}
	mux.Handle("/", withStatusRecorder(container))
	return mux
}

// registerDBMetrics 注册数据库连接池指标采集器。
func registerDBMetrics() {
	metrics.RegisterDBStats(func() sql.DBStats {
		db, err := conf.C().MySQL.GetDB()
		if err != nil || db == nil {
			return sql.DBStats{}
		}
		return db.Stats()
	})
}
