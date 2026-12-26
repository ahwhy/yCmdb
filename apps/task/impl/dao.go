package impl

import (
	"context"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/task"
)

func (s *service) insert(ctx context.Context, t *task.Task) error {
	if err := s.db.WithContext(ctx).Create(taskToModel(t)).Error; err != nil {
		return fmt.Errorf("save task info error, %s", err)
	}
	return nil
}

func (s *service) update(ctx context.Context, t *task.Task) error {
	err := s.db.WithContext(ctx).Model(&TaskModel{}).
		Where("id = ?", t.Id).
		Updates(map[string]interface{}{
			"status":        int32(t.Status),
			"message":       t.Message,
			"end_at":        t.EndAt,
			"total_succeed": t.TotalSucceed,
			"total_failed":  t.TotalFailed,
		}).Error
	if err != nil {
		return fmt.Errorf("update task info error, %s", err)
	}
	return nil
}

func (s *service) insertTaskDetail(ctx context.Context, detail *task.Record) error {
	if detail == nil {
		return nil
	}
	if err := s.db.WithContext(ctx).Create(detailToModel(detail)).Error; err != nil {
		return fmt.Errorf("insert task %s detail info error, %s", detail.TaskId, err)
	}
	return nil
}
