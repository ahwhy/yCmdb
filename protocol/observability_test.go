package protocol

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/metrics"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcenter/apps/token"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestHealthHandler(t *testing.T) {
	okHandler := newHealthHandler(func(ctx context.Context) error { return nil })
	rec := httptest.NewRecorder()
	okHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"mysql":"ok"`) {
		t.Fatalf("checks missing: %s", rec.Body.String())
	}

	failedHandler := newHealthHandler(func(ctx context.Context) error { return errors.New("connection refused") })
	rec = httptest.NewRecorder()
	failedHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"unavailable"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "connection refused") {
		t.Fatalf("health check should not expose internal error details: %s", rec.Body.String())
	}

	// 只允许 GET/HEAD
	rec = httptest.NewRecorder()
	okHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz status = %d, want 405", rec.Code)
	}
	if rec.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("Allow header = %q", rec.Header().Get("Allow"))
	}
}

func TestHTTPHandlerRoutes(t *testing.T) {
	metrics.HTTPRequestsTotal.WithLabelValues("GET", "/demo/ping", "200").Inc()

	container := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Container", "1")
		w.WriteHeader(http.StatusTeapot)
	})
	h := newHTTPHandler(container, func(ctx context.Context) error { return nil }, metrics.Handler())

	// /healthz 走健康检查, 不进入业务容器
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Container") != "" {
		t.Fatalf("healthz routed wrong: code=%d header=%q", rec.Code, rec.Header().Get("X-Container"))
	}

	// /metrics 输出 Prometheus 指标
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ycmdb_http_requests_total") {
		t.Fatalf("metrics output missing ycmdb_http_requests_total")
	}

	// 其他路径进入业务容器
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/host/hosts", nil))
	if rec.Code != http.StatusTeapot || rec.Header().Get("X-Container") != "1" {
		t.Fatalf("business route not forwarded: code=%d header=%q", rec.Code, rec.Header().Get("X-Container"))
	}
}

func TestActorFilterInjectsActor(t *testing.T) {
	var got string
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/actor").Produces(restful.MIME_JSON)
	ws.Filter(func(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
		// 模拟 mcenter 鉴权中间件写入 token
		req.SetAttribute(token.TOKEN_ATTRIBUTE_NAME, &token.Token{Username: "alice"})
		chain.ProcessFilter(req, resp)
	})
	ws.Filter(ActorFilter)
	ws.Route(ws.GET("/whoami").To(func(req *restful.Request, resp *restful.Response) {
		got = store.ActorFromContext(req.Request.Context())
		_ = resp.WriteEntity(map[string]string{"actor": got})
	}))
	c.Add(ws)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/actor/whoami", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if got != "alice" {
		t.Fatalf("actor = %q, want alice", got)
	}

	// 未设置 token 时回退到 system
	got = ""
	wsNoAuth := new(restful.WebService)
	wsNoAuth.Path("/noauth")
	wsNoAuth.Filter(ActorFilter)
	wsNoAuth.Route(wsNoAuth.GET("/whoami").To(func(req *restful.Request, resp *restful.Response) {
		got = store.ActorFromContext(req.Request.Context())
	}))
	c2 := restful.NewContainer()
	c2.Add(wsNoAuth)
	c2.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/noauth/whoami", nil))
	if got != store.DefaultActor {
		t.Fatalf("actor = %q, want %s", got, store.DefaultActor)
	}
}

func TestObservabilityFilter(t *testing.T) {
	const route = "/obs/ping"

	c := restful.NewContainer()
	c.Filter(NewObservabilityFilter())
	ws := new(restful.WebService)
	ws.Path("/obs").Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/ping").To(func(req *restful.Request, resp *restful.Response) {
		_ = resp.WriteEntity(map[string]string{"ok": "true"})
	}))
	c.Add(ws)

	before := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", route, "200"))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/obs/ping", nil)
	req.Header.Set("X-Request-Id", "req-test-1")
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-Id") != "req-test-1" {
		t.Fatalf("X-Request-Id not propagated: %q", rec.Header().Get("X-Request-Id"))
	}

	after := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", route, "200"))
	if after != before+1 {
		t.Fatalf("request counter = %v, want %v", after, before+1)
	}
	if testutil.CollectAndCount(metrics.HTTPRequestDuration) == 0 {
		t.Fatalf("request duration histogram should record metrics")
	}

	// 未传 X-Request-Id 时自动生成
	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/obs/ping", nil))
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatalf("expected generated X-Request-Id")
	}
}

func TestObservabilityFilterUnmatchedRoute(t *testing.T) {
	c := restful.NewContainer()
	c.Filter(NewObservabilityFilter())
	ws := new(restful.WebService)
	ws.Path("/obs-unmatched").Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/ping").To(func(req *restful.Request, resp *restful.Response) {
		_ = resp.WriteEntity(map[string]string{"ok": "true"})
	}))
	c.Add(ws)
	// 与 apps.LoadRESTfulApp 一致: 根路径兜底, 让未匹配请求也进入容器过滤器
	fallback := new(restful.WebService)
	fallback.Path("/")
	c.Add(fallback)

	h := newHTTPHandler(c, func(ctx context.Context) error { return nil }, nil)

	before := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", unmatchedRoute, "404"))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/no-such-path/scan-12345", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body=%s", rec.Code, rec.Body.String())
	}
	after := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", unmatchedRoute, "404"))
	if after != before+1 {
		t.Fatalf("unmatched route metric = %v, want %v", after, before+1)
	}
}
