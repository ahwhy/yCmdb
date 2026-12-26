package store

import (
	"os"
	"testing"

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

	// 删除: 子表数据一并清理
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
	for _, table := range []string{"resource_meta", "resource_spec", "resource_cost", "resource_status", "resource_tag"} {
		col := "resource_id"
		if table == "resource_meta" {
			col = "id"
		}
		var n int64
		if err := db.Table(table).Where(col+" IN ?", ids).Count(&n).Error; err != nil {
			t.Fatalf("count %s error: %s", table, err)
		}
		if n != 0 {
			t.Fatalf("table %s still has %d rows", table, n)
		}
	}
}
