package ecs

import (
	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

func NewEcsOperater(client *ecs.Client) *EcsOperater {
	return &EcsOperater{
		client: client,
		log:    zap.L().Named("ALI ECS"),
	}
}

type EcsOperater struct {
	client *ecs.Client
	log    logger.Logger
}

// transferSet 转换配置
func (o *EcsOperater) transferSet(items []ecs.Instance) *host.HostSet {
	set := host.NewHostSet()
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

// transferOne 转换单个实例配置
func (o *EcsOperater) transferOne(ins ecs.Instance) *host.Host {
	h := host.NewDefaultHost()
	res := h.Resource
	res.Meta.Id = ins.InstanceId
	res.Meta.CreateAt = o.parseTime(ins.CreationTime)

	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = ins.RegionId
	res.Spec.Zone = ins.ZoneId
	res.Spec.Name = ins.InstanceName
	res.Spec.Description = ins.Description
	res.Spec.Type = ins.InstanceType
	res.Spec.ExpireAt = o.parseTime(ins.ExpiredTime)
	res.Spec.Tags = resource.TagsFromMap(o.transferTags(ins.Tags.Tag))

	res.Cost.PayMode = resource.PayModeFromString(ins.InstanceChargeType)
	res.Cost.PayModeDetail = ins.InstanceChargeType

	res.Status.Phase = ins.Status
	res.Status.PublicAddress = ins.PublicIpAddress.IpAddress
	res.Status.PrivateAddress = ins.InnerIpAddress.IpAddress

	h.Describe.Cpu = int64(ins.CPU)
	h.Describe.Memory = int64(ins.Memory)
	h.Describe.GpuAmount = int32(ins.GPUAmount)
	h.Describe.GpuSpec = ins.GPUSpec
	h.Describe.OsType = ins.OsType
	h.Describe.OsName = ins.OSName
	h.Describe.SerialNumber = ins.SerialNumber
	h.Describe.ImageId = ins.ImageId
	h.Describe.InternetMaxBandwidthOut = int64(ins.InternetMaxBandwidthOut)
	h.Describe.InternetMaxBandwidthIn = int64(ins.InternetMaxBandwidthIn)
	h.Describe.KeyPairName = []string{ins.KeyPairName}
	h.Describe.SecurityGroups = ins.SecurityGroupIds.SecurityGroupId

	return h
}

func (o *EcsOperater) transferTags(tags []ecs.Tag) map[string]string {
	out := make(map[string]string, len(tags))
	for i := range tags {
		if tags[i].TagKey == "" {
			continue
		}
		out[tags[i].TagKey] = tags[i].TagValue
	}
	return out
}

func (o *EcsOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}
