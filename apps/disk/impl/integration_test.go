package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/disk"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openDiskITDB(t *testing.T) *gorm.DB {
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

func cleanupDiskIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&DiskDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup disk %s error: %s", id, err)
	}
}

func TestITDiskLifecycle(t *testing.T) {
	db := openDiskITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-disk-1"
	cleanupDiskIT(t, db, id)
	defer cleanupDiskIT(t, db, id)

	d := disk.NewDefaultDisk()
	res := d.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 300
	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = "ap-guangzhou"
	res.Spec.Name = "it-disk-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "it"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Status.Phase = "ATTACHED"
	d.Describe.Type = "data"
	d.Describe.InstanceId = "ins-it-1"
	d.Describe.Size = 100
	d.Describe.Device = "/dev/vdb"
	d.Describe.Portable = true
	d.Describe.Encrypted = true

	if _, err := svc.SaveDisk(ctx, d); err != nil {
		t.Fatalf("save disk error: %s", err)
	}

	got, err := svc.DescribeDisk(ctx, &disk.DescribeDiskRequest{Id: id})
	if err != nil {
		t.Fatalf("describe disk error: %s", err)
	}
	if got.Resource.Meta.Id != id || got.Resource.Spec.ResourceType != resource.TYPE_DISK {
		t.Fatalf("disk resource not persisted: %+v", got.Resource)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("disk audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.Size != 100 || got.Describe.InstanceId != "ins-it-1" || !got.Describe.Encrypted || got.Describe.Device != "/dev/vdb" {
		t.Fatalf("disk describe not persisted: %+v", got.Describe)
	}
	if got.Resource.Spec.Storage != 100 {
		t.Fatalf("disk size not synced to spec.storage: %+v", got.Resource.Spec)
	}

	vendor := resource.VENDOR_TENCENT
	set, err := svc.QueryDisk(ctx, &disk.QueryDiskRequest{Keywords: "it-disk-1", Vendor: &vendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query disk by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	otherVendor := resource.VENDOR_HUAWEI
	set, err = svc.QueryDisk(ctx, &disk.QueryDiskRequest{Keywords: "it-disk-1", Vendor: &otherVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query disk by HUAWEI expect 0, got total=%d err=%v", set.Total, err)
	}

	// 更新描述并校验扩容
	d.Describe.Size = 200
	d.Describe.Device = "/dev/vdc"
	if _, err := svc.SaveDisk(ctx, d); err != nil {
		t.Fatalf("resave disk error: %s", err)
	}
	got, err = svc.DescribeDisk(ctx, &disk.DescribeDiskRequest{Id: id})
	if err != nil {
		t.Fatalf("describe disk after update error: %s", err)
	}
	if got.Describe.Size != 200 || got.Resource.Spec.Storage != 200 || got.Describe.Device != "/dev/vdc" {
		t.Fatalf("disk update not applied: %+v %+v", got.Describe, got.Resource.Spec)
	}

	// 删除后不可查询
	if _, err := svc.DeleteDisk(ctx, &disk.DeleteDiskRequest{Id: id}); err != nil {
		t.Fatalf("delete disk error: %s", err)
	}
	set, err = svc.QueryDisk(ctx, &disk.QueryDiskRequest{Keywords: "it-disk-1"})
	if err != nil || set.Total != 0 {
		t.Fatalf("deleted disk still queryable: total=%d err=%v", set.Total, err)
	}
}
