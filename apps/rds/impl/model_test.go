package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestRDSResourceRoundTrip(t *testing.T) {
	r := rds.NewDefaultRDS()
	r.Base.Id = "rm-123"
	r.Base.InstanceId = "rm-123"
	r.Base.Vendor = resource.Vendor_TENCENT
	r.Base.Region = "ap-beijing"
	r.Base.Zone = "ap-beijing-1"
	r.Base.SecretId = "sec-1"
	r.Base.SyncAt = 200

	r.Information.Name = "mysql-1"
	r.Information.Status = "online"
	r.Information.PublicIp = []string{"1.2.3.4"}
	r.Information.PrivateIp = []string{"10.0.0.1"}
	r.Information.PayType = "PostPaid"

	r.Describe.EngineType = "MYSQL"
	r.Describe.EngineVersion = "8.0"
	r.Describe.Cpu = 2
	r.Describe.Memory = 4096
	r.Describe.StorageCapacity = 100
	r.Describe.Port = 3306
	r.Describe.SecurityIpList = []string{"1.1.1.1", "2.2.2.2"}
	r.Describe.Extra = map[string]string{"deploy_mode": "HA"}

	res := rdsToResource(r)
	if res.Meta.Id != "rm-123" || res.Spec.ResourceType != resource.TYPE_RDS {
		t.Fatalf("resource not mapped: %+v %+v", res.Meta, res.Spec)
	}
	if res.Spec.Cpu != 2 || res.Spec.Memory != 4096 || res.Spec.Storage != 100 {
		t.Fatalf("spec capacity not mapped: %+v", res.Spec)
	}
	if res.Cost.PayMode != resource.PAY_MODE_POST_PAY {
		t.Fatalf("pay mode not mapped: %+v", res.Cost)
	}

	rec := rdsToDescribeRecord(res.Meta.Id, r.Describe)
	if rec.SecurityIpList != "1.1.1.1,2.2.2.2" || rec.Port != 3306 || rec.Extra == "" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToRDS(res, rec)
	if got.Base.Id != "rm-123" || got.Base.Vendor != resource.Vendor_TENCENT {
		t.Fatalf("base not restored: %+v", got.Base)
	}
	if got.Information.Name != "mysql-1" || got.Information.PayType != "PostPaid" {
		t.Fatalf("information not restored: %+v", got.Information)
	}
	if got.Describe.EngineType != "MYSQL" || got.Describe.Cpu != 2 || got.Describe.Port != 3306 {
		t.Fatalf("describe not restored: %+v", got.Describe)
	}
	if len(got.Describe.SecurityIpList) != 2 || got.Describe.Extra["deploy_mode"] != "HA" {
		t.Fatalf("describe slices/extra not restored: %+v", got.Describe)
	}
}
