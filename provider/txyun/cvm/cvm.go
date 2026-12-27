package cvm

import (
	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
	cvm "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cvm/v20170312"
)

func NewCVMOperater(client *cvm.Client) *CVMOperater {
	return &CVMOperater{
		client: client,
		log:    zap.L().Named("Tx CVM"),
	}
}

type CVMOperater struct {
	client *cvm.Client
	log    logger.Logger
}

func (o *CVMOperater) transferSet(items []*cvm.Instance) *host.HostSet {
	set := host.NewHostSet()
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

func (o *CVMOperater) transferOne(ins *cvm.Instance) *host.Host {
	h := host.NewDefaultHost()
	res := h.Resource
	res.Meta.Id = utils.PtrStrV(ins.InstanceId)
	res.Meta.CreateAt = o.parseTime(utils.PtrStrV(ins.CreatedTime))

	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = o.client.GetRegion()
	res.Spec.Zone = utils.PtrStrV(ins.Placement.Zone)
	res.Spec.Name = utils.PtrStrV(ins.InstanceName)
	res.Spec.Type = utils.PtrStrV(ins.InstanceType)
	res.Spec.ExpireAt = o.parseTime(utils.PtrStrV(ins.ExpiredTime))
	res.Spec.Tags = resource.TagsFromMap(transferTags(ins.Tags))

	chargeType := utils.PtrStrV(ins.InstanceChargeType)
	res.Cost.PayMode = resource.PayModeFromString(chargeType)
	res.Cost.PayModeDetail = chargeType

	res.Status.Phase = utils.PtrStrV(ins.InstanceState)
	res.Status.PublicAddress = utils.SlicePtrStrv(ins.PublicIpAddresses)
	res.Status.PrivateAddress = utils.SlicePtrStrv(ins.PrivateIpAddresses)

	h.Describe.Cpu = utils.PtrInt64(ins.CPU)
	h.Describe.Memory = utils.PtrInt64(ins.Memory)
	h.Describe.OsName = utils.PtrStrV(ins.OsName)
	h.Describe.SerialNumber = utils.PtrStrV(ins.Uuid)
	h.Describe.ImageId = utils.PtrStrV(ins.ImageId)
	if ins.InternetAccessible != nil {
		h.Describe.InternetMaxBandwidthOut = utils.PtrInt64(ins.InternetAccessible.InternetMaxBandwidthOut)
	}
	h.Describe.KeyPairName = utils.SlicePtrStrv(ins.LoginSettings.KeyIds)
	h.Describe.SecurityGroups = utils.SlicePtrStrv(ins.SecurityGroupIds)

	return h
}

func transferTags(tags []*cvm.Tag) map[string]string {
	out := make(map[string]string, len(tags))
	for i := range tags {
		if tags[i] == nil || utils.PtrStrV(tags[i].Key) == "" {
			continue
		}
		out[utils.PtrStrV(tags[i].Key)] = utils.PtrStrV(tags[i].Value)
	}
	return out
}

func (o *CVMOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}
