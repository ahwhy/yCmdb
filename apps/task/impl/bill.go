package impl

import (
	"context"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"

	bssOp "github.com/ahwhy/yCmdb/provider/aliyun/bss"
	aliConn "github.com/ahwhy/yCmdb/provider/aliyun/connectivity"
	hwBssOp "github.com/ahwhy/yCmdb/provider/huawei/bss"
	hwConn "github.com/ahwhy/yCmdb/provider/huawei/connectivity"
	billOp "github.com/ahwhy/yCmdb/provider/txyun/billing"
	txConn "github.com/ahwhy/yCmdb/provider/txyun/connectivity"
)

func (s *service) syncBill(ctx context.Context, secret *secret.Secret, t *task.Task, cb SyncTaskCallback) {
	var (
		pager bill.Pager
	)

	// 处理任务状态
	t.Run()
	defer func() {
		t.Completed()
		cb(t)
	}()

	switch secret.Vendor {
	case resource.VENDOR_ALIYUN:
		s.log.Debugf("sync aliyun bill ...")
		client := aliConn.NewAliCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		bc, err := client.BssClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}

		operater := bssOp.NewBssOperater(bc)
		req := bssOp.NewPageQueryRequest()
		req.Rate = int(secret.RequestRate)
		pager = operater.PageQuery(req)
	case resource.VENDOR_TENCENT:
		s.log.Debugf("sync txyun bill ...")
		client := txConn.NewTencentCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		billingClient, err := client.BillingClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := billOp.NewBillingOperater(billingClient)
		req := billOp.NewPageQueryRequest()
		req.Rate = int(secret.RequestRate)
		pager = operater.PageQuery(req)
	case resource.VENDOR_HUAWEI:
		s.log.Debugf("sync hwyun bill ...")
		client := hwConn.NewHuaweiCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		bc, err := client.BssClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := hwBssOp.NewBssOperater(bc)
		req := hwBssOp.NewPageQueryRequest()
		req.Rate = int(secret.RequestRate)
		pager = operater.PageQuery(req)
	default:
		t.Failed(fmt.Sprintf("unsuport bill syncing vendor %s", secret.Vendor))
		return
	}

	// 分页查询数据
	if pager != nil {
		hasNext := true
		for hasNext {
			// 上下文取消(超时/服务退出)时尽快结束同步
			if err := ctx.Err(); err != nil {
				t.Failed(fmt.Sprintf("sync canceled: %s", err))
				return
			}

			p := pager.Next()
			hasNext = p.HasNext

			if p.Err != nil {
				t.Failed(fmt.Sprintf("sync error, %s", p.Err))
				return
			}

			// 调用bill服务保存数据
			for i := range p.Data.Items {
				target := p.Data.Items[i]
				b, err := s.bill.SyncBill(ctx, target)
				var detail *task.Record
				if err != nil {
					s.log.Warnf("save bill error, %s", err)
					detail = task.NewSyncFailedRecord(t.Id, target.InstanceId, target.InstanceName, err.Error())
				} else {
					if b != nil {
						s.log.Debugf("save bill %s to db", b.ShortDesc())
					}
					detail = task.NewSyncSucceedRecord(t.Id, target.InstanceId, target.InstanceName)
				}
				t.AddDetail(detail)
				if err := s.insertTaskDetail(ctx, detail); err != nil {
					s.log.Errorf("update detail error, %s", err)
				}
			}
		}
	}
}
