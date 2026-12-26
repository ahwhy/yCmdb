package impl

import (
	"strings"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
)

// HostDescribe 对应 resource_host 表的描述信息
type HostDescribe struct {
	ResourceId              string `gorm:"column:resource_id;primaryKey"`
	Cpu                     int64  `gorm:"column:cpu"`
	Memory                  int64  `gorm:"column:memory"`
	GpuAmount               int32  `gorm:"column:gpu_amount"`
	GpuSpec                 string `gorm:"column:gpu_spec"`
	OsType                  string `gorm:"column:os_type"`
	OsName                  string `gorm:"column:os_name"`
	SerialNumber            string `gorm:"column:serial_number"`
	ImageId                 string `gorm:"column:image_id"`
	InternetMaxBandwidthOut int64  `gorm:"column:internet_max_bandwidth_out"`
	InternetMaxBandwidthIn  int64  `gorm:"column:internet_max_bandwidth_in"`
	KeyPairName             string `gorm:"column:key_pair_name"`
	SecurityGroups          string `gorm:"column:security_groups"`
}

func (HostDescribe) TableName() string { return "resource_host" }

func hostToDescribeRecord(id string, d *host.Describe) *HostDescribe {
	if d == nil {
		d = &host.Describe{}
	}
	return &HostDescribe{
		ResourceId:              id,
		Cpu:                     d.Cpu,
		Memory:                  d.Memory,
		GpuAmount:               d.GpuAmount,
		GpuSpec:                 d.GpuSpec,
		OsType:                  d.OsType,
		OsName:                  d.OsName,
		SerialNumber:            d.SerialNumber,
		ImageId:                 d.ImageId,
		InternetMaxBandwidthOut: d.InternetMaxBandwidthOut,
		InternetMaxBandwidthIn:  d.InternetMaxBandwidthIn,
		KeyPairName:             d.KeyPairNameToString(),
		SecurityGroups:          d.SecurityGroupsToString(),
	}
}

func describeRecordToHostDescribe(rec *HostDescribe) *host.Describe {
	if rec == nil {
		return &host.Describe{}
	}
	d := &host.Describe{
		Cpu:                     rec.Cpu,
		Memory:                  rec.Memory,
		GpuSpec:                 rec.GpuSpec,
		OsType:                  rec.OsType,
		OsName:                  rec.OsName,
		SerialNumber:            rec.SerialNumber,
		ImageId:                 rec.ImageId,
		InternetMaxBandwidthOut: rec.InternetMaxBandwidthOut,
		InternetMaxBandwidthIn:  rec.InternetMaxBandwidthIn,
	}
	if rec.KeyPairName != "" {
		d.KeyPairName = strings.Split(rec.KeyPairName, ",")
	}
	if rec.SecurityGroups != "" {
		d.SecurityGroups = strings.Split(rec.SecurityGroups, ",")
	}
	return d
}

// hostToResource 旧版 Host 模型转换为新版 Resource 模型
func hostToResource(h *host.Host) *resource.Resource {
	if h.Base == nil {
		h.Base = &resource.Base{}
	}
	if h.Information == nil {
		h.Information = &resource.Information{}
	}
	if h.Describe == nil {
		h.Describe = &host.Describe{}
	}

	res := resource.LegacyToResource(h.Base, h.Information)
	res.Spec.ResourceType = resource.TYPE_HOST
	res.Meta.SerialNumber = h.Describe.SerialNumber

	d := h.Describe
	res.Spec.Cpu = int32(d.Cpu)
	res.Spec.Memory = int32(d.Memory)
	res.Spec.Gpu = d.GpuAmount
	res.Spec.BandWidth = int32(d.InternetMaxBandwidthOut)

	res.Spec.Tags = resourceTags(h.Information, res.Spec.Tags)
	return res
}

// resourceTags 把旧版 tags map 转换为新版标签(保持传入标签及补充)
func resourceTags(info *resource.Information, exists []*resource.Tag) []*resource.Tag {
	if len(info.Tags) == 0 {
		return exists
	}
	seen := map[string]bool{}
	for i := range exists {
		if exists[i] != nil {
			seen[exists[i].Key+"\x00"+exists[i].Value] = true
		}
	}
	for k, v := range info.Tags {
		if k == "" || seen[k+"\x00"+v] {
			continue
		}
		exists = append(exists, &resource.Tag{
			Purpose: resource.TAG_PURPOSE_THIRDPARTY,
			Key:     k,
			Value:   v,
			Weight:  1,
		})
	}
	return exists
}

// resourceToHost 新版 Resource + resource_host 记录 转换为旧版 Host 模型
func resourceToHost(res *resource.Resource, rec *HostDescribe) *host.Host {
	base, info := resource.ResourceToLegacy(res)
	base.ResourceType = resource.Type_HOST

	h := &host.Host{
		Base:        base,
		Information: info,
		Describe:    describeRecordToHostDescribe(rec),
	}

	// 描述信息在 resource_host 中缺失时，用 resource_spec 的通用字段兜底
	if rec == nil && res != nil && res.Spec != nil {
		h.Describe.Cpu = int64(res.Spec.Cpu)
		h.Describe.Memory = int64(res.Spec.Memory)
		h.Describe.GpuAmount = res.Spec.Gpu
	}
	return h
}
