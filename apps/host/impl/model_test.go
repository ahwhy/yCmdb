package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestHostResourceRoundTrip(t *testing.T) {
	h := host.NewDefaultHost()
	h.Base.Id = "i-123"
	h.Base.InstanceId = "i-123"
	h.Base.Vendor = resource.Vendor_ALIYUN
	h.Base.Region = "cn-hangzhou"
	h.Base.Zone = "a"
	h.Base.CreateAt = 100
	h.Base.SyncAt = 200
	h.Base.SecretId = "sec-1"

	h.Information.Name = "web-1"
	h.Information.Description = "demo"
	h.Information.Status = "Running"
	h.Information.Tags = map[string]string{"env": "prod"}
	h.Information.PublicIp = []string{"1.2.3.4"}
	h.Information.PrivateIp = []string{"10.0.0.1"}
	h.Information.PayType = "PrePaid"
	h.Information.SyncAccount = "acc-1"
	h.Information.ExpireAt = 999

	h.Describe.Cpu = 4
	h.Describe.Memory = 8192
	h.Describe.GpuAmount = 1
	h.Describe.OsType = "linux"
	h.Describe.OsName = "ubuntu"
	h.Describe.SerialNumber = "sn-1"
	h.Describe.ImageId = "img-1"
	h.Describe.InternetMaxBandwidthOut = 10
	h.Describe.InternetMaxBandwidthIn = 5
	h.Describe.KeyPairName = []string{"kp-1"}
	h.Describe.SecurityGroups = []string{"sg-1", "sg-2"}

	res := hostToResource(h)
	if res.Meta.Id != "i-123" || res.Meta.SerialNumber != "sn-1" {
		t.Fatalf("meta not mapped: %+v", res.Meta)
	}
	if res.Spec.ResourceType != resource.TYPE_HOST || res.Spec.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("spec enum not mapped: %+v", res.Spec)
	}
	if res.Spec.Cpu != 4 || res.Spec.Memory != 8192 || res.Spec.Gpu != 1 {
		t.Fatalf("spec capacity not mapped: %+v", res.Spec)
	}
	if len(res.Spec.Tags) != 1 || res.Spec.Tags[0].Key != "env" {
		t.Fatalf("tags not mapped: %+v", res.Spec.Tags)
	}

	rec := hostToDescribeRecord(res.Meta.Id, h.Describe)
	if rec.Cpu != 4 || rec.Memory != 8192 || rec.KeyPairName != "kp-1" || rec.SecurityGroups != "sg-1,sg-2" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToHost(res, rec)
	if got.Base.Id != "i-123" || got.Base.Vendor != resource.Vendor_ALIYUN || got.Base.Region != "cn-hangzhou" {
		t.Fatalf("base not restored: %+v", got.Base)
	}
	if got.Information.Name != "web-1" || got.Information.Status != "Running" || got.Information.PayType != "PrePaid" {
		t.Fatalf("information not restored: %+v", got.Information)
	}
	if got.Information.Tags["env"] != "prod" {
		t.Fatalf("tags not restored: %+v", got.Information.Tags)
	}
	if got.Describe.Cpu != 4 || got.Describe.Memory != 8192 || got.Describe.SerialNumber != "sn-1" {
		t.Fatalf("describe not restored: cpu=%d memory=%d sn=%q", got.Describe.Cpu, got.Describe.Memory, got.Describe.SerialNumber)
	}
	if len(got.Describe.SecurityGroups) != 2 || len(got.Describe.KeyPairName) != 1 {
		t.Fatalf("describe slices not restored: keypair=%v sg=%v", got.Describe.KeyPairName, got.Describe.SecurityGroups)
	}
}
