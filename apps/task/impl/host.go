package impl

import (
	"context"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"
	aliConn "github.com/ahwhy/yCmdb/provider/aliyun/connectivity"
	ecsOp "github.com/ahwhy/yCmdb/provider/aliyun/ecs"
	hwConn "github.com/ahwhy/yCmdb/provider/huawei/connectivity"
	hwEcsOp "github.com/ahwhy/yCmdb/provider/huawei/ecs"
	txConn "github.com/ahwhy/yCmdb/provider/txyun/connectivity"
	cvmOp "github.com/ahwhy/yCmdb/provider/txyun/cvm"
	vsConn "github.com/ahwhy/yCmdb/provider/vsphere/connectivity"
	vmOp "github.com/ahwhy/yCmdb/provider/vsphere/vm"
)

func (s *service) syncHost(ctx context.Context, secret *secret.Secret, t *task.Task, cb SyncTaskCallback) {
	var (
		pager host.Pager
	)

	// 处理任务状态
	t.Run()
	defer func() {
		t.Completed()
		cb(t)
	}()

	switch secret.Vendor {
	case resource.VENDOR_ALIYUN:
		s.log.Debugf("sync aliyun ecs ...")
		client := aliConn.NewAliCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		ec, err := client.EcsClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := ecsOp.NewEcsOperater(ec)
		req := ecsOp.NewPageQueryRequest()
		req.Rate = int(secret.RequestRate)
		pager = operater.PageQuery(req)
	case resource.VENDOR_TENCENT:
		s.log.Debugf("sync txyun cvm ...")
		client := txConn.NewTencentCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		cvmClient, err := client.CvmClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := cvmOp.NewCVMOperater(cvmClient)
		pager = operater.PageQuery()
	case resource.VENDOR_HUAWEI:
		s.log.Debugf("sync hwyun ecs ...")
		client := hwConn.NewHuaweiCloudClient(secret.ApiKey, secret.ApiSecret, t.Region)
		ec, err := client.EcsClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := hwEcsOp.NewEcsOperater(ec)
		pager = operater.PageQuery()
	case resource.VENDOR_VSPHERE:
		s.log.Debugf("sync vshpere vm ...")
		client := vsConn.NewVsphereClient(secret.Address, secret.ApiKey, secret.ApiSecret)
		ec, err := client.VimClient()
		if err != nil {
			t.Failed(err.Error())
			return
		}
		operater := vmOp.NewVmOperater(ec)
		// 通过回调直接保存
		err = operater.Query(func(h *host.Host) {
			// 补充管理信息
			setHostCredentialId(h, secret.Id)
			s.SaveOrUpdateHost(ctx, h, t)
		})
		if err != nil {
			t.Failed(err.Error())
			return
		}
	default:
		t.Failed(fmt.Sprintf("unsuport vendor %s", secret.Vendor))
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

			// 调用host服务保持数据
			for i := range p.Data.Items {
				target := p.Data.Items[i]
				// 补充管理信息
				setHostCredentialId(target, secret.Id)
				s.SaveOrUpdateHost(ctx, target, t)
			}
		}
	}
}

// Host主机数据入库
func (s *service) SaveOrUpdateHost(ctx context.Context, ins *host.Host, t *task.Task) {
	h, err := s.host.SaveOrUpdateHost(ctx, ins)

	var detail *task.Record
	if err != nil {
		s.log.Warnf("save host error, %s", err)
		detail = task.NewSyncFailedRecord(t.Id, hostId(ins), hostName(ins), err.Error())
	} else {
		s.log.Debugf("save host %s to db", h.ShortDesc())
		detail = task.NewSyncSucceedRecord(t.Id, hostId(ins), hostName(ins))
	}

	t.AddDetail(detail)
	if err := s.insertTaskDetail(ctx, detail); err != nil {
		s.log.Errorf("update detail error, %s", err)
	}
}

// setHostCredentialId 写入同步凭证 ID
func setHostCredentialId(h *host.Host, secretId string) {
	if h == nil {
		return
	}
	if h.Resource == nil {
		h.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	if h.Resource.Meta == nil {
		h.Resource.Meta = &resource.Meta{}
	}
	h.Resource.Meta.CredentialId = secretId
}

func hostId(h *host.Host) string {
	if h == nil || h.Resource == nil || h.Resource.Meta == nil {
		return ""
	}
	return h.Resource.Meta.Id
}

func hostName(h *host.Host) string {
	if h == nil || h.Resource == nil || h.Resource.Spec == nil {
		return ""
	}
	return h.Resource.Spec.Name
}
