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
	res := h.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 100
	res.Meta.CredentialId = "it-secret-1"
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Zone = "cn-hangzhou-a"
	res.Spec.Name = "it-host-1"
	res.Spec.Category = "ecs"
	res.Spec.Type = "ecs.g7.large"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "it"})
	res.Cost.PayMode = resource.PAY_MODE_PRE_PAY
	res.Cost.PayModeDetail = "PrePaid"
	res.Status.Phase = "Running"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	res.Status.PrivateAddress = []string{"10.0.0.5"}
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
	if got.Resource.Spec.Name != "it-host-1" || got.Describe.Cpu != 4 || got.Describe.SerialNumber != "sn-it-1" {
		t.Fatalf("host fields not persisted: %+v", got)
	}
	if len(got.Describe.SecurityGroups) != 2 || len(got.Resource.Status.PublicAddress) != 1 {
		t.Fatalf("host slices not persisted: res=%+v desc=%+v", got.Resource, got.Describe)
	}
	if len(got.Resource.Spec.Tags) != 1 || got.Resource.Spec.Tags[0].Key != "env" || got.Resource.Spec.Tags[0].Value != "it" {
		t.Fatalf("host tags not persisted: %+v", got.Resource.Spec.Tags)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("audit fields not persisted: %+v", got.Resource.Meta)
	}

	set, err := svc.QueryHost(ctx, &host.QueryHostRequest{Keywords: "it-host-1"})
	if err != nil {
		t.Fatalf("query host error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query host expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}

	// 关键字 + 厂商组合过滤
	aliVendor := resource.VENDOR_ALIYUN
	tencentVendor := resource.VENDOR_TENCENT
	set, err = svc.QueryHost(ctx, &host.QueryHostRequest{Keywords: "it-host-1", Vendor: &aliVendor})
	if err != nil || set.Total != 1 {
		t.Fatalf("query host by ALIYUN expect 1, got total=%d err=%v", set.Total, err)
	}
	set, err = svc.QueryHost(ctx, &host.QueryHostRequest{Keywords: "it-host-1", Vendor: &tencentVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query host by TENCENT expect 0, got total=%d err=%v", set.Total, err)
	}

	// PUT 更新
	upd, err := svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id))
	if err != nil {
		t.Fatalf("describe host before update error: %s", err)
	}
	upd.Resource.Spec.Name = "it-host-1-renamed"
	upd.Describe.Cpu = 8
	if _, err := svc.UpdateHost(ctx, &host.UpdateHostRequest{
		Id:         id,
		UpdateMode: host.UpdateMode_PUT,
		UpdateHostData: &host.UpdateHostData{
			Spec:     upd.Resource.Spec,
			Describe: upd.Describe,
		},
	}); err != nil {
		t.Fatalf("update host error: %s", err)
	}
	got, err = svc.DescribeHost(ctx, host.NewDescribeHostRequestWithID(id))
	if err != nil {
		t.Fatalf("describe host after update error: %s", err)
	}
	if got.Resource.Spec.Name != "it-host-1-renamed" || got.Describe.Cpu != 8 {
		t.Fatalf("host update not applied: name=%s cpu=%d", got.Resource.Spec.Name, got.Describe.Cpu)
	}
	if got.Resource.Meta.CreateBy != h.Resource.Meta.CreateBy {
		t.Fatalf("create_by should unchanged: got=%q want=%q", got.Resource.Meta.CreateBy, h.Resource.Meta.CreateBy)
	}

	// SaveOrUpdateHost 使用相同 id 应更新而不是新增
	again := host.NewDefaultHost()
	again.Resource.Meta.Id = id
	again.Resource.Spec.Vendor = resource.VENDOR_ALIYUN
	again.Resource.Spec.Name = "it-host-1-upsert"
	again.Resource.Status.PrivateAddress = []string{"10.0.0.6"}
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
