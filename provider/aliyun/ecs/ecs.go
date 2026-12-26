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
	h.Base.Vendor = resource.Vendor_ALIYUN
	h.Base.Region = ins.RegionId
	h.Base.Zone = ins.ZoneId

	h.Base.CreateAt = o.parseTime(ins.CreationTime)
	h.Base.InstanceId = ins.InstanceId

	h.Information.ExpireAt = o.parseTime(ins.ExpiredTime)
	h.Information.Type = ins.InstanceType
	h.Information.Name = ins.InstanceName
	h.Information.Description = ins.Description
	h.Information.Status = ins.Status
	h.Information.Tags = o.transferTags(ins.Tags.Tag)
	h.Information.PublicIp = ins.PublicIpAddress.IpAddress
	h.Information.PrivateIp = ins.InnerIpAddress.IpAddress
	h.Information.PayType = ins.InstanceChargeType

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
