package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestDomainResourceRoundTrip(t *testing.T) {
	d := domain.NewDefaultDomain()
	res := d.Resource
	res.Meta.Id = "dm-123"
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Name = "example.com"

	d.Describe.Grade = "normal"
	d.Describe.Id = "domain-1"
	d.Describe.Name = "example.com"
	d.Describe.Owner = "owner@example.com"
	d.Describe.Punycode = "example.com"
	d.Describe.MinTtl = 60
	d.Describe.Ttl = 600
	d.Records = &domain.RecordSet{
		Total: 2,
		Items: []*domain.Record{
			{Id: "r-1", Name: "www", Type: "A", Value: "1.2.3.4", Ttl: 600, Enabled: true},
			{Id: "r-2", Name: "mx", Type: "MX", Value: "mail.example.com", Mx: 10, Enabled: true},
		},
	}

	out := domainToResource(d)
	if out.Meta.Id != "dm-123" || out.Spec.ResourceType != resource.TYPE_DOMAIN {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}

	rec := domainToDescribeRecord(out.Meta.Id, d.Describe, d.Records)
	if rec.ResourceId != "dm-123" || rec.DomainId != "domain-1" || rec.Records == "" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToDomain(out, rec)
	if got.Describe.Name != "example.com" || got.Describe.Ttl != 600 || got.Describe.MinTtl != 60 {
		t.Fatalf("describe not restored: %+v", got.Describe)
	}
	if got.Records == nil || got.Records.Total != 2 || len(got.Records.Items) != 2 || got.Records.Items[1].Mx != 10 {
		t.Fatalf("records not restored: %+v", got.Records)
	}
}
