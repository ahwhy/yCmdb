package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openRDSITDB(t *testing.T) *gorm.DB {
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

func cleanupRDSIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&RDSDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup rds %s error: %s", id, err)
	}
}

func TestITRDSLifecycle(t *testing.T) {
	db := openRDSITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-rds-1"
	cleanupRDSIT(t, db, id)
	defer cleanupRDSIT(t, db, id)

	r := rds.NewDefaultRDS()
	res := r.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 200
	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = "ap-shanghai"
	res.Spec.Zone = "ap-shanghai-2"
	res.Spec.Name = "it-rds-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "data"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Cost.PayModeDetail = "PostPaid"
	res.Status.Phase = "RUNNING"
	res.Status.PrivateAddress = []string{"10.0.1.10"}
	r.Describe.EngineType = "MYSQL"
	r.Describe.EngineVersion = "8.0"
	r.Describe.InstanceClass = "cdb.n1.large"
	r.Describe.Cpu = 4
	r.Describe.Memory = 16000
	r.Describe.StorageCapacity = 500
	r.Describe.SecurityIpList = []string{"10.0.0.0/8", "192.168.0.0/16"}
	r.Describe.Port = 3306
	r.Describe.Extra = map[string]string{"deploy_mode": "mixed"}

	if _, err := svc.SaveRDS(ctx, r); err != nil {
		t.Fatalf("save rds error: %s", err)
	}

	set, err := svc.QueryRDS(ctx, &rds.QueryRDSRequest{})
	if err != nil {
		t.Fatalf("query rds error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query rds expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}
	got := set.Items[0]
	if got.Resource.Meta.Id != id || got.Resource.Spec.Name != "it-rds-1" {
		t.Fatalf("rds base fields not persisted: %+v", got.Resource)
	}
	if len(got.Resource.Spec.Tags) != 1 || got.Resource.Spec.Tags[0].Value != "data" {
		t.Fatalf("rds tags not persisted: %+v", got.Resource.Spec.Tags)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("rds audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.EngineType != "MYSQL" || got.Describe.Cpu != 4 || got.Describe.StorageCapacity != 500 || got.Describe.Port != 3306 {
		t.Fatalf("rds describe not persisted: %+v", got.Describe)
	}
	if len(got.Describe.SecurityIpList) != 2 || got.Describe.Extra["deploy_mode"] != "mixed" {
		t.Fatalf("rds slice/extra not persisted: %+v", got.Describe)
	}

	// 关键字 + 厂商组合过滤
	tencentVendor := resource.VENDOR_TENCENT
	huaweiVendor := resource.VENDOR_HUAWEI
	set, err = svc.QueryRDS(ctx, &rds.QueryRDSRequest{Keywords: "it-rds-1", Vendor: &tencentVendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query rds by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	set, err = svc.QueryRDS(ctx, &rds.QueryRDSRequest{Keywords: "it-rds-1", Vendor: &huaweiVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query rds by HUAWEI expect 0, got total=%d err=%v", set.Total, err)
	}

	// 更新同一资源
	r.Describe.Cpu = 8
	r.Describe.SecurityIpList = []string{"10.0.0.0/8"}
	if _, err := svc.SaveRDS(ctx, r); err != nil {
		t.Fatalf("resave rds error: %s", err)
	}
	set, err = svc.QueryRDS(ctx, &rds.QueryRDSRequest{})
	if err != nil {
		t.Fatalf("query rds after update error: %s", err)
	}
	if set.Total != 1 || set.Items[0].Describe.Cpu != 8 || len(set.Items[0].Describe.SecurityIpList) != 1 {
		t.Fatalf("rds update not applied: total=%d desc=%+v", set.Total, set.Items[0].Describe)
	}
}
