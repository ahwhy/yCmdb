package impl

import (
	"encoding/json"

	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/apps/resource"

	"google.golang.org/protobuf/proto"
)

// DomainDescribe 对应 resource_domain 表, 解析记录以 JSON 形式存放在 records 列
type DomainDescribe struct {
	ResourceId string `gorm:"column:resource_id;primaryKey"`
	DomainId   string `gorm:"column:domain_id"`
	Grade      string `gorm:"column:grade"`
	MinTtl     int64  `gorm:"column:min_ttl"`
	Name       string `gorm:"column:name"`
	Owner      string `gorm:"column:owner"`
	Punycode   string `gorm:"column:punycode"`
	Ttl        int64  `gorm:"column:ttl"`
	Records    string `gorm:"column:records"`
}

func (DomainDescribe) TableName() string { return "resource_domain" }

// domainRecordsJSON 是 records 列中保存的 JSON 结构
type domainRecordsJSON struct {
	Total int64            `json:"total"`
	Items []*domain.Record `json:"items"`
}

func domainToDescribeRecord(id string, d *domain.Describe, records *domain.RecordSet) *DomainDescribe {
	if d == nil {
		d = &domain.Describe{}
	}
	rec := &DomainDescribe{
		ResourceId: id,
		DomainId:   d.Id,
		Grade:      d.Grade,
		MinTtl:     d.MinTtl,
		Name:       d.Name,
		Owner:      d.Owner,
		Punycode:   d.Punycode,
		Ttl:        d.Ttl,
	}
	if records != nil && len(records.Items) > 0 {
		total := records.Total
		if total == 0 {
			total = int64(len(records.Items))
		}
		if b, err := json.Marshal(domainRecordsJSON{Total: total, Items: records.Items}); err == nil {
			rec.Records = string(b)
		}
	}
	return rec
}

func describeRecordToDomainDescribe(rec *DomainDescribe) (*domain.Describe, *domain.RecordSet) {
	if rec == nil {
		return &domain.Describe{}, &domain.RecordSet{Items: []*domain.Record{}}
	}
	d := &domain.Describe{
		Id:       rec.DomainId,
		Grade:    rec.Grade,
		MinTtl:   rec.MinTtl,
		Name:     rec.Name,
		Owner:    rec.Owner,
		Punycode: rec.Punycode,
		Ttl:      rec.Ttl,
	}
	records := &domain.RecordSet{Items: []*domain.Record{}}
	if rec.Records != "" {
		var stored domainRecordsJSON
		if err := json.Unmarshal([]byte(rec.Records), &stored); err == nil {
			records.Items = stored.Items
			records.Total = stored.Total
		}
	}
	if records.Total == 0 {
		records.Total = int64(len(records.Items))
	}
	return d, records
}

// domainToResource 把 Domain 领域对象转换为统一 Resource 模型并写入存储
func domainToResource(d *domain.Domain) *resource.Resource {
	if d == nil {
		d = domain.NewDefaultDomain()
	}
	if d.Resource == nil {
		d.Resource = resource.NewDefaultResource(resource.TYPE_DOMAIN)
	}
	res := proto.Clone(d.Resource).(*resource.Resource)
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
	res.Spec.ResourceType = resource.TYPE_DOMAIN
	return res
}

// resourceToDomain 把统一 Resource 模型与 resource_domain 记录组装为 Domain 领域对象
func resourceToDomain(res *resource.Resource, rec *DomainDescribe) *domain.Domain {
	desc, records := describeRecordToDomainDescribe(rec)
	out := &domain.Domain{
		Resource: res,
		Describe: desc,
		Records:  records,
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_DOMAIN)
	}
	return out
}
