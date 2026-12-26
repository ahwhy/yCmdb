package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/task"
)

func TestTaskModelRoundTrip(t *testing.T) {
	in := &task.Task{
		Id:                "task-1",
		Region:            "cn-hangzhou",
		ResourceType:      resource.Type_HOST,
		SecretId:          "sec-1",
		SecretDescription: "aliyun[ak]",
		Timeout:           1800,
		Status:            task.Status_RUNNING,
		Message:           "",
		StartAt:           100,
		EndAt:             200,
		TotalSucceed:      3,
		TotalFailed:       1,
	}

	m := taskToModel(in)
	if m.CredentialId != "sec-1" || m.CredentialDesc != "aliyun[ak]" {
		t.Fatalf("secret fields should map to credential columns: %+v", m)
	}

	got := modelToTask(m)
	if got.Id != in.Id || got.SecretId != in.SecretId || got.SecretDescription != in.SecretDescription {
		t.Fatalf("task not restored: %+v", got)
	}
	if got.ResourceType != resource.Type_HOST || got.Status != task.Status_RUNNING {
		t.Fatalf("enums not restored: %+v", got)
	}
	if got.TotalSucceed != 3 || got.TotalFailed != 1 || got.StartAt != 100 || got.EndAt != 200 {
		t.Fatalf("counters/time not restored: %+v", got)
	}

	d := &task.Record{TaskId: "task-1", InstanceId: "i-1", Name: "web-1", IsSuccess: true, Message: "", CreateAt: 300}
	dm := detailToModel(d)
	if dm.InstanceName != "web-1" || !dm.IsSuccess {
		t.Fatalf("detail model mismatch: %+v", dm)
	}
	dg := modelToDetail(dm)
	if dg.Name != "web-1" || dg.TaskId != "task-1" || !dg.IsSuccess {
		t.Fatalf("detail not restored: %+v", dg)
	}
}
