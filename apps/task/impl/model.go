package impl

import (
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/task"
)

// TaskModel 对应 task 表
type TaskModel struct {
	Id             string `gorm:"column:id;primaryKey"`
	Region         string `gorm:"column:region"`
	ResourceType   int32  `gorm:"column:resource_type"`
	CredentialId   string `gorm:"column:credential_id"`
	CredentialDesc string `gorm:"column:credential_desc"`
	Timeout        int32  `gorm:"column:timeout"`
	Status         int32  `gorm:"column:status"`
	Message        string `gorm:"column:message"`
	StartAt        int64  `gorm:"column:start_at"`
	EndAt          int64  `gorm:"column:end_at"`
	TotalSucceed   int64  `gorm:"column:total_succeed"`
	TotalFailed    int64  `gorm:"column:total_failed"`
	Domain         string `gorm:"column:domain"`
	Namespace      string `gorm:"column:namespace"`
}

func (TaskModel) TableName() string { return "task" }

// TaskRecordModel 对应 task_record 表
type TaskRecordModel struct {
	InstanceId   string `gorm:"column:instance_id"`
	InstanceName string `gorm:"column:instance_name"`
	IsSuccess    bool   `gorm:"column:is_success"`
	Message      string `gorm:"column:message"`
	TaskId       string `gorm:"column:task_id"`
	CreateAt     int64  `gorm:"column:create_at"`
}

func (TaskRecordModel) TableName() string { return "task_record" }

func taskToModel(t *task.Task) *TaskModel {
	return &TaskModel{
		Id:             t.Id,
		Region:         t.Region,
		ResourceType:   int32(t.ResourceType),
		CredentialId:   t.SecretId,
		CredentialDesc: t.SecretDescription,
		Timeout:        t.Timeout,
		Status:         int32(t.Status),
		Message:        t.Message,
		StartAt:        t.StartAt,
		EndAt:          t.EndAt,
		TotalSucceed:   t.TotalSucceed,
		TotalFailed:    t.TotalFailed,
	}
}

func modelToTask(m *TaskModel) *task.Task {
	if m == nil {
		return task.NewDefaultTask()
	}
	return &task.Task{
		Id:                m.Id,
		Region:            m.Region,
		ResourceType:      resource.Type(m.ResourceType),
		SecretId:          m.CredentialId,
		SecretDescription: m.CredentialDesc,
		Timeout:           m.Timeout,
		Status:            task.Status(m.Status),
		Message:           m.Message,
		StartAt:           m.StartAt,
		EndAt:             m.EndAt,
		TotalSucceed:      m.TotalSucceed,
		TotalFailed:       m.TotalFailed,
	}
}

func detailToModel(d *task.Record) *TaskRecordModel {
	return &TaskRecordModel{
		InstanceId:   d.InstanceId,
		InstanceName: d.Name,
		IsSuccess:    d.IsSuccess,
		Message:      d.Message,
		TaskId:       d.TaskId,
		CreateAt:     d.CreateAt,
	}
}

func modelToDetail(m *TaskRecordModel) *task.Record {
	return &task.Record{
		TaskId:     m.TaskId,
		CreateAt:   m.CreateAt,
		InstanceId: m.InstanceId,
		Name:       m.InstanceName,
		IsSuccess:  m.IsSuccess,
		Message:    m.Message,
	}
}
