package store

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis"
	"github.com/infraboard/mcube/logger/zap"
)

// redisBackend 基于 Redis 的多实例共享缓存后端。
//
// 数据结构:
//   - 版本号: <prefix>version, 通过 INCR 原子递增; 所有实例共享同一版本号。
//   - 缓存项: <prefix><kind>:<hash>:<version>, TTL 由 [resource].cache_ttl_second 控制。
//
// 失效逻辑: 写入资源后 INCR version; 之后的读取都会带上新版本号, 自然命中不到旧 key,
// 旧 key 会在 TTL 到期后被 Redis 自动清理, 因此不需要 SCAN/DEL 大量 key。
type redisBackend struct {
	client     *redis.Client
	prefix     string
	versionKey string
	ttl        time.Duration

	logMu   sync.Mutex
	lastLog time.Time
}

func newRedisBackend(opts RedisOptions, ttl time.Duration) (*redisBackend, error) {
	addr := strings.TrimSpace(opts.Addr)
	if addr == "" {
		return nil, fmt.Errorf("redis addr is required")
	}
	if ttl <= 0 {
		ttl = 10 * time.Second
	}
	prefix := strings.TrimSpace(opts.Prefix)
	if prefix == "" {
		prefix = "ycmdb:resource:"
	}
	if !strings.HasSuffix(prefix, ":") {
		prefix += ":"
	}

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     opts.Password,
		DB:           opts.DB,
		DialTimeout:  opts.DialTimeout,
		ReadTimeout:  opts.ReadTimeout,
		WriteTimeout: opts.WriteTimeout,
		PoolSize:     opts.PoolSize,
	})
	if err := client.Ping().Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis %s error: %s", addr, err)
	}
	return &redisBackend{
		client:     client,
		prefix:     prefix,
		versionKey: prefix + "version",
		ttl:        ttl,
	}, nil
}

func (r *redisBackend) Name() string { return "redis" }

func (r *redisBackend) logError(op string, err error) {
	if err == nil || err == redis.Nil {
		return
	}
	r.logMu.Lock()
	defer r.logMu.Unlock()
	if time.Since(r.lastLog) < time.Minute {
		return
	}
	r.lastLog = time.Now()
	if l := zap.L(); l != nil {
		l.Named("resource-cache").Warnf("redis %s error: %s", op, err)
	}
}

func (r *redisBackend) Version() uint64 {
	val, err := r.client.Get(r.versionKey).Result()
	if err == redis.Nil {
		return 0
	}
	if err != nil {
		r.logError("get version", err)
		return 0
	}
	v, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func (r *redisBackend) Invalidate() uint64 {
	v, err := r.client.Incr(r.versionKey).Result()
	if err != nil {
		r.logError("invalidate", err)
		return 0
	}
	// 版本号 key 不需要过期, 避免过期后版本回落读到旧缓存
	_ = r.client.Persist(r.versionKey).Err()
	return uint64(v)
}

func (r *redisBackend) Get(key string) ([]byte, bool) {
	val, err := r.client.Get(r.prefix + key).Bytes()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		r.logError("get", err)
		return nil, false
	}
	return val, true
}

func (r *redisBackend) Set(key string, _ uint64, val []byte) {
	// key 已包含版本号, 旧版本的 key 不可达且会随 TTL 自动过期, 因此无需版本校验
	if err := r.client.Set(r.prefix+key, val, r.ttl).Err(); err != nil {
		r.logError("set", err)
	}
}

// Entries Redis 后端不维护本地条目计数, 返回 -1 表示不支持统计
func (r *redisBackend) Entries() int { return -1 }

func (r *redisBackend) Close() error { return r.client.Close() }
