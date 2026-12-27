package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/metrics"

	"google.golang.org/protobuf/proto"
)

// 资源查询缓存支持两种后端:
//   - memory: 进程内缓存(默认), 写入时递增本进程版本号并清空 map;
//   - redis:  多实例共享缓存, 版本号保存在 Redis 中(INCR), 任一实例写入后其他实例的
//     下一次读取就会拿到新版本号, 从而立即失效, 不再依赖 TTL 收敛。
//
// 通用设计:
//   - 缓存 key 中包含版本号; 读取数据前先取版本号, 回填时如果版本已变化则放弃写入。
//   - 缓存值统一序列化为 protobuf 字节, 读取时反序列化出全新对象, 天然避免调用方修改污染缓存。
//   - 后端不可用时 fail-open: 视为缓存未命中直接回源数据库, 不影响业务请求。

// cacheBackend 缓存存储后端抽象
type cacheBackend interface {
	// Name 后端名称(memory/redis)
	Name() string
	// Version 返回当前缓存版本号
	Version() uint64
	// Invalidate 递增并返回新的缓存版本号
	Invalidate() uint64
	// Get 读取缓存值, 第二个返回值表示是否命中
	Get(key string) ([]byte, bool)
	// Set 写入缓存值; 若当前版本与 version 不一致则放弃写入
	Set(key string, version uint64, val []byte)
	// Entries 返回当前条目数; 小于 0 表示后端不支持统计
	Entries() int
	// Close 释放后端资源
	Close() error
}

// RedisOptions Redis 共享缓存连接配置
type RedisOptions struct {
	Addr         string
	Password     string
	DB           int
	Prefix       string
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PoolSize     int
}

type cacheState struct {
	mu      sync.RWMutex
	enabled bool
	backend cacheBackend
}

var queryCache = &cacheState{
	backend: newMemoryBackend(10*time.Second, 512),
}

// SetQueryCache 配置并重置进程内资源查询缓存, 通常在服务启动时调用一次。
// enabled=false 时关闭缓存; ttl/maxEntries <=0 时保留默认值。
func SetQueryCache(enabled bool, ttl time.Duration, maxEntries int) {
	if ttl <= 0 {
		ttl = 10 * time.Second
	}
	if maxEntries <= 0 {
		maxEntries = 512
	}
	c := queryCache
	c.mu.Lock()
	old := c.backend
	c.backend = newMemoryBackend(ttl, maxEntries)
	c.enabled = enabled
	c.mu.Unlock()
	if old != nil && old.Name() != "memory" {
		_ = old.Close()
	}
	metrics.ResourceCacheEntries.Set(0)
}

// SetSharedQueryCache 使用 Redis 作为多实例共享缓存后端。
// 会先 ping 校验连通性, 失败时返回错误且不改变当前后端(调用方可降级为关闭缓存)。
func SetSharedQueryCache(enabled bool, opts RedisOptions, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 10 * time.Second
	}
	backend, err := newRedisBackend(opts, ttl)
	if err != nil {
		return err
	}
	c := queryCache
	c.mu.Lock()
	old := c.backend
	c.backend = backend
	c.enabled = enabled
	c.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	if backend.Entries() >= 0 {
		metrics.ResourceCacheEntries.Set(float64(backend.Entries()))
	}
	return nil
}

// DisableQueryCache 关闭缓存(保留后端实例不重建)
func DisableQueryCache() {
	c := queryCache
	c.mu.Lock()
	c.enabled = false
	c.mu.Unlock()
}

// CloseQueryCache 关闭当前缓存后端并释放连接, 服务优雅退出时调用。
func CloseQueryCache() {
	DisableQueryCache()
	c := queryCache
	c.mu.Lock()
	old := c.backend
	c.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

// SetQueryCacheBackendForTest 注入自定义后端, 仅用于测试。
func SetQueryCacheBackendForTest(b cacheBackend, enabled bool) {
	c := queryCache
	c.mu.Lock()
	old := c.backend
	c.backend = b
	c.enabled = enabled
	c.mu.Unlock()
	if old != nil && old.Name() != "memory" {
		_ = old.Close()
	}
}

// InvalidateQueryCache 使所有资源查询缓存失效。
// SaveResource/DeleteResources 内部已自动调用; 也可在事务提交后额外调用一次。
// 对 Redis 后端是通过 INCR 共享版本号实现的, 因此所有实例会立即看到失效。
func InvalidateQueryCache() {
	c := queryCache
	c.mu.RLock()
	b := c.backend
	c.mu.RUnlock()
	if b == nil {
		return
	}
	b.Invalidate()
	if b.Entries() >= 0 {
		metrics.ResourceCacheEntries.Set(float64(b.Entries()))
	}
}

// cacheEnabled 返回缓存是否已开启。
func cacheEnabled() bool {
	c := queryCache
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled && c.backend != nil
}

// cacheVersion 返回当前缓存版本号(缓存关闭时返回 0, 避免无意义的网络请求)。
func cacheVersion() uint64 {
	c := queryCache
	c.mu.RLock()
	enabled, b := c.enabled, c.backend
	c.mu.RUnlock()
	if !enabled || b == nil {
		return 0
	}
	return b.Version()
}

// searchCacheKey 按请求与版本号生成检索缓存 key。
func searchCacheKey(req *resource.SearchRequest) (key string, version uint64) {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil {
		// 序列化失败时退化为不可缓存(使用唯一 key)
		data = []byte(fmt.Sprintf("%p", req))
	}
	version = cacheVersion()
	return fmt.Sprintf("search:v%d:%s", version, hashKey(data)), version
}

// loadCacheKey 按资源 id 列表与版本号生成详情缓存 key。
func loadCacheKey(ids []string) (key string, version uint64) {
	h := sha256.New()
	for i := range ids {
		h.Write([]byte(ids[i]))
		h.Write([]byte{0})
	}
	version = cacheVersion()
	return fmt.Sprintf("load:v%d:%s", version, hex.EncodeToString(h.Sum(nil))), version
}

func hashKey(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// getSearchCache 读取检索缓存, 命中时返回反序列化后的新对象。
func getSearchCache(key string) (*resource.ResourceSet, bool) {
	data, ok := cacheGet(key)
	if !ok {
		return nil, false
	}
	set := &resource.ResourceSet{}
	if err := proto.Unmarshal(data, set); err != nil {
		return nil, false
	}
	return set, true
}

// putSearchCache 写入检索缓存; version 与当前版本不一致(期间发生了写入)时不缓存。
func putSearchCache(key string, version uint64, set *resource.ResourceSet) {
	if set == nil {
		return
	}
	data, err := proto.Marshal(set)
	if err != nil {
		return
	}
	cachePut(key, version, data)
}

// getLoadCache 读取资源详情缓存。
func getLoadCache(key string) ([]*resource.Resource, bool) {
	data, ok := cacheGet(key)
	if !ok {
		return nil, false
	}
	set := &resource.ResourceSet{}
	if err := proto.Unmarshal(data, set); err != nil {
		return nil, false
	}
	return set.Items, true
}

// putLoadCache 写入资源详情缓存。
func putLoadCache(key string, version uint64, items []*resource.Resource) {
	if len(items) == 0 {
		return
	}
	data, err := proto.Marshal(&resource.ResourceSet{Items: items})
	if err != nil {
		return
	}
	cachePut(key, version, data)
}

func cacheGet(key string) ([]byte, bool) {
	c := queryCache
	c.mu.RLock()
	enabled, b := c.enabled, c.backend
	c.mu.RUnlock()
	if !enabled || b == nil {
		return nil, false
	}
	val, ok := b.Get(key)
	if !ok {
		metrics.ResourceCacheMisses.Inc()
		return nil, false
	}
	if n := b.Entries(); n >= 0 {
		metrics.ResourceCacheEntries.Set(float64(n))
	}
	metrics.ResourceCacheHits.Inc()
	return val, true
}

func cachePut(key string, version uint64, val []byte) {
	c := queryCache
	c.mu.RLock()
	enabled, b := c.enabled, c.backend
	c.mu.RUnlock()
	if !enabled || b == nil {
		return
	}
	b.Set(key, version, val)
	if n := b.Entries(); n >= 0 {
		metrics.ResourceCacheEntries.Set(float64(n))
	}
}

// ---------- 进程内后端 ----------

type memoryEntry struct {
	value     []byte
	expiresAt time.Time
}

type memoryBackend struct {
	mu         sync.RWMutex
	ttl        time.Duration
	maxEntries int
	version    uint64
	data       map[string]memoryEntry
	now        func() time.Time
}

func newMemoryBackend(ttl time.Duration, maxEntries int) *memoryBackend {
	return &memoryBackend{
		ttl:        ttl,
		maxEntries: maxEntries,
		data:       make(map[string]memoryEntry),
		now:        time.Now,
	}
}

func (m *memoryBackend) Name() string { return "memory" }

func (m *memoryBackend) Version() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.version
}

func (m *memoryBackend) Invalidate() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.version++
	m.data = make(map[string]memoryEntry)
	return m.version
}

func (m *memoryBackend) Get(key string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.data[key]
	if !ok {
		return nil, false
	}
	if m.now().After(entry.expiresAt) {
		delete(m.data, key)
		return nil, false
	}
	return entry.value, true
}

func (m *memoryBackend) Set(key string, version uint64, val []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.version != version {
		return
	}
	if _, exists := m.data[key]; !exists && len(m.data) >= m.maxEntries {
		// 新条目达到上限时整体清空, 实现简单且避免复杂的淘汰策略; 更新已有 key 不触发清空
		m.data = make(map[string]memoryEntry)
	}
	m.data[key] = memoryEntry{value: val, expiresAt: m.now().Add(m.ttl)}
}

func (m *memoryBackend) Entries() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.data)
}

func (m *memoryBackend) Close() error { return nil }
