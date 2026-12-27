// Package metrics 统一管理 yCmdb 的 Prometheus 指标。
// 指标默认注册到 prometheus 全局 Registry, 通过 /metrics 暴露。
package metrics

import (
	"database/sql"
	"net/http"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTPRequestsTotal HTTP 请求总数(method/route/status)。
	// route 使用 go-restful 的路由模版(如 /yCmdb/api/v1/host/hosts/{id}), 避免标签基数膨胀。
	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ycmdb_http_requests_total",
		Help: "Total number of HTTP requests handled by the RESTful server.",
	}, []string{"method", "route", "code"})

	// HTTPRequestDuration HTTP 请求耗时(秒)。
	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ycmdb_http_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})

	// ResourceCacheHits 资源查询缓存命中次数。
	ResourceCacheHits = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ycmdb_resource_cache_hits_total",
		Help: "Total number of resource query cache hits.",
	})

	// ResourceCacheMisses 资源查询缓存未命中次数。
	ResourceCacheMisses = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ycmdb_resource_cache_misses_total",
		Help: "Total number of resource query cache misses.",
	})

	// ResourceCacheEntries 当前资源查询缓存条目数。
	ResourceCacheEntries = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "ycmdb_resource_cache_entries",
		Help: "Current number of entries in the resource query cache.",
	})

	// TaskCreatedTotal 已接受并启动的同步任务数。
	TaskCreatedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ycmdb_task_created_total",
		Help: "Total number of sync tasks accepted and started.",
	}, []string{"resource_type"})

	// TaskRejectedTotal 因并发限制被拒绝的同步任务数。
	// reason: global(全局并发已满) / secret(单凭证并发已满) / canceled(请求被取消)
	TaskRejectedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ycmdb_task_rejected_total",
		Help: "Total number of sync tasks rejected because of concurrency limits.",
	}, []string{"resource_type", "reason"})

	// TaskRunning 当前正在执行的同步任务数。
	TaskRunning = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "ycmdb_task_running",
		Help: "Number of sync tasks currently running.",
	})

	// TaskSyncDuration 同步任务执行耗时(秒)。
	TaskSyncDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ycmdb_task_sync_duration_seconds",
		Help:    "Sync task execution duration in seconds.",
		Buckets: []float64{1, 5, 15, 30, 60, 120, 300, 600, 1200, 1800},
	}, []string{"resource_type", "status"})

	// TaskQueueWait 同步任务等待并发槽位的耗时(秒)。
	TaskQueueWait = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "ycmdb_task_queue_wait_seconds",
		Help:    "Time a sync task waited for a concurrency slot in seconds.",
		Buckets: []float64{0.001, 0.01, 0.05, 0.1, 0.5, 1, 2, 5, 10},
	})
)

// Handler 返回 Prometheus 文本格式的 HTTP Handler。
func Handler() http.Handler {
	return promhttp.Handler()
}

var (
	dbStatsOnce sync.Once
)

// RegisterDBStats 注册数据库连接池统计指标采集器。
// provider 每次采集时被调用, 返回当前 *sql.DB 的统计信息; 多次调用只生效一次。
func RegisterDBStats(provider func() sql.DBStats) {
	if provider == nil {
		return
	}
	dbStatsOnce.Do(func() {
		prometheus.MustRegister(&dbStatsCollector{provider: provider})
	})
}

type dbStatsCollector struct {
	provider func() sql.DBStats
}

var (
	descDBOpen      = prometheus.NewDesc("ycmdb_db_open_connections", "Number of established connections to the database.", nil, nil)
	descDBInUse     = prometheus.NewDesc("ycmdb_db_in_use_connections", "Number of connections currently in use.", nil, nil)
	descDBIdle      = prometheus.NewDesc("ycmdb_db_idle_connections", "Number of idle connections.", nil, nil)
	descDBMaxOpen   = prometheus.NewDesc("ycmdb_db_max_open_connections", "Maximum number of open connections to the database.", nil, nil)
	descDBWaitCount = prometheus.NewDesc("ycmdb_db_wait_count_total", "Total number of times a connection had to wait.", nil, nil)
	descDBWaitDur   = prometheus.NewDesc("ycmdb_db_wait_duration_seconds_total", "Total time blocked waiting for a new connection in seconds.", nil, nil)
	descDBMaxIdle   = prometheus.NewDesc("ycmdb_db_max_idle_closed_total", "Total number of connections closed due to SetMaxIdleConns.", nil, nil)
	descDBMaxLife   = prometheus.NewDesc("ycmdb_db_max_lifetime_closed_total", "Total number of connections closed due to SetConnMaxLifetime.", nil, nil)
)

func (c *dbStatsCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- descDBOpen
	ch <- descDBInUse
	ch <- descDBIdle
	ch <- descDBMaxOpen
	ch <- descDBWaitCount
	ch <- descDBWaitDur
	ch <- descDBMaxIdle
	ch <- descDBMaxLife
}

func (c *dbStatsCollector) Collect(ch chan<- prometheus.Metric) {
	s := c.provider()
	ch <- prometheus.MustNewConstMetric(descDBOpen, prometheus.GaugeValue, float64(s.OpenConnections))
	ch <- prometheus.MustNewConstMetric(descDBInUse, prometheus.GaugeValue, float64(s.InUse))
	ch <- prometheus.MustNewConstMetric(descDBIdle, prometheus.GaugeValue, float64(s.Idle))
	ch <- prometheus.MustNewConstMetric(descDBMaxOpen, prometheus.GaugeValue, float64(s.MaxOpenConnections))
	ch <- prometheus.MustNewConstMetric(descDBWaitCount, prometheus.CounterValue, float64(s.WaitCount))
	ch <- prometheus.MustNewConstMetric(descDBWaitDur, prometheus.CounterValue, s.WaitDuration.Seconds())
	ch <- prometheus.MustNewConstMetric(descDBMaxIdle, prometheus.CounterValue, float64(s.MaxIdleClosed))
	ch <- prometheus.MustNewConstMetric(descDBMaxLife, prometheus.CounterValue, float64(s.MaxLifetimeClosed))
}
