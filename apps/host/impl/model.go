package impl

import (
	"strings"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"

	"google.golang.org/protobuf/proto"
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
		GpuAmount:               rec.GpuAmount,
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

// hostToResource 把 Host 领域对象转换为统一 Resource 模型并写入存储。
// 主机描述表中的规格信息(CPU/内存/GPU/带宽/序列号)会同步到 resource_spec/resource_meta。
func hostToResource(h *host.Host) *resource.Resource {
	if h == nil {
		h = host.NewDefaultHost()
	}
	if h.Resource == nil {
		h.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	res := proto.Clone(h.Resource).(*resource.Resource)
	if res.Meta == nil {
		res.Meta = &resource.Meta{}
	}
	if res.Spec == nil {
		res.Spec = &resource.Spec{}
	}
	if res.Cost == nil {
		res.Cost = &resource.Cost{}
	}
	if res.Status == nil {
		res.Status = &resource.Status{}
	}
	res.Spec.ResourceType = resource.TYPE_HOST

	d := h.Describe
	if d == nil {
		d = &host.Describe{}
	}
	if d.SerialNumber != "" {
		res.Meta.SerialNumber = d.SerialNumber
	}
	if d.Cpu != 0 {
		res.Spec.Cpu = int32(d.Cpu)
	}
	if d.Memory != 0 {
		res.Spec.Memory = int32(d.Memory)
	}
	if d.GpuAmount != 0 {
		res.Spec.Gpu = d.GpuAmount
	}
	if d.InternetMaxBandwidthOut != 0 {
		res.Spec.BandWidth = int32(d.InternetMaxBandwidthOut)
	}
	return res
}

// resourceToHost 把统一 Resource 模型与 resource_host 记录组装为 Host 领域对象
func resourceToHost(res *resource.Resource, rec *HostDescribe) *host.Host {
	out := &host.Host{
		Resource: res,
		Describe: describeRecordToHostDescribe(rec),
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	// 描述信息在 resource_host 中缺失时，用 resource_spec 的通用字段兜底
	if rec == nil && out.Resource.Spec != nil {
		out.Describe.Cpu = int64(out.Resource.Spec.Cpu)
		out.Describe.Memory = int64(out.Resource.Spec.Memory)
		out.Describe.GpuAmount = out.Resource.Spec.Gpu
	}
	return out
}
