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

// queryCache 资源查询结果的进程内缓存。
//
// 设计要点:
//   - 默认关闭, 由 cmd/start 根据 [resource] 配置调用 SetQueryCache 开启。
//   - 写入(SaveResource/DeleteResources)时调用 InvalidateQueryCache 递增版本号并清空缓存。
//   - key 中带版本号, 读取数据前记录版本, 回填时版本不一致则放弃, 避免把旧数据写进新版本缓存。
//   - 多实例部署时缓存为进程内缓存, 其他实例的写入最多在 TTL 内不可见, 因此 TTL 不宜过长。
type queryCache struct {
	mu         sync.RWMutex
	enabled    bool
	ttl        time.Duration
	maxEntries int
	version    uint64
	data       map[string]cacheEntry
	now        func() time.Time
}

type cacheEntry struct {
	value     interface{}
	expiresAt time.Time
}

var queryCacheInstance = &queryCache{
	ttl:        10 * time.Second,
	maxEntries: 512,
	data:       make(map[string]cacheEntry),
	now:        time.Now,
}

// SetQueryCache 配置并重置资源查询缓存, 通常在服务启动时调用一次。
// enabled=false 时关闭缓存; ttl/maxEntries <=0 时保留默认值。
func SetQueryCache(enabled bool, ttl time.Duration, maxEntries int) {
	c := queryCacheInstance
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = enabled
	if ttl > 0 {
		c.ttl = ttl
	}
	if maxEntries > 0 {
		c.maxEntries = maxEntries
	}
	c.version++
	c.data = make(map[string]cacheEntry)
	metrics.ResourceCacheEntries.Set(0)
}

// InvalidateQueryCache 使所有资源查询缓存失效。
// SaveResource/DeleteResources 内部已自动调用; 也可在事务提交后额外调用一次。
func InvalidateQueryCache() {
	c := queryCacheInstance
	c.mu.Lock()
	defer c.mu.Unlock()
	c.version++
	c.data = make(map[string]cacheEntry)
	metrics.ResourceCacheEntries.Set(0)
}

// cacheEnabled 返回缓存是否已开启。
func cacheEnabled() bool {
	c := queryCacheInstance
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// cacheVersion 返回当前缓存版本号。
func cacheVersion() uint64 {
	c := queryCacheInstance
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.version
}

// searchCacheKey 按请求与版本号生成检索缓存 key。
func searchCacheKey(req *resource.SearchRequest) (key string, version uint64) {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil {
		// 序列化失败时退化为不可缓存(使用唯一 key)
		data = []byte(fmt.Sprintf("%p", req))
	}
	return "search:" + hashKey(data), cacheVersion()
}

// loadCacheKey 按资源 id 列表与版本号生成详情缓存 key。
func loadCacheKey(ids []string) (key string, version uint64) {
	h := sha256.New()
	for i := range ids {
		h.Write([]byte(ids[i]))
		h.Write([]byte{0})
	}
	return "load:" + hex.EncodeToString(h.Sum(nil)), cacheVersion()
}

func hashKey(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// getSearchCache 读取检索缓存, 命中时返回深拷贝, 避免调用方修改污染缓存。
func getSearchCache(key string) (*resource.ResourceSet, bool) {
	v, ok := cacheGet(key)
	if !ok {
		return nil, false
	}
	set, ok := v.(*resource.ResourceSet)
	if !ok || set == nil {
		return nil, false
	}
	cloned, ok := proto.Clone(set).(*resource.ResourceSet)
	if !ok {
		return nil, false
	}
	return cloned, true
}

// putSearchCache 写入检索缓存; version 与当前版本不一致(期间发生了写入)时不缓存。
func putSearchCache(key string, version uint64, set *resource.ResourceSet) {
	if set == nil {
		return
	}
	cloned, ok := proto.Clone(set).(*resource.ResourceSet)
	if !ok {
		return
	}
	cachePut(key, version, cloned)
}

// getLoadCache 读取资源详情缓存, 返回深拷贝后的切片。
func getLoadCache(key string) ([]*resource.Resource, bool) {
	v, ok := cacheGet(key)
	if !ok {
		return nil, false
	}
	items, ok := v.([]*resource.Resource)
	if !ok {
		return nil, false
	}
	out := make([]*resource.Resource, 0, len(items))
	for i := range items {
		if items[i] == nil {
			continue
		}
		cloned, ok := proto.Clone(items[i]).(*resource.Resource)
		if !ok {
			continue
		}
		out = append(out, cloned)
	}
	return out, true
}

// putLoadCache 写入资源详情缓存。
func putLoadCache(key string, version uint64, items []*resource.Resource) {
	if len(items) == 0 {
		return
	}
	cloned := make([]*resource.Resource, 0, len(items))
	for i := range items {
		if items[i] == nil {
			continue
		}
		c, ok := proto.Clone(items[i]).(*resource.Resource)
		if !ok {
			continue
		}
		cloned = append(cloned, c)
	}
	cachePut(key, version, cloned)
}

func cacheGet(key string) (interface{}, bool) {
	c := queryCacheInstance
	c.mu.RLock()
	enabled := c.enabled
	entry, ok := c.data[key]
	now := c.now
	c.mu.RUnlock()
	if !enabled {
		return nil, false
	}
	if !ok {
		metrics.ResourceCacheMisses.Inc()
		return nil, false
	}

	c.mu.Lock()
	// 二次确认(可能已被并发失效或过期)
	entry, ok = c.data[key]
	if !ok {
		c.mu.Unlock()
		metrics.ResourceCacheMisses.Inc()
		return nil, false
	}
	if now().After(entry.expiresAt) {
		delete(c.data, key)
		metrics.ResourceCacheEntries.Set(float64(len(c.data)))
		c.mu.Unlock()
		metrics.ResourceCacheMisses.Inc()
		return nil, false
	}
	c.mu.Unlock()
	metrics.ResourceCacheHits.Inc()
	return entry.value, true
}

func cachePut(key string, version uint64, val interface{}) {
	c := queryCacheInstance
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.enabled || c.version != version {
		return
	}
	if _, exists := c.data[key]; !exists && len(c.data) >= c.maxEntries {
		// 新条目达到上限时整体清空, 实现简单且避免复杂的淘汰策略; 更新已有 key 不触发清空
		c.data = make(map[string]cacheEntry)
	}
	c.data[key] = cacheEntry{value: val, expiresAt: c.now().Add(c.ttl)}
	metrics.ResourceCacheEntries.Set(float64(len(c.data)))
}
