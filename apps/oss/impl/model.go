package impl

import (
	"encoding/json"

	"github.com/ahwhy/yCmdb/apps/oss"
	"github.com/ahwhy/yCmdb/apps/resource"

	"google.golang.org/protobuf/proto"
)

// OSSDescribe 对应 resource_oss 表
type OSSDescribe struct {
	ResourceId        string `gorm:"column:resource_id;primaryKey"`
	Acl               string `gorm:"column:acl"`
	StorageClass      string `gorm:"column:storage_class"`
	Endpoint          string `gorm:"column:endpoint"`
	VersioningEnabled bool   `gorm:"column:versioning_enabled"`
	Extra             string `gorm:"column:extra"`
}

func (OSSDescribe) TableName() string { return "resource_oss" }

func ossToDescribeRecord(id string, d *oss.Describe) *OSSDescribe {
	if d == nil {
		d = &oss.Describe{}
	}
	extra := ""
	if len(d.Extra) > 0 {
		if b, err := json.Marshal(d.Extra); err == nil {
			extra = string(b)
		}
	}
	return &OSSDescribe{
		ResourceId:        id,
		Acl:               d.Acl,
		StorageClass:      d.StorageClass,
		Endpoint:          d.Endpoint,
		VersioningEnabled: d.VersioningEnabled,
		Extra:             extra,
	}
}

func describeRecordToOSSDescribe(rec *OSSDescribe) *oss.Describe {
	if rec == nil {
		return &oss.Describe{}
	}
	d := &oss.Describe{
		Acl:               rec.Acl,
		StorageClass:      rec.StorageClass,
		Endpoint:          rec.Endpoint,
		VersioningEnabled: rec.VersioningEnabled,
	}
	if rec.Extra != "" {
		_ = json.Unmarshal([]byte(rec.Extra), &d.Extra)
	}
	return d
}

// ossToResource 把 OSS 领域对象转换为统一 Resource 模型并写入存储
func ossToResource(o *oss.OSS) *resource.Resource {
	if o == nil {
		o = oss.NewDefaultOSS()
	}
	if o.Resource == nil {
		o.Resource = resource.NewDefaultResource(resource.TYPE_BUCKET)
	}
	res := proto.Clone(o.Resource).(*resource.Resource)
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
	res.Spec.ResourceType = resource.TYPE_BUCKET
	return res
}

// resourceToOSS 把统一 Resource 模型与 resource_oss 记录组装为 OSS 领域对象
func resourceToOSS(res *resource.Resource, rec *OSSDescribe) *oss.OSS {
	out := &oss.OSS{
		Resource: res,
		Describe: describeRecordToOSSDescribe(rec),
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_BUCKET)
	}
	return out
}
