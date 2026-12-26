package impl

import (
	"context"
	"errors"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"
	"github.com/ahwhy/yCmdb/conf"

	"github.com/infraboard/mcube/exception"
	"gorm.io/gorm"
)

// 任务回调
type SyncTaskCallback func(*task.Task)

// 通过回调更新任务状态
func (s *service) SyncTaskCallback(t *task.Task) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.update(ctx, t); err != nil {
		s.log.Error(err)
	}
}

func (s *service) CreatTask(ctx context.Context, req *task.CreateTaskRequst) (*task.Task, error) {
	if req == nil {
		return nil, exception.NewBadRequest("create task request required")
	}
	t, err := task.NewTaskFromReq(req)
	if err != nil {
		return nil, err
	}

	sec, err := s.secret.DescribeSecret(ctx, secret.NewDescribeSecretRequest(req.SecretId))
	if err != nil {
		return nil, err
	}
	t.UpdateSecretDesc(sec.ShortDesc())

	// 如果不是vsphere 需要检查region
	if !(sec.Vendor.Equal(resource.Vendor_VSPHERE) || req.ResourceType.IsIn(resource.Type_BILL)) {
		if req.Region == "" {
			return nil, exception.NewBadRequest("region required")
		}
		if !sec.IsAllowRegion(req.Region) {
			return nil, exception.NewBadRequest("this secret not allow sync region %s", req.Region)
		}
	}

	// 解密secret, 解密失败直接返回，避免使用密文调用云API
	if err := sec.DecryptAPISecret(conf.C().App.EncryptKey); err != nil {
		return nil, exception.NewInternalServerError("decrypt api secret error, %s", err)
	}

	// 先记录任务, 再异步执行同步逻辑, 避免回调更新任务时记录尚不存在
	if err := s.insert(ctx, t); err != nil {
		return nil, exception.NewInternalServerError(err.Error())
	}

	// 资源同步
	syncCtx, cancel := context.WithTimeout(context.Background(), time.Minute*30)
	switch req.ResourceType {
	case resource.Type_HOST:
		go func() {
			defer cancel()
			s.syncHost(syncCtx, sec, t, s.SyncTaskCallback)
		}()
	case resource.Type_BILL:
		go func() {
			defer cancel()
			s.syncBill(syncCtx, sec, t, s.SyncTaskCallback)
		}()
	case resource.Type_RDS:
		go func() {
			defer cancel()
			s.syncRds(syncCtx, sec, t, s.SyncTaskCallback)
		}()
	default:
		cancel()
	}

	return t, nil
}

func (s *service) queryTasks(ctx context.Context, req *task.QueryTaskRequest) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&TaskModel{})
	if req.Keywords != "" {
		like := "%" + req.Keywords + "%"
		q = q.Where("id LIKE ? OR message LIKE ? OR credential_desc LIKE ?", like, like, like)
	}
	return q
}

func (s *service) QueryTask(ctx context.Context, req *task.QueryTaskRequest) (*task.TaskSet, error) {
	if req == nil {
		req = &task.QueryTaskRequest{PageSize: 20, PageNumber: 1}
	}
	pageSize := req.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	pageNumber := req.PageNumber
	if pageNumber == 0 {
		pageNumber = 1
	}

	var total int64
	if err := s.queryTasks(ctx, req).Count(&total).Error; err != nil {
		return nil, exception.NewInternalServerError("count task error, %s", err)
	}

	var records []TaskModel
	err := s.queryTasks(ctx, req).
		Order("start_at DESC").
		Offset(int((pageNumber - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&records).Error
	if err != nil {
		return nil, exception.NewInternalServerError("query task error, %s", err)
	}

	set := task.NewTaskSet()
	set.Total = total
	for i := range records {
		set.Add(modelToTask(&records[i]))
	}
	return set, nil
}

func (s *service) DescribeTask(ctx context.Context, req *task.DescribeTaskRequest) (*task.Task, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("task id required")
	}
	var m TaskModel
	err := s.db.WithContext(ctx).Where("id = ?", req.Id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, exception.NewNotFound("task %s not found", req.Id)
	}
	if err != nil {
		return nil, exception.NewInternalServerError("describe task error, %s", err)
	}
	return modelToTask(&m), nil
}

func (s *service) QueryTaskRecord(ctx context.Context, req *task.QueryTaskRecordRequest) (*task.RecordSet, error) {
	if req == nil || req.TaskId == "" {
		return nil, exception.NewBadRequest("task_id required")
	}
	q := s.db.WithContext(ctx).Model(&TaskRecordModel{}).Where("task_id = ?", req.TaskId)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, exception.NewInternalServerError("count task record error, %s", err)
	}

	var records []TaskRecordModel
	if err := s.db.WithContext(ctx).
		Where("task_id = ?", req.TaskId).
		Order("create_at DESC").
		Find(&records).Error; err != nil {
		return nil, exception.NewInternalServerError("query task record error, %s", err)
	}

	set := task.NewRecordSet()
	set.Total = total
	for i := range records {
		set.Add(modelToDetail(&records[i]))
	}
	return set, nil
}
