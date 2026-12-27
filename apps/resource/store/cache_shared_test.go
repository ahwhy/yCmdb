package store

import (
	"sync"
	"testing"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
)

// fakeSharedStore 模拟多个实例共享的 Redis 存储(共享版本号与数据)
type fakeSharedStore struct {
	mu   sync.Mutex
	ver  uint64
	data map[string][]byte
}

func newFakeSharedStore() *fakeSharedStore {
	return &fakeSharedStore{data: make(map[string][]byte)}
}

// fakeSharedBackend 模拟连接同一个 Redis 的某个服务实例
type fakeSharedBackend struct {
	shared *fakeSharedStore
	prefix string
	ttl    time.Duration
}

func (f *fakeSharedBackend) Name() string { return "fake-shared" }

func (f *fakeSharedBackend) Version() uint64 {
	f.shared.mu.Lock()
	defer f.shared.mu.Unlock()
	return f.shared.ver
}

func (f *fakeSharedBackend) Invalidate() uint64 {
	f.shared.mu.Lock()
	defer f.shared.mu.Unlock()
	f.shared.ver++
	return f.shared.ver
}

func (f *fakeSharedBackend) Get(key string) ([]byte, bool) {
	f.shared.mu.Lock()
	defer f.shared.mu.Unlock()
	val, ok := f.shared.data[f.prefix+key]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), val...), true
}

func (f *fakeSharedBackend) Set(key string, _ uint64, val []byte) {
	f.shared.mu.Lock()
	defer f.shared.mu.Unlock()
	// 与 Redis 实现一致: key 已带版本号, 写入按 key 区分, 无需校验版本
	f.shared.data[f.prefix+key] = append([]byte(nil), val...)
}

func (f *fakeSharedBackend) Entries() int { return -1 }
func (f *fakeSharedBackend) Close() error { return nil }

func TestSharedCacheInvalidatesAcrossInstances(t *testing.T) {
	shared := newFakeSharedStore()
	instA := &fakeSharedBackend{shared: shared, prefix: "a:"}
	instB := &fakeSharedBackend{shared: shared, prefix: "b:"}

	SetQueryCacheBackendForTest(instA, true)
	defer SetQueryCache(false, 0, 0)

	req := resource.NewSearchRequest()
	req.Owner = "acc-shared"
	key, ver := searchCacheKey(req)

	set := resource.NewResourceSet()
	set.Total = 1
	set.Add(sampleResource())
	putSearchCache(key, ver, set)
	if _, ok := getSearchCache(key); !ok {
		t.Fatalf("expect cache hit on instance A")
	}

	// 实例 B 写入资源 -> 通过共享版本号使缓存失效
	SetQueryCacheBackendForTest(instB, true)
	InvalidateQueryCache()

	// 回到实例 A: 版本号已变化, 新 key 一定无法命中旧缓存(旧 key 会在 Redis TTL 到期后自动清理)
	SetQueryCacheBackendForTest(instA, true)
	newKey, newVer := searchCacheKey(req)
	if newVer == ver {
		t.Fatalf("shared version should change after invalidation: old=%d new=%d", ver, newVer)
	}
	if newKey == key {
		t.Fatalf("cache key should embed the new version")
	}
	if _, ok := getSearchCache(newKey); ok {
		t.Fatalf("new version lookup should not hit old cache entry")
	}

	// 新版本可正常回填与读取
	putSearchCache(newKey, newVer, set)
	if _, ok := getSearchCache(newKey); !ok {
		t.Fatalf("expect cache hit after refill on new version")
	}
}

func TestSharedCacheLoadEntry(t *testing.T) {
	shared := newFakeSharedStore()
	instA := &fakeSharedBackend{shared: shared, prefix: "a:"}
	SetQueryCacheBackendForTest(instA, true)
	defer SetQueryCache(false, 0, 0)

	key, ver := loadCacheKey([]string{"i-1"})
	putLoadCache(key, ver, []*resource.Resource{sampleResource()})
	got, ok := getLoadCache(key)
	if !ok || len(got) != 1 || got[0].Meta.Id != "i-123" {
		t.Fatalf("unexpected shared load cache result: ok=%v got=%+v", ok, got)
	}
	// 修改返回对象不影响共享缓存中保存的数据
	got[0].Spec.Name = "mutated"
	again, ok := getLoadCache(key)
	if !ok || again[0].Spec.Name != "web-1" {
		t.Fatalf("shared cache value mutated through hit result")
	}
}
