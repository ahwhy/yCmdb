package impl

import (
	"strconv"

	"github.com/ahwhy/yCmdb/apps/eip"
	"github.com/ahwhy/yCmdb/apps/resource"

	"google.golang.org/protobuf/proto"
)

// EIPDescribe 对应 resource_eip 表
type EIPDescribe struct {
	ResourceId     string `gorm:"column:resource_id;primaryKey"`
	Isp            string `gorm:"column:isp"`
	BandWidth      string `gorm:"column:band_width"`
	InstanceId     string `gorm:"column:instance_id"`
	InstanceType   string `gorm:"column:instance_type"`
	InstanceRegion string `gorm:"column:instance_region"`
	Mode           string `gorm:"column:mode"`
}

func (EIPDescribe) TableName() string { return "resource_eip" }

func eipToDescribeRecord(id string, d *eip.Describe) *EIPDescribe {
	if d == nil {
		d = &eip.Describe{}
	}
	return &EIPDescribe{
		ResourceId:     id,
		Isp:            d.Isp,
		BandWidth:      d.BandWidth,
		InstanceId:     d.InstanceId,
		InstanceType:   d.InstanceType,
		InstanceRegion: d.InstanceRegion,
		Mode:           d.Mode,
	}
}

func describeRecordToEIPDescribe(rec *EIPDescribe) *eip.Describe {
	if rec == nil {
		return &eip.Describe{}
	}
	return &eip.Describe{
		Isp:            rec.Isp,
		BandWidth:      rec.BandWidth,
		InstanceId:     rec.InstanceId,
		InstanceType:   rec.InstanceType,
		InstanceRegion: rec.InstanceRegion,
		Mode:           rec.Mode,
	}
}

// eipToResource 把 EIP 领域对象转换为统一 Resource 模型并写入存储
func eipToResource(e *eip.EIP) *resource.Resource {
	if e == nil {
		e = eip.NewDefaultEIP()
	}
	if e.Resource == nil {
		e.Resource = resource.NewDefaultResource(resource.TYPE_EIP)
	}
	res := proto.Clone(e.Resource).(*resource.Resource)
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
	res.Spec.ResourceType = resource.TYPE_EIP
	if e.Describe != nil && e.Describe.BandWidth != "" {
		if bw, err := strconv.Atoi(e.Describe.BandWidth); err == nil && bw > 0 {
			res.Spec.BandWidth = int32(bw)
		}
	}
	return res
}

// resourceToEIP 把统一 Resource 模型与 resource_eip 记录组装为 EIP 领域对象
func resourceToEIP(res *resource.Resource, rec *EIPDescribe) *eip.EIP {
	out := &eip.EIP{
		Resource: res,
		Describe: describeRecordToEIPDescribe(rec),
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_EIP)
	}
	if rec == nil && out.Resource.Spec != nil && out.Resource.Spec.BandWidth > 0 {
		out.Describe.BandWidth = strconv.Itoa(int(out.Resource.Spec.BandWidth))
	}
	return out
}
