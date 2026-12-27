package store

import (
	"testing"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestSearchCachePutGetAndClone(t *testing.T) {
	SetQueryCache(true, time.Minute, 10)
	defer SetQueryCache(false, 0, 0)

	req := resource.NewSearchRequest()
	req.Owner = "acc-cache"
	key, ver := searchCacheKey(req)

	set := resource.NewResourceSet()
	set.Total = 1
	res := sampleResource()
	set.Add(res)
	putSearchCache(key, ver, set)

	got, ok := getSearchCache(key)
	if !ok {
		t.Fatalf("expect cache hit")
	}
	if got.Total != 1 || len(got.Items) != 1 || got.Items[0].Spec.Name != "web-1" {
		t.Fatalf("unexpected cached set: %+v", got)
	}

	// 修改命中结果不应污染缓存
	got.Items[0].Spec.Name = "mutated"
	again, ok := getSearchCache(key)
	if !ok {
		t.Fatalf("expect cache hit again")
	}
	if again.Items[0].Spec.Name != "web-1" {
		t.Fatalf("cache value mutated through hit result: %s", again.Items[0].Spec.Name)
	}

	// 不同请求参数生成不同 key
	req2 := resource.NewSearchRequest()
	req2.Owner = "acc-other"
	key2, _ := searchCacheKey(req2)
	if key2 == key {
		t.Fatalf("different request should produce different cache key")
	}
	if _, ok := getSearchCache(key2); ok {
		t.Fatalf("unexpected hit for different request")
	}

	// 写入失效后旧 key 不可命中
	InvalidateQueryCache()
	if _, ok := getSearchCache(key); ok {
		t.Fatalf("cache should be invalidated")
	}
	newKey, newVer := searchCacheKey(req)
	if newVer == ver {
		t.Fatalf("version should change after invalidation")
	}
	// 失效前版本的回填应被丢弃
	putSearchCache(newKey, ver, set)
	if _, ok := getSearchCache(newKey); ok {
		t.Fatalf("stale version put should be ignored")
	}
	putSearchCache(newKey, newVer, set)
	if _, ok := getSearchCache(newKey); !ok {
		t.Fatalf("expect cache hit after invalidation and refill")
	}
}

func TestSearchCacheDisabled(t *testing.T) {
	SetQueryCache(false, time.Minute, 10)
	defer SetQueryCache(false, 0, 0)

	req := resource.NewSearchRequest()
	key, ver := searchCacheKey(req)
	set := resource.NewResourceSet()
	putSearchCache(key, ver, set)
	if _, ok := getSearchCache(key); ok {
		t.Fatalf("cache should not work when disabled")
	}
}

func TestSearchCacheExpires(t *testing.T) {
	SetQueryCache(true, 20*time.Millisecond, 10)
	defer SetQueryCache(false, 0, 0)

	req := resource.NewSearchRequest()
	key, ver := searchCacheKey(req)
	putSearchCache(key, ver, resource.NewResourceSet())
	if _, ok := getSearchCache(key); !ok {
		t.Fatalf("expect cache hit before expiry")
	}
	time.Sleep(40 * time.Millisecond)
	if _, ok := getSearchCache(key); ok {
		t.Fatalf("expect cache miss after expiry")
	}
}

func TestLoadCachePutGetAndClone(t *testing.T) {
	SetQueryCache(true, time.Minute, 10)
	defer SetQueryCache(false, 0, 0)

	ids := []string{"i-1", "i-2"}
	key, ver := loadCacheKey(ids)
	res := sampleResource()
	putLoadCache(key, ver, []*resource.Resource{res})

	got, ok := getLoadCache(key)
	if !ok || len(got) != 1 || got[0].Meta.Id != "i-123" {
		t.Fatalf("unexpected load cache result: ok=%v got=%+v", ok, got)
	}
	got[0].Spec.Name = "mutated"
	again, _ := getLoadCache(key)
	if again[0].Spec.Name != "web-1" {
		t.Fatalf("load cache value mutated through hit result")
	}
}

func TestLoadCacheSkipsEmpty(t *testing.T) {
	SetQueryCache(true, time.Minute, 10)
	defer SetQueryCache(false, 0, 0)

	key, ver := loadCacheKey([]string{"none"})
	putLoadCache(key, ver, nil)
	if _, ok := getLoadCache(key); ok {
		t.Fatalf("empty result should not be cached")
	}
}
