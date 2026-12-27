package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/pb/page"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openBillITDB(t *testing.T) *gorm.DB {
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

func cleanupBillIT(t *testing.T, db *gorm.DB, taskIds []string, resIds []string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("task_id IN ?", taskIds).Delete(&BillRaw{}).Error; err != nil {
			return err
		}
		if err := tx.Where("task_id IN ?", taskIds).Delete(&BillResource{}).Error; err != nil {
			return err
		}
		if err := tx.Where("resource_id IN ?", resIds).Delete(&BillResource{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, resIds)
	})
	if err != nil {
		t.Fatalf("cleanup bill it error: %s", err)
	}
}

func newBillSample(vendor resource.VENDOR, taskId, resId, name string, real, outstanding float64) *bill.Bill {
	b := bill.NewDefaultBill()
	b.TaskId = taskId
	b.Vendor = vendor
	b.Month = "2026-12"
	b.OwnerId = "acc-1"
	b.OwnerName = "main-account"
	b.ProductType = "cloud_server"
	b.ProductCode = "cvm"
	b.ProductDetail = "CVM Standard"
	b.PayMode = resource.PAY_MODE_POST_PAY
	b.InstanceId = resId
	b.InstanceName = name
	b.RegionCode = "ap-shanghai"
	b.RegionName = "上海"
	b.Cost.RealCost = real
	b.Cost.OutstandingAmount = outstanding
	return b
}

func TestITBillLifecycle(t *testing.T) {
	db := openBillITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	task1, task2 := "it-bill-task-1", "it-bill-task-2"
	res1, res2 := "it-bill-res-1", "it-bill-res-2"
	cleanupBillIT(t, db, []string{task1, task2}, []string{res1, res2})
	defer cleanupBillIT(t, db, []string{task1, task2}, []string{res1, res2})

	// 准备一条带 domain/namespace/env 和标签的资源，用于验证聚合时的归属回填
	res := resource.NewDefaultResource(resource.TYPE_HOST)
	res.Meta.Id = res1
	res.Meta.Domain = "it-domain"
	res.Meta.Namespace = "it-ns"
	res.Meta.Env = "prod"
	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.ResourceType = resource.TYPE_HOST
	res.Spec.Name = "it-bill-host"
	res.Spec.Tags = []*resource.Tag{{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "env", Value: "prod", Weight: 1}}
	if err := db.Transaction(func(tx *gorm.DB) error { return store.SaveResource(tx, res) }); err != nil {
		t.Fatalf("save resource error: %s", err)
	}

	// 同步 3 条原始账单: 资源 1 两条(待聚合), 资源 2 一条
	rows := []*bill.Bill{
		newBillSample(resource.VENDOR_TENCENT, task1, res1, "it-bill-host", 10.5, 0),
		newBillSample(resource.VENDOR_TENCENT, task1, res1, "it-bill-host", 20.25, 1.5),
		newBillSample(resource.VENDOR_TENCENT, task1, res2, "it-bill-other", 5, 0),
	}
	for _, row := range rows {
		if _, err := svc.SyncBill(ctx, row); err != nil {
			t.Fatalf("sync bill error: %s", err)
		}
	}

	// 确认前聚合表为空
	set, err := svc.QueryBill(ctx, &bill.QueryBillRequest{Month: "2026-12", Vendor: vendorPtr(resource.VENDOR_TENCENT), Page: &page.PageRequest{PageSize: 10, PageNumber: 1}})
	if err != nil {
		t.Fatalf("query bill before confirm error: %s", err)
	}
	if set.Total != 0 {
		t.Fatalf("expect no bill before confirm, got %d", set.Total)
	}

	// 确认账单
	confirmed, err := svc.ConfirmBill(ctx, &bill.ConfirmBillRequest{TaskId: task1})
	if err != nil {
		t.Fatalf("confirm bill error: %s", err)
	}
	if confirmed.Total != 2 || len(confirmed.Items) != 2 {
		t.Fatalf("confirm expect 2 aggregated rows, got total=%d items=%d", confirmed.Total, len(confirmed.Items))
	}
	if confirmed.Sum.RealCost != 35.75 {
		t.Fatalf("confirm sum real cost = %v", confirmed.Sum.RealCost)
	}

	// 查询并验证聚合与归属字段
	set, err = svc.QueryBill(ctx, &bill.QueryBillRequest{Month: "2026-12", Vendor: vendorPtr(resource.VENDOR_TENCENT), Page: &page.PageRequest{PageSize: 1, PageNumber: 1}})
	if err != nil {
		t.Fatalf("query bill error: %s", err)
	}
	if set.Total != 2 || len(set.Items) != 1 {
		t.Fatalf("query bill expect total=2 items=1, got total=%d items=%d", set.Total, len(set.Items))
	}
	if set.Sum.RealCost != 35.75 {
		t.Fatalf("query sum real cost = %v", set.Sum.RealCost)
	}

	// 带条件筛选: 资源 1
	set, err = svc.QueryBill(ctx, &bill.QueryBillRequest{
		Month:       "2026-12",
		Vendor:      vendorPtr(resource.VENDOR_TENCENT),
		Domain:      "it-domain",
		Namespace:   "it-ns",
		Env:         "prod",
		AccountId:   "acc-1",
		RegionCode:  "ap-shanghai",
		ProductCode: "cvm",
		InstanceId:  res1,
		Tags:        []*resource.Tag{{Key: "env", Value: "prod"}},
		Page:        &page.PageRequest{PageSize: 10, PageNumber: 1},
	})
	if err != nil {
		t.Fatalf("query bill with filters error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("filtered query expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}
	item := set.Items[0]
	if item.InstanceId != res1 || item.Cost.RealCost != 30.75 || item.Cost.OutstandingAmount != 1.5 {
		t.Fatalf("aggregated bill wrong: %+v cost=%+v", item, item.Cost)
	}
	if item.Domain != "it-domain" || item.Namespace != "it-ns" || item.Env != "prod" || item.Month != "2026-12" {
		t.Fatalf("bill owner fields wrong: domain=%s ns=%s env=%s month=%s", item.Domain, item.Namespace, item.Env, item.Month)
	}

	// 新的任务同步同月数据并确认: 旧数据作废
	if _, err := svc.SyncBill(ctx, newBillSample(resource.VENDOR_TENCENT, task2, res2, "it-bill-other", 8, 0)); err != nil {
		t.Fatalf("sync bill task2 error: %s", err)
	}
	confirmed, err = svc.ConfirmBill(ctx, &bill.ConfirmBillRequest{TaskId: task2})
	if err != nil {
		t.Fatalf("confirm bill task2 error: %s", err)
	}
	if confirmed.Total != 1 || confirmed.Items[0].InstanceId != res2 || confirmed.Items[0].Cost.RealCost != 8 {
		t.Fatalf("confirm task2 result wrong: total=%d", confirmed.Total)
	}
	set, err = svc.QueryBill(ctx, &bill.QueryBillRequest{Month: "2026-12", Vendor: vendorPtr(resource.VENDOR_TENCENT), Page: &page.PageRequest{PageSize: 10, PageNumber: 1}})
	if err != nil {
		t.Fatalf("query bill after reconfirm error: %s", err)
	}
	if set.Total != 1 || set.Items[0].InstanceId != res2 {
		t.Fatalf("old month data should be replaced, got total=%d", set.Total)
	}

	// 删除任务账单
	delSet, err := svc.DeleteBill(ctx, &bill.DeleteBillRequest{TaskId: task2})
	if err != nil {
		t.Fatalf("delete bill error: %s", err)
	}
	if delSet.Total != 1 {
		t.Fatalf("delete bill expect 1 raw row removed, got %d", delSet.Total)
	}
	set, err = svc.QueryBill(ctx, &bill.QueryBillRequest{Month: "2026-12", Vendor: vendorPtr(resource.VENDOR_TENCENT), Page: &page.PageRequest{PageSize: 10, PageNumber: 1}})
	if err != nil {
		t.Fatalf("query bill after delete error: %s", err)
	}
	if set.Total != 0 {
		t.Fatalf("expect 0 after delete, got %d", set.Total)
	}
}

func vendorPtr(v resource.VENDOR) *resource.VENDOR { return &v }
