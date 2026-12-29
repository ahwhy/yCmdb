package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/eip"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openEIPITDB(t *testing.T) *gorm.DB {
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

func cleanupEIPIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&EIPDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup eip %s error: %s", id, err)
	}
}

func TestITEIPLifecycle(t *testing.T) {
	db := openEIPITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-eip-1"
	cleanupEIPIT(t, db, id)
	defer cleanupEIPIT(t, db, id)

	e := eip.NewDefaultEIP()
	res := e.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 500
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Name = "it-eip-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "it"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Status.Phase = "Available"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	e.Describe.Isp = "BGP"
	e.Describe.BandWidth = "100"
	e.Describe.InstanceId = "nat-it-1"
	e.Describe.InstanceType = "NAT"
	e.Describe.Mode = "NAT"

	if _, err := svc.SaveEIP(ctx, e); err != nil {
		t.Fatalf("save eip error: %s", err)
	}

	got, err := svc.DescribeEIP(ctx, &eip.DescribeEIPRequest{Id: id})
	if err != nil {
		t.Fatalf("describe eip error: %s", err)
	}
	if got.Resource.Meta.Id != id || got.Resource.Spec.ResourceType != resource.TYPE_EIP {
		t.Fatalf("eip resource not persisted: %+v", got.Resource)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("eip audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.Isp != "BGP" || got.Describe.BandWidth != "100" || got.Describe.InstanceId != "nat-it-1" || got.Describe.Mode != "NAT" {
		t.Fatalf("eip describe not persisted: %+v", got.Describe)
	}
	if got.Resource.Spec.BandWidth != 100 {
		t.Fatalf("eip bandwidth not synced to spec: %+v", got.Resource.Spec)
	}

	vendor := resource.VENDOR_ALIYUN
	set, err := svc.QueryEIP(ctx, &eip.QueryEIPRequest{Keywords: "it-eip-1", Vendor: &vendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query eip by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	otherVendor := resource.VENDOR_HUAWEI
	set, err = svc.QueryEIP(ctx, &eip.QueryEIPRequest{Keywords: "it-eip-1", Vendor: &otherVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query eip by HUAWEI expect 0, got total=%d err=%v", set.Total, err)
	}

	e.Describe.BandWidth = "200"
	if _, err := svc.SaveEIP(ctx, e); err != nil {
		t.Fatalf("resave eip error: %s", err)
	}
	got, err = svc.DescribeEIP(ctx, &eip.DescribeEIPRequest{Id: id})
	if err != nil {
		t.Fatalf("describe eip after update error: %s", err)
	}
	if got.Describe.BandWidth != "200" || got.Resource.Spec.BandWidth != 200 {
		t.Fatalf("eip update not applied: %+v %+v", got.Describe, got.Resource.Spec)
	}

	if _, err := svc.DeleteEIP(ctx, &eip.DeleteEIPRequest{Id: id}); err != nil {
		t.Fatalf("delete eip error: %s", err)
	}
	set, err = svc.QueryEIP(ctx, &eip.QueryEIPRequest{Keywords: "it-eip-1"})
	if err != nil || set.Total != 0 {
		t.Fatalf("deleted eip still queryable: total=%d err=%v", set.Total, err)
	}
}
