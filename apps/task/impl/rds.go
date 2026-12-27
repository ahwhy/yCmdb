package impl

import (
	"context"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"
	aliConn "github.com/ahwhy/yCmdb/provider/aliyun/connectivity"
	rdsOp "github.com/ahwhy/yCmdb/provider/aliyun/rds"
	hwConn "github.com/ahwhy/yCmdb/provider/huawei/connectivity"
	hwRdsOp "github.com/ahwhy/yCmdb/provider/huawei/rds"
	cdbOp "github.com/ahwhy/yCmdb/provider/txyun/cdb"
	txConn "github.com/ahwhy/yCmdb/provider/txyun/connectivity"
)

func (s *service) syncRds(ctx context.Context, secret *secret.Secret, t *task.Task, cb SyncTaskCallback) {
	var (
		pager rds.Pager
	)

	// 处理任务状态
	t.Run()
	defer func() {
		t.Completed()
		cb(t)
	}()

	switch secret.Vendor {
	case resource.VENDOR_ALIYUN:
		s.log.Debugf("sync aliyun rds ...")
		client := aliConn.NewAliCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		bc, err := client.RdsClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}

		operater := rdsOp.NewRdsOperater(bc)
		req := rdsOp.NewPageQueryRequest()
		req.Rate = int(secret.RequestRate)
		pager = operater.PageQuery(req)
	case resource.VENDOR_TENCENT:
		s.log.Debugf("sync txyun rds ...")
		client := txConn.NewTencentCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		cdbClient, err := client.CDBClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := cdbOp.NewCDBOperater(cdbClient)
		pager = operater.PageQuery()
	case resource.VENDOR_HUAWEI:
		s.log.Debugf("sync hwyun rds ...")
		client := hwConn.NewHuaweiCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		ec, err := client.RdsClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := hwRdsOp.NewEcsOperater(ec)
		pager = operater.PageQuery()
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

			// 调用rds服务保持数据
			for i := range p.Data.Items {
				target := p.Data.Items[i]
				setRdsCredentialId(target, secret.Id)
				s.SaveOrUpdateRds(ctx, target, t)
			}
		}
	}
}

// Rds数据入库
func (s *service) SaveOrUpdateRds(ctx context.Context, ins *rds.RDS, t *task.Task) {
	b, err := s.rds.SaveRDS(ctx, ins)

	var detail *task.Record
	if err != nil {
		s.log.Warnf("save rds error, %s", err)
		detail = task.NewSyncFailedRecord(t.Id, rdsId(ins), rdsName(ins), err.Error())
	} else {
		s.log.Debugf("save rds %s to db", b.ShortDesc())
		detail = task.NewSyncSucceedRecord(t.Id, rdsId(ins), rdsName(ins))
	}

	t.AddDetail(detail)
	if err := s.insertTaskDetail(ctx, detail); err != nil {
		s.log.Errorf("update detail error, %s", err)
	}
}

// setRdsCredentialId 写入同步凭证 ID
func setRdsCredentialId(r *rds.RDS, secretId string) {
	if r == nil {
		return
	}
	if r.Resource == nil {
		r.Resource = resource.NewDefaultResource(resource.TYPE_RDS)
	}
	if r.Resource.Meta == nil {
		r.Resource.Meta = &resource.Meta{}
	}
	r.Resource.Meta.CredentialId = secretId
}

func rdsId(r *rds.RDS) string {
	if r == nil || r.Resource == nil || r.Resource.Meta == nil {
		return ""
	}
	return r.Resource.Meta.Id
}

func rdsName(r *rds.RDS) string {
	if r == nil || r.Resource == nil || r.Resource.Spec == nil {
		return ""
	}
	return r.Resource.Spec.Name
}
