package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
// 例: CMDB_IT_DSN='root:root123456@tcp(127.0.0.1:3306)/cmdb?charset=utf8mb4&parseTime=True&loc=Local' go test ./apps/resource/store -run IT
func openITDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("CMDB_IT_DSN")
	if dsn == "" {
		t.Skip("CMDB_IT_DSN not set, skip integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open mysql error: %s", err)
	}
	return db
}

func cleanupResources(t *testing.T, db *gorm.DB, ids []string) {
	t.Helper()
	if err := db.Transaction(func(tx *gorm.DB) error {
		return DeleteResources(tx, ids)
	}); err != nil {
		t.Fatalf("cleanup resources error: %s", err)
	}
}

func TestITStoreResourceLifecycle(t *testing.T) {
	db := openITDB(t)
	ids := []string{"it-res-1", "it-res-2", "it-res-3"}
	cleanupResources(t, db, ids)
	defer cleanupResources(t, db, ids)

	// 保存第 1 条
	res := sampleResource()
	res.Meta.Id = ids[0]
	res.Spec.Owner = "acc-it"
	res.Spec.Name = "it-web-1"
	if err := db.Transaction(func(tx *gorm.DB) error { return SaveResource(tx, res) }); err != nil {
		t.Fatalf("save resource error: %s", err)
	}

	// 再次保存(更新)：名称与标签变更后应按新的集合覆盖
	res.Spec.Name = "it-web-1-renamed"
	res.Spec.Tags = []*resource.Tag{
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "env", Value: "test", Weight: 1},
	}
	if err := db.Transaction(func(tx *gorm.DB) error { return SaveResource(tx, res) }); err != nil {
		t.Fatalf("resave resource error: %s", err)
	}

	loaded, err := LoadResources(db, []string{ids[0]})
	if err != nil {
		t.Fatalf("load resource error: %s", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("expect 1 resource, got %d", len(loaded))
	}
	got := loaded[0]
	if got.Spec.Name != "it-web-1-renamed" {
		t.Fatalf("spec name not updated: %s", got.Spec.Name)
	}
	if len(got.Spec.Tags) != 1 || got.Spec.Tags[0].Value != "test" {
		t.Fatalf("tags not replaced: %+v", got.Spec.Tags)
	}
	if got.Status.PrivateAddress == nil || len(got.Status.PrivateAddress) != 2 {
		t.Fatalf("status private ip not loaded: %+v", got.Status)
	}
	if got.Meta.Extra["foo"] != "bar" {
		t.Fatalf("meta extra not loaded: %+v", got.Meta.Extra)
	}

	// 再创建两条用于分页/过滤
	for i := 1; i <= 2; i++ {
		r := sampleResource()
		r.Meta.Id = ids[i]
		r.Spec.Owner = "acc-it"
		r.Spec.Name = "it-web-" + string(rune('1'+i))
		r.Spec.Tags = nil
		if err := db.Transaction(func(tx *gorm.DB) error { return SaveResource(tx, r) }); err != nil {
			t.Fatalf("save resource %s error: %s", ids[i], err)
		}
	}

	// 类型 + 厂商过滤
	req := resource.NewSearchRequest()
	req.Owner = "acc-it"
	rt := resource.TYPE_HOST
	req.Type = &rt
	set, err := Search(db, req)
	if err != nil {
		t.Fatalf("search error: %s", err)
	}
	if set.Total != 3 || len(set.Items) != 3 {
		t.Fatalf("expect 3 items, total=%d items=%d", set.Total, len(set.Items))
	}

	// 标签过滤
	req = resource.NewSearchRequest()
	req.Owner = "acc-it"
	req.Tags = []*resource.TagSelector{{Key: "env", Opertor: "LIKE", Values: []string{"test"}}}
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search by tag error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 || set.Items[0].Meta.Id != ids[0] {
		t.Fatalf("tag filter wrong, total=%d items=%d", set.Total, len(set.Items))
	}

	// 关键字过滤
	req = resource.NewSearchRequest()
	req.Owner = "acc-it"
	req.Keywords = "renamed"
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search by keywords error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Spec.Name != "it-web-1-renamed" {
		t.Fatalf("keywords filter wrong, total=%d", set.Total)
	}

	// 分页: 每页 2 条
	req = resource.NewSearchRequest()
	req.Owner = "acc-it"
	req.Page.PageSize = 2
	req.Page.PageNumber = 1
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search page 1 error: %s", err)
	}
	if set.Total != 3 || len(set.Items) != 2 {
		t.Fatalf("page 1 expect total=3 items=2, got total=%d items=%d", set.Total, len(set.Items))
	}
	req.Page.PageNumber = 2
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search page 2 error: %s", err)
	}
	if len(set.Items) != 1 {
		t.Fatalf("page 2 expect 1 item, got %d", len(set.Items))
	}

	// 删除: 软删除 resource_meta, 子表保留以便审计与恢复
	if err := db.Transaction(func(tx *gorm.DB) error { return DeleteResources(tx, ids) }); err != nil {
		t.Fatalf("delete resources error: %s", err)
	}
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search after delete error: %s", err)
	}
	if set.Total != 0 {
		t.Fatalf("expect 0 after delete, got %d", set.Total)
	}
	loaded, err = LoadResources(db, ids)
	if err != nil {
		t.Fatalf("load after delete error: %s", err)
	}
	if len(loaded) != 0 {
		t.Fatalf("expect 0 after soft delete, got %d", len(loaded))
	}
	var deleted int64
	if err := db.Model(&ResourceMeta{}).Where("id IN ? AND detete_at > 0", ids).Count(&deleted).Error; err != nil {
		t.Fatalf("count soft-deleted meta error: %s", err)
	}
	if deleted != int64(len(ids)) {
		t.Fatalf("expect %d soft-deleted meta rows, got %d", len(ids), deleted)
	}
	for _, table := range []string{"resource_tag"} {
		var n int64
		if err := db.Table(table).Where("resource_id IN ?", ids).Count(&n).Error; err != nil {
			t.Fatalf("count %s error: %s", table, err)
		}
		if n == 0 {
			t.Fatalf("soft delete should keep %s rows for audit", table)
		}
	}
}

func TestITStoreAuditSoftDeleteAndCache(t *testing.T) {
	db := openITDB(t)
	id := "it-audit-1"

	hardCleanup := func() {
		for _, table := range []string{"resource_tag", "resource_cost", "resource_status", "resource_spec"} {
			if err := db.Exec("DELETE FROM "+table+" WHERE resource_id = ?", id).Error; err != nil {
				t.Fatalf("cleanup %s error: %s", table, err)
			}
		}
		if err := db.Exec("DELETE FROM resource_meta WHERE id = ?", id).Error; err != nil {
			t.Fatalf("cleanup resource_meta error: %s", err)
		}
	}
	hardCleanup()
	defer hardCleanup()

	// 开启查询缓存验证写入失效
	SetQueryCache(true, time.Minute, 100)
	defer SetQueryCache(false, 0, 0)

	save := func(actor, name string) {
		t.Helper()
		res := sampleResource()
		res.Meta.Id = id
		res.Meta.Domain = "audit-domain"
		res.Spec.Name = name
		ctx := WithActor(context.Background(), actor)
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return SaveResource(tx, res) }); err != nil {
			t.Fatalf("save resource error: %s", err)
		}
	}

	var meta ResourceMeta
	loadMeta := func() ResourceMeta {
		t.Helper()
		var m ResourceMeta
		if err := db.Where("id = ?", id).First(&m).Error; err != nil {
			t.Fatalf("load meta error: %s", err)
		}
		return m
	}

	// 首次保存: create_by/update_by = alice
	save("alice", "audit-v1")
	meta = loadMeta()
	if meta.CreateBy != "alice" || meta.UpdateBy != "alice" || meta.CreateAt == 0 || meta.UpdateAt == 0 {
		t.Fatalf("unexpected create audit fields: %+v", meta)
	}
	firstCreateAt := meta.CreateAt

	// 预热缓存并验证缓存命中
	req := resource.NewSearchRequest()
	req.Domain = "audit-domain"
	set, err := Search(db, req)
	if err != nil {
		t.Fatalf("search error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Spec.Name != "audit-v1" {
		t.Fatalf("unexpected first search result: total=%d", set.Total)
	}
	cached, err := Search(db, req)
	if err != nil {
		t.Fatalf("second search error: %s", err)
	}
	if cached.Total != 1 || cached.Items[0].Spec.Name != "audit-v1" {
		t.Fatalf("cached search result mismatch: total=%d", cached.Total)
	}

	// 更新: create_by/create_at 保留, update_by 变为 bob, 缓存失效后可查到新值
	save("bob", "audit-v2")
	meta = loadMeta()
	if meta.CreateBy != "alice" || meta.CreateAt != firstCreateAt {
		t.Fatalf("create audit fields should be preserved: %+v", meta)
	}
	if meta.UpdateBy != "bob" {
		t.Fatalf("update_by = %q, want bob", meta.UpdateBy)
	}
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search after update error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Spec.Name != "audit-v2" {
		t.Fatalf("cache not invalidated after save: total=%d", set.Total)
	}

	// 软删除: detete_at/detete_by 记录删除人与时间, 查询/加载均过滤
	delCtx := WithActor(context.Background(), "carol")
	if err := db.WithContext(delCtx).Transaction(func(tx *gorm.DB) error { return DeleteResources(tx, []string{id}) }); err != nil {
		t.Fatalf("delete resource error: %s", err)
	}
	meta = loadMeta()
	if meta.DeteteAt == 0 || meta.DeteteBy != "carol" || meta.UpdateBy != "carol" {
		t.Fatalf("unexpected delete audit fields: %+v", meta)
	}
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search after delete error: %s", err)
	}
	if set.Total != 0 {
		t.Fatalf("soft-deleted resource should not be searchable, total=%d", set.Total)
	}
	loaded, err := LoadResources(db, []string{id})
	if err != nil {
		t.Fatalf("load after delete error: %s", err)
	}
	if len(loaded) != 0 {
		t.Fatalf("soft-deleted resource should not be loadable, got %d", len(loaded))
	}

	// 重新保存同一 id 可恢复软删除数据
	save("dave", "audit-v3")
	meta = loadMeta()
	if meta.DeteteAt != 0 || meta.DeteteBy != "" {
		t.Fatalf("resurrected resource should clear delete audit fields: %+v", meta)
	}
	if meta.CreateBy != "alice" || meta.UpdateBy != "dave" {
		t.Fatalf("unexpected audit fields after resurrect: %+v", meta)
	}
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search after resurrect error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Spec.Name != "audit-v3" {
		t.Fatalf("resurrected resource should be searchable: total=%d", set.Total)
	}
}

func TestITStorePrometheusTagWildcardSearch(t *testing.T) {
	db := openITDB(t)
	ids := []string{"it-tag-1", "it-tag-2"}
	cleanupResources(t, db, ids)
	defer cleanupResources(t, db, ids)

	enabled := sampleResource()
	enabled.Meta.Id = ids[0]
	enabled.Spec.Name = "it-tag-search-a"
	enabled.Spec.Tags = []*resource.Tag{
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "prometheus.io/node/enabled", Value: "true", Weight: 1},
	}
	other := sampleResource()
	other.Meta.Id = ids[1]
	other.Spec.Name = "it-tag-search-b"
	other.Spec.Tags = []*resource.Tag{
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "env", Value: "prod", Weight: 1},
	}
	for _, res := range []*resource.Resource{enabled, other} {
		r := res
		if err := db.Transaction(func(tx *gorm.DB) error { return SaveResource(tx, r) }); err != nil {
			t.Fatalf("save resource %s error: %s", r.Meta.Id, err)
		}
	}

	// Prometheus 采集标签检索: key 中的 .* 作为 LIKE 通配, 应命中 prometheus.io/<name>/enabled
	req := resource.NewSearchRequest()
	req.Keywords = "it-tag-search-"
	req.AddTag(resource.NewPrometheusScrapeTag())
	set, err := Search(db, req)
	if err != nil {
		t.Fatalf("search by prometheus tag error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 || set.Items[0].Meta.Id != ids[0] {
		t.Fatalf("prometheus tag search expect only %s, got total=%d items=%+v", ids[0], set.Total, set.Items)
	}

	// 普通标签值过滤仍生效
	req2 := resource.NewSearchRequest()
	req2.Keywords = "it-tag-search-"
	req2.AddTag(&resource.TagSelector{Key: "env", Opertor: "=", Values: []string{"prod"}})
	set, err = Search(db, req2)
	if err != nil {
		t.Fatalf("search by env tag error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Meta.Id != ids[1] {
		t.Fatalf("env tag search expect only %s, got total=%d", ids[1], set.Total)
	}
}

func TestITStoreSearchWithTags(t *testing.T) {
	db := openITDB(t)
	id := "it-withtags-1"
	cleanupResources(t, db, []string{id})
	defer cleanupResources(t, db, []string{id})

	res := sampleResource()
	res.Meta.Id = id
	res.Spec.Name = "it-withtags-web"
	res.Spec.Tags = []*resource.Tag{
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "env", Value: "prod", Weight: 1},
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "team", Value: "platform", Weight: 2},
	}
	if err := db.Transaction(func(tx *gorm.DB) error { return SaveResource(tx, res) }); err != nil {
		t.Fatalf("save resource error: %s", err)
	}

	// 默认 with_tags=false: 过滤仍然生效, 但返回结果裁剪标签
	req := resource.NewSearchRequest()
	req.Keywords = "it-withtags-web"
	req.AddTag(&resource.TagSelector{Key: "env", Opertor: "=", Values: []string{"prod"}})
	set, err := Search(db, req)
	if err != nil {
		t.Fatalf("search default error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 || set.Items[0].Meta.Id != id {
		t.Fatalf("search by tag expect %s, got total=%d items=%d", id, set.Total, len(set.Items))
	}
	if len(set.Items[0].Spec.Tags) != 0 {
		t.Fatalf("with_tags=false should trim tags, got %+v", set.Items[0].Spec.Tags)
	}

	// with_tags=true: 返回完整标签, 且不应被前一次裁剪污染缓存
	req = resource.NewSearchRequest()
	req.Keywords = "it-withtags-web"
	req.WithTags = true
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search with_tags error: %s", err)
	}
	if set.Total != 1 || len(set.Items[0].Spec.Tags) != 2 {
		t.Fatalf("with_tags=true should keep 2 tags, got total=%d tags=%+v", set.Total, set.Items[0].Spec.Tags)
	}
	// 再次读取无标签请求仍然被裁剪(确认缓存之间不串)
	req = resource.NewSearchRequest()
	req.Keywords = "it-withtags-web"
	set, err = Search(db, req)
	if err != nil {
		t.Fatalf("search default again error: %s", err)
	}
	if len(set.Items[0].Spec.Tags) != 0 {
		t.Fatalf("with_tags=false cached result leaked tags: %+v", set.Items[0].Spec.Tags)
	}
}
