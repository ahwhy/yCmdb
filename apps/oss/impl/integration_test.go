package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/oss"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openOSSITDB(t *testing.T) *gorm.DB {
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

func cleanupOSSIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&OSSDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup oss %s error: %s", id, err)
	}
}

func TestITOSSLifecycle(t *testing.T) {
	db := openOSSITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-bucket-1"
	cleanupOSSIT(t, db, id)
	defer cleanupOSSIT(t, db, id)

	o := oss.NewDefaultOSS()
	res := o.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 600
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "oss-cn-hangzhou"
	res.Spec.Name = "it-bucket-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "it"})
	res.Status.Phase = "Running"
	o.Describe.Acl = "private"
	o.Describe.StorageClass = "Standard"
	o.Describe.Endpoint = "oss-cn-hangzhou.aliyuncs.com"
	o.Describe.VersioningEnabled = true
	o.Describe.Extra = map[string]string{"redundancy": "LRS"}

	if _, err := svc.SaveOSS(ctx, o); err != nil {
		t.Fatalf("save oss error: %s", err)
	}

	got, err := svc.DescribeOSS(ctx, &oss.DescribeOSSRequest{Id: id})
	if err != nil {
		t.Fatalf("describe oss error: %s", err)
	}
	if got.Resource.Meta.Id != id || got.Resource.Spec.ResourceType != resource.TYPE_BUCKET {
		t.Fatalf("oss resource not persisted: %+v", got.Resource)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("oss audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.Acl != "private" || got.Describe.StorageClass != "Standard" || got.Describe.Endpoint != "oss-cn-hangzhou.aliyuncs.com" || !got.Describe.VersioningEnabled {
		t.Fatalf("oss describe not persisted: %+v", got.Describe)
	}
	if got.Describe.Extra["redundancy"] != "LRS" {
		t.Fatalf("oss describe extra not persisted: %+v", got.Describe.Extra)
	}

	vendor := resource.VENDOR_ALIYUN
	set, err := svc.QueryOSS(ctx, &oss.QueryOSSRequest{Keywords: "it-bucket-1", Vendor: &vendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query oss by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	otherVendor := resource.VENDOR_TENCENT
	set, err = svc.QueryOSS(ctx, &oss.QueryOSSRequest{Keywords: "it-bucket-1", Vendor: &otherVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query oss by TENCENT expect 0, got total=%d err=%v", set.Total, err)
	}

	o.Describe.Acl = "public-read"
	o.Describe.StorageClass = "IA"
	if _, err := svc.SaveOSS(ctx, o); err != nil {
		t.Fatalf("resave oss error: %s", err)
	}
	got, err = svc.DescribeOSS(ctx, &oss.DescribeOSSRequest{Id: id})
	if err != nil {
		t.Fatalf("describe oss after update error: %s", err)
	}
	if got.Describe.Acl != "public-read" || got.Describe.StorageClass != "IA" {
		t.Fatalf("oss update not applied: %+v", got.Describe)
	}

	if _, err := svc.DeleteOSS(ctx, &oss.DeleteOSSRequest{Id: id}); err != nil {
		t.Fatalf("delete oss error: %s", err)
	}
	set, err = svc.QueryOSS(ctx, &oss.QueryOSSRequest{Keywords: "it-bucket-1"})
	if err != nil || set.Total != 0 {
		t.Fatalf("deleted oss still queryable: total=%d err=%v", set.Total, err)
	}
}
