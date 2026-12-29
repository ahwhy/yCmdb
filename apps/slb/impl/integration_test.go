package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/apps/slb"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openSLBITDB(t *testing.T) *gorm.DB {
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

func cleanupSLBIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&SLBDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup slb %s error: %s", id, err)
	}
}

func TestITSLBLifecycle(t *testing.T) {
	db := openSLBITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-slb-1"
	cleanupSLBIT(t, db, id)
	defer cleanupSLBIT(t, db, id)

	s := slb.NewDefaultSLB()
	res := s.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 700
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Name = "it-slb-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "it"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Status.Phase = "Active"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	s.Describe.Domain = "it-slb.aliyuncs.com"
	s.Describe.StatusAt = 1700000000
	s.Describe.IpVersion = "ipv4"
	s.Describe.NetworkType = "vpc"

	if _, err := svc.SaveSLB(ctx, s); err != nil {
		t.Fatalf("save slb error: %s", err)
	}

	got, err := svc.DescribeSLB(ctx, &slb.DescribeSLBRequest{Id: id})
	if err != nil {
		t.Fatalf("describe slb error: %s", err)
	}
	if got.Resource.Meta.Id != id || got.Resource.Spec.ResourceType != resource.TYPE_LB {
		t.Fatalf("slb resource not persisted: %+v", got.Resource)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("slb audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.Domain != "it-slb.aliyuncs.com" || got.Describe.StatusAt != 1700000000 || got.Describe.IpVersion != "ipv4" || got.Describe.NetworkType != "vpc" {
		t.Fatalf("slb describe not persisted: %+v", got.Describe)
	}

	vendor := resource.VENDOR_ALIYUN
	set, err := svc.QuerySLB(ctx, &slb.QuerySLBRequest{Keywords: "it-slb-1", Vendor: &vendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query slb by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	otherVendor := resource.VENDOR_TENCENT
	set, err = svc.QuerySLB(ctx, &slb.QuerySLBRequest{Keywords: "it-slb-1", Vendor: &otherVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query slb by TENCENT expect 0, got total=%d err=%v", set.Total, err)
	}

	s.Describe.NetworkType = "classic"
	s.Describe.Domain = "it-slb-classic.aliyuncs.com"
	if _, err := svc.SaveSLB(ctx, s); err != nil {
		t.Fatalf("resave slb error: %s", err)
	}
	got, err = svc.DescribeSLB(ctx, &slb.DescribeSLBRequest{Id: id})
	if err != nil {
		t.Fatalf("describe slb after update error: %s", err)
	}
	if got.Describe.NetworkType != "classic" || got.Describe.Domain != "it-slb-classic.aliyuncs.com" {
		t.Fatalf("slb update not applied: %+v", got.Describe)
	}

	if _, err := svc.DeleteSLB(ctx, &slb.DeleteSLBRequest{Id: id}); err != nil {
		t.Fatalf("delete slb error: %s", err)
	}
	set, err = svc.QuerySLB(ctx, &slb.QuerySLBRequest{Keywords: "it-slb-1"})
	if err != nil || set.Total != 0 {
		t.Fatalf("deleted slb still queryable: total=%d err=%v", set.Total, err)
	}
}
