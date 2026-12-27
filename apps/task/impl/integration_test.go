package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/task"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openTaskITDB(t *testing.T) *gorm.DB {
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

func cleanupTaskIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	if err := db.Where("task_id = ?", id).Delete(&TaskRecordModel{}).Error; err != nil {
		t.Fatalf("cleanup task records error: %s", err)
	}
	if err := db.Where("id = ?", id).Delete(&TaskModel{}).Error; err != nil {
		t.Fatalf("cleanup task error: %s", err)
	}
}

func TestITTaskLifecycle(t *testing.T) {
	db := openTaskITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-task-1"
	cleanupTaskIT(t, db, id)
	defer cleanupTaskIT(t, db, id)

	tk := &task.Task{
		Id:                id,
		Region:            "cn-hangzhou",
		ResourceType:      resource.TYPE_HOST,
		SecretId:          "it-secret-1",
		SecretDescription: "it-secret[it-ak-0001]",
		Timeout:           1800,
		StartAt:           1000,
	}
	if err := svc.insert(ctx, tk); err != nil {
		t.Fatalf("insert task error: %s", err)
	}

	got, err := svc.DescribeTask(ctx, &task.DescribeTaskRequest{Id: id})
	if err != nil {
		t.Fatalf("describe task error: %s", err)
	}
	if got.Region != "cn-hangzhou" || got.SecretId != "it-secret-1" || got.Timeout != 1800 {
		t.Fatalf("task fields not persisted: %+v", got)
	}

	set, err := svc.QueryTask(ctx, &task.QueryTaskRequest{Keywords: "it-ak-0001", PageSize: 10, PageNumber: 1})
	if err != nil {
		t.Fatalf("query task error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query task expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}

	// 写入两条明细并回调更新任务状态
	okRec := task.NewSyncSucceedRecord(id, "i-1", "host-1")
	failRec := task.NewSyncFailedRecord(id, "i-2", "host-2", "boom")
	for _, rec := range []*task.Record{okRec, failRec} {
		tk.AddDetail(rec)
		if err := svc.insertTaskDetail(ctx, rec); err != nil {
			t.Fatalf("insert task detail error: %s", err)
		}
	}
	tk.Status = task.Status_WARNING
	tk.EndAt = 2000
	tk.Message = "one failed"
	svc.SyncTaskCallback(tk)

	got, err = svc.DescribeTask(ctx, &task.DescribeTaskRequest{Id: id})
	if err != nil {
		t.Fatalf("describe task after update error: %s", err)
	}
	if got.Status != task.Status_WARNING || got.TotalSucceed != 1 || got.TotalFailed != 1 || got.EndAt != 2000 || got.Message != "one failed" {
		t.Fatalf("task update not applied: %+v", got)
	}

	recSet, err := svc.QueryTaskRecord(ctx, &task.QueryTaskRecordRequest{TaskId: id})
	if err != nil {
		t.Fatalf("query task record error: %s", err)
	}
	if recSet.Total != 2 || len(recSet.Items) != 2 {
		t.Fatalf("query task record expect 2, got total=%d items=%d", recSet.Total, len(recSet.Items))
	}
}
