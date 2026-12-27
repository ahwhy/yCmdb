package impl

import (
	"context"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"
	"github.com/ahwhy/yCmdb/conf"
	"github.com/ahwhy/yCmdb/metrics"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/logger"
	"google.golang.org/protobuf/proto"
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
	if !req.ResourceType.IsIn(resource.TYPE_HOST, resource.TYPE_RDS, resource.TYPE_BILL) {
		return nil, exception.NewBadRequest("unsupport resource type %s", req.ResourceType)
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
	if !(sec.Vendor.Equal(resource.VENDOR_VSPHERE) || req.ResourceType.IsIn(resource.TYPE_BILL)) {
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

	// 任务超时: 请求指定优先(timeout 秒), 否则使用配置默认值
	timeoutSec := int64(conf.C().Task.SyncTimeoutSecond)
	if req.Timeout > 0 {
		timeoutSec = req.Timeout
	}
	if timeoutSec <= 0 {
		timeoutSec = 1800
	}
	if timeoutSec > math.MaxInt32 {
		timeoutSec = math.MaxInt32
	}
	t.Timeout = int32(timeoutSec)

	// 并发控制: 获取全局/单凭证同步槽位, 超额排队超时返回 429
	release, wait, reason, acqErr := s.getLimiter().Acquire(ctx, sec.Id)
	if acqErr != nil {
		metrics.TaskRejectedTotal.WithLabelValues(req.ResourceType.String(), reason).Inc()
		s.log.Warnw("sync task rejected by concurrency limit",
			logger.Field{Key: "secret_id", Value: sec.Id},
			logger.Field{Key: "resource_type", Value: req.ResourceType.String()},
			logger.Field{Key: "reason", Value: reason},
			logger.Field{Key: "error", Value: acqErr.Error()},
		)
		return nil, exception.NewAPIException("yCmdb", http.StatusTooManyRequests, "同步任务并发已满",
			"too many concurrent sync tasks (%s), please retry later", reason)
	}
	if wait > 0 {
		metrics.TaskQueueWait.Observe(wait.Seconds())
	}

	// 先记录任务, 再异步执行同步逻辑, 避免回调更新任务时记录尚不存在
	if err := s.insert(ctx, t); err != nil {
		release()
		return nil, exception.NewInternalServerError(err.Error())
	}

	// 返回给调用方的是初始状态快照: 异步协程会持续修改 t(状态/耗时/成功失败计数),
	// 直接返回 t 会与 gRPC 序列化/JSON 编码产生数据竞争。
	snapshot := proto.Clone(t).(*task.Task)

	// 异步执行同步逻辑; 审计操作人统一记为 task:<task_id>
	syncCtx, cancel := context.WithTimeout(
		store.WithActor(context.Background(), "task:"+t.Id),
		time.Duration(timeoutSec)*time.Second,
	)
	go func() {
		defer release()
		defer cancel()

		start := time.Now()
		metrics.TaskCreatedTotal.WithLabelValues(req.ResourceType.String()).Inc()
		metrics.TaskRunning.Inc()
		defer func() {
			metrics.TaskRunning.Dec()
			metrics.TaskSyncDuration.WithLabelValues(req.ResourceType.String(), t.Status.String()).Observe(time.Since(start).Seconds())
			s.log.Infow("sync task finished",
				logger.Field{Key: "task_id", Value: t.Id},
				logger.Field{Key: "resource_type", Value: req.ResourceType.String()},
				logger.Field{Key: "secret_id", Value: sec.Id},
				logger.Field{Key: "status", Value: t.Status.String()},
				logger.Field{Key: "total_succeed", Value: t.TotalSucceed},
				logger.Field{Key: "total_failed", Value: t.TotalFailed},
				logger.Field{Key: "duration_ms", Value: float64(time.Since(start).Milliseconds())},
			)
		}()

		s.log.Infow("sync task started",
			logger.Field{Key: "task_id", Value: t.Id},
			logger.Field{Key: "resource_type", Value: req.ResourceType.String()},
			logger.Field{Key: "secret_id", Value: sec.Id},
			logger.Field{Key: "region", Value: t.Region},
			logger.Field{Key: "timeout_second", Value: timeoutSec},
		)

		switch req.ResourceType {
		case resource.TYPE_HOST:
			s.syncHost(syncCtx, sec, t, s.SyncTaskCallback)
		case resource.TYPE_BILL:
			s.syncBill(syncCtx, sec, t, s.SyncTaskCallback)
		case resource.TYPE_RDS:
			s.syncRds(syncCtx, sec, t, s.SyncTaskCallback)
		}
	}()

	return snapshot, nil
}

func (s *service) queryTasks(ctx context.Context, req *task.QueryTaskRequest) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&TaskModel{})
	if req.ResourceType != nil {
		q = q.Where("resource_type = ?", int32(*req.ResourceType))
	}
	if req.Keywords != "" {
		like := "%" + req.Keywords + "%"
		q = q.Where("(id LIKE ? OR message LIKE ? OR credential_desc LIKE ?)", like, like, like)
	}
	return q
}

func (s *service) QueryTask(ctx context.Context, req *task.QueryTaskRequest) (*task.TaskSet, error) {
	if req == nil {
		req = &task.QueryTaskRequest{PageSize: 20, PageNumber: 1}
	}
	pageSize := utils.NormalizePageSize(int64(req.PageSize))
	pageNumber := utils.NormalizePageNumber(int64(req.PageNumber))

	var total int64
	if err := s.queryTasks(ctx, req).Count(&total).Error; err != nil {
		return nil, exception.NewInternalServerError("count task error, %s", err)
	}

	var records []TaskModel
	err := s.queryTasks(ctx, req).
		Order("start_at DESC, id DESC").
		Offset(int(utils.PageOffset(pageNumber, pageSize))).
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
