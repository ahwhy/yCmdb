package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openHostITDB(t *testing.T) *gorm.DB {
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

func cleanupHostIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&HostDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup host %s error: %s", id, err)
	}
}

func TestITHostLifecycle(t *testing.T) {
	db := openHostITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-host-1"
	cleanupHostIT(t, db, id)
	defer cleanupHostIT(t, db, id)

	h := host.NewDefaultHost()
	h.Base.Id = id
	h.Base.InstanceId = id
	h.Base.Vendor = resource.Vendor_ALIYUN
	h.Base.Region = "cn-hangzhou"
	h.Base.Zone = "cn-hangzhou-a"
	h.Base.CreateAt = 100
	h.Base.SecretId = "it-secret-1"
	h.Information.Name = "it-host-1"
	h.Information.Status = "Running"
	h.Information.Category = "ecs"
	h.Information.Type = "ecs.g7.large"
	h.Information.PublicIp = []string{"1.2.3.4"}
	h.Information.PrivateIp = []string{"10.0.0.5"}
	h.Information.Tags = map[string]string{"env": "it"}
	h.Describe.Cpu = 4
	h.Describe.Memory = 8192
	h.Describe.SerialNumber = "sn-it-1"
	h.Describe.OsType = "linux"
	h.Describe.SecurityGroups = []string{"sg-1", "sg-2"}
	h.Describe.KeyPairName = []string{"kp-1"}
	h.Describe.InternetMaxBandwidthOut = 100

	if _, err := svc.SaveHost(ctx, h); err != nil {
		t.Fatalf("save host error: %s", err)
	}

	got, err := svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id))
	if err != nil {
		t.Fatalf("describe host error: %s", err)
	}
	if got.Information.Name != "it-host-1" || got.Describe.Cpu != 4 || got.Describe.SerialNumber != "sn-it-1" {
		t.Fatalf("host fields not persisted: %+v", got)
	}
	if len(got.Describe.SecurityGroups) != 2 || len(got.Information.PublicIp) != 1 {
		t.Fatalf("host slices not persisted: info=%+v desc=%+v", got.Information, got.Describe)
	}
	if len(got.Information.Tags) != 1 || got.Information.Tags["env"] != "it" {
		t.Fatalf("host tags not persisted: %+v", got.Information.Tags)
	}

	set, err := svc.QueryHost(ctx, &host.QueryHostRequest{Keywords: "it-host-1"})
	if err != nil {
		t.Fatalf("query host error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query host expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}

	// PUT 更新
	upd, err := svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id))
	if err != nil {
		t.Fatalf("describe host before update error: %s", err)
	}
	upd.Information.Name = "it-host-1-renamed"
	upd.Describe.Cpu = 8
	if _, err := svc.UpdateHost(ctx, &host.UpdateHostRequest{
		Id:         id,
		UpdateMode: host.UpdateMode_PUT,
		UpdateHostData: &host.UpdateHostData{
			Information: upd.Information,
			Describe:    upd.Describe,
		},
	}); err != nil {
		t.Fatalf("update host error: %s", err)
	}
	got, err = svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id))
	if err != nil {
		t.Fatalf("describe host after update error: %s", err)
	}
	if got.Information.Name != "it-host-1-renamed" || got.Describe.Cpu != 8 {
		t.Fatalf("host update not applied: name=%s cpu=%d", got.Information.Name, got.Describe.Cpu)
	}

	// SaveOrUpdateHost 使用相同 instance id 应更新而不是新增
	again := host.NewDefaultHost()
	again.Base.InstanceId = id
	again.Base.Vendor = resource.Vendor_ALIYUN
	again.Information.Name = "it-host-1-upsert"
	again.Information.PrivateIp = []string{"10.0.0.6"}
	if _, err := svc.SaveOrUpdateHost(ctx, again); err != nil {
		t.Fatalf("save or update host error: %s", err)
	}
	set, err = svc.QueryHost(ctx, &host.QueryHostRequest{Keywords: "it-host-1-upsert"})
	if err != nil {
		t.Fatalf("query host after upsert error: %s", err)
	}
	if set.Total != 1 {
		t.Fatalf("upsert should not duplicate host, got total=%d", set.Total)
	}

	if _, err := svc.DeleteHost(ctx, host.NewDeleteHostRequestWithID(id)); err != nil {
		t.Fatalf("delete host error: %s", err)
	}
	if _, err := svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id)); err == nil {
		t.Fatalf("expect not found after delete")
	}
}
