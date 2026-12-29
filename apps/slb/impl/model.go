package impl

import (
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/slb"

	"google.golang.org/protobuf/proto"
)

// SLBDescribe 对应 resource_slb 表
type SLBDescribe struct {
	ResourceId  string `gorm:"column:resource_id;primaryKey"`
	Domain      string `gorm:"column:domain"`
	StatusAt    int64  `gorm:"column:status_at"`
	IpVersion   string `gorm:"column:ip_version"`
	NetworkType string `gorm:"column:network_type"`
}

func (SLBDescribe) TableName() string { return "resource_slb" }

func slbToDescribeRecord(id string, d *slb.Describe) *SLBDescribe {
	if d == nil {
		d = &slb.Describe{}
	}
	return &SLBDescribe{
		ResourceId:  id,
		Domain:      d.Domain,
		StatusAt:    d.StatusAt,
		IpVersion:   d.IpVersion,
		NetworkType: d.NetworkType,
	}
}

func describeRecordToSLBDescribe(rec *SLBDescribe) *slb.Describe {
	if rec == nil {
		return &slb.Describe{}
	}
	return &slb.Describe{
		Domain:      rec.Domain,
		StatusAt:    rec.StatusAt,
		IpVersion:   rec.IpVersion,
		NetworkType: rec.NetworkType,
	}
}

// slbToResource 把 SLB 领域对象转换为统一 Resource 模型并写入存储
func slbToResource(s *slb.SLB) *resource.Resource {
	if s == nil {
		s = slb.NewDefaultSLB()
	}
	if s.Resource == nil {
		s.Resource = resource.NewDefaultResource(resource.TYPE_LB)
	}
	res := proto.Clone(s.Resource).(*resource.Resource)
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
	res.Spec.ResourceType = resource.TYPE_LB
	return res
}

// resourceToSLB 把统一 Resource 模型与 resource_slb 记录组装为 SLB 领域对象
func resourceToSLB(res *resource.Resource, rec *SLBDescribe) *slb.SLB {
	out := &slb.SLB{
		Resource: res,
		Describe: describeRecordToSLBDescribe(rec),
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_LB)
	}
	return out
}
