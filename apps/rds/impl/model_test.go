package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestRDSResourceRoundTrip(t *testing.T) {
	r := rds.NewDefaultRDS()
	res := r.Resource
	res.Meta.Id = "rm-123"
	res.Meta.CredentialId = "sec-1"
	res.Meta.SyncAt = 200

	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = "ap-beijing"
	res.Spec.Zone = "ap-beijing-1"
	res.Spec.Name = "mysql-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "data"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Cost.PayModeDetail = "PostPaid"
	res.Status.Phase = "online"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	res.Status.PrivateAddress = []string{"10.0.0.1"}

	r.Describe.EngineType = "MYSQL"
	r.Describe.EngineVersion = "8.0"
	r.Describe.Cpu = 2
	r.Describe.Memory = 4096
	r.Describe.StorageCapacity = 100
	r.Describe.Port = 3306
	r.Describe.SecurityIpList = []string{"1.1.1.1", "2.2.2.2"}
	r.Describe.Extra = map[string]string{"deploy_mode": "HA"}

	out := rdsToResource(r)
	if out.Meta.Id != "rm-123" || out.Spec.ResourceType != resource.TYPE_RDS {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}
	if out.Spec.Vendor != resource.VENDOR_TENCENT || out.Spec.Name != "mysql-1" {
		t.Fatalf("spec fields not mapped: %+v", out.Spec)
	}
	if out.Spec.Cpu != 2 || out.Spec.Memory != 4096 || out.Spec.Storage != 100 {
		t.Fatalf("spec capacity not mapped: %+v", out.Spec)
	}
	if out.Cost.PayMode != resource.PAY_MODE_POST_PAY {
		t.Fatalf("pay mode not mapped: %+v", out.Cost)
	}
	if len(out.Spec.Tags) != 1 || out.Spec.Tags[0].Value != "data" {
		t.Fatalf("tags not mapped: %+v", out.Spec.Tags)
	}

	rec := rdsToDescribeRecord(out.Meta.Id, r.Describe)
	if rec.SecurityIpList != "1.1.1.1,2.2.2.2" || rec.Port != 3306 || rec.Extra == "" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToRDS(out, rec)
	if got.Resource.Meta.Id != "rm-123" || got.Resource.Spec.Vendor != resource.VENDOR_TENCENT {
		t.Fatalf("resource not restored: %+v", got.Resource)
	}
	if got.Resource.Spec.Name != "mysql-1" || got.Resource.Cost.PayModeDetail != "PostPaid" {
		t.Fatalf("resource fields not restored: %+v", got.Resource)
	}
	if got.Resource.Status.Phase != "online" || len(got.Resource.Status.PublicAddress) != 1 {
		t.Fatalf("status not restored: %+v", got.Resource.Status)
	}
	if got.Describe.EngineType != "MYSQL" || got.Describe.Cpu != 2 || got.Describe.Port != 3306 {
		t.Fatalf("describe not restored: %+v", got.Describe)
	}
	if len(got.Describe.SecurityIpList) != 2 || got.Describe.Extra["deploy_mode"] != "HA" {
		t.Fatalf("describe slices/extra not restored: %+v", got.Describe)
	}
}
