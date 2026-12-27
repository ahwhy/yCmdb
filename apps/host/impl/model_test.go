package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestHostResourceRoundTrip(t *testing.T) {
	h := host.NewDefaultHost()
	res := h.Resource
	res.Meta.Id = "i-123"
	res.Meta.CreateAt = 100
	res.Meta.SyncAt = 200
	res.Meta.CredentialId = "sec-1"

	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Zone = "a"
	res.Spec.Name = "web-1"
	res.Spec.Description = "demo"
	res.Spec.Category = "ecs"
	res.Spec.Type = "ecs.g7.large"
	res.Spec.Owner = "acc-1"
	res.Spec.ExpireAt = 999
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "prod"})

	res.Cost.PayMode = resource.PAY_MODE_PRE_PAY
	res.Cost.PayModeDetail = "PrePaid"

	res.Status.Phase = "Running"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	res.Status.PrivateAddress = []string{"10.0.0.1"}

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

	out := hostToResource(h)
	if out.Meta.Id != "i-123" || out.Meta.SerialNumber != "sn-1" {
		t.Fatalf("meta not mapped: %+v", out.Meta)
	}
	if out.Spec.ResourceType != resource.TYPE_HOST || out.Spec.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("spec enum not mapped: %+v", out.Spec)
	}
	if out.Spec.Cpu != 4 || out.Spec.Memory != 8192 || out.Spec.Gpu != 1 || out.Spec.BandWidth != 10 {
		t.Fatalf("spec capacity not mapped: %+v", out.Spec)
	}
	if len(out.Spec.Tags) != 1 || out.Spec.Tags[0].Key != "env" {
		t.Fatalf("tags not mapped: %+v", out.Spec.Tags)
	}

	rec := hostToDescribeRecord(out.Meta.Id, h.Describe)
	if rec.Cpu != 4 || rec.Memory != 8192 || rec.KeyPairName != "kp-1" || rec.SecurityGroups != "sg-1,sg-2" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToHost(out, rec)
	if got.Resource.Meta.Id != "i-123" || got.Resource.Spec.Vendor != resource.VENDOR_ALIYUN || got.Resource.Spec.Region != "cn-hangzhou" {
		t.Fatalf("resource not restored: %+v", got.Resource)
	}
	if got.Resource.Spec.Name != "web-1" || got.Resource.Status.Phase != "Running" || got.Resource.Cost.PayModeDetail != "PrePaid" {
		t.Fatalf("resource fields not restored: %+v", got.Resource)
	}
	if len(got.Resource.Spec.Tags) != 1 || got.Resource.Spec.Tags[0].Value != "prod" {
		t.Fatalf("tags not restored: %+v", got.Resource.Spec.Tags)
	}
	if got.Describe.Cpu != 4 || got.Describe.Memory != 8192 || got.Describe.SerialNumber != "sn-1" {
		t.Fatalf("describe not restored: cpu=%d memory=%d sn=%q", got.Describe.Cpu, got.Describe.Memory, got.Describe.SerialNumber)
	}
	if len(got.Describe.SecurityGroups) != 2 || len(got.Describe.KeyPairName) != 1 {
		t.Fatalf("describe slices not restored: keypair=%v sg=%v", got.Describe.KeyPairName, got.Describe.SecurityGroups)
	}
}

func TestHostPutAndPatch(t *testing.T) {
	h := host.NewDefaultHost()
	h.Resource.Meta.Id = "i-1"
	h.Resource.Spec.Vendor = resource.VENDOR_TENCENT
	h.Resource.Spec.Region = "ap-guangzhou"
	h.Resource.Spec.Zone = "ap-guangzhou-3"
	h.Resource.Spec.Name = "old"
	h.Resource.Spec.Description = "desc"
	h.Resource.Spec.Tags = resource.TagsFromMap(map[string]string{"a": "1", "b": "2"})
	h.Describe.SerialNumber = "sn-1"

	// PATCH: 仅更新 name, 其他字段(含身份字段和未传的 tags)保持不变
	if err := h.Patch(&host.UpdateHostData{
		Spec: &resource.Spec{Name: "renamed", Vendor: resource.VENDOR_HUAWEI, Region: "evil"},
	}); err != nil {
		t.Fatalf("patch error: %s", err)
	}
	if h.Resource.Spec.Name != "renamed" {
		t.Fatalf("name not patched: %q", h.Resource.Spec.Name)
	}
	if h.Resource.Spec.Description != "desc" {
		t.Fatalf("description should keep: %q", h.Resource.Spec.Description)
	}
	if h.Resource.Spec.Vendor != resource.VENDOR_TENCENT || h.Resource.Spec.Region != "ap-guangzhou" {
		t.Fatalf("identity fields must not change by patch: %+v", h.Resource.Spec)
	}
	if len(h.Resource.Spec.Tags) != 2 {
		t.Fatalf("tags should keep: %+v", h.Resource.Spec.Tags)
	}

	// PUT: 替换可编辑字段, 未传即清空; 身份字段保留
	h.Put(&host.UpdateHostData{
		Spec: &resource.Spec{Name: "replaced"},
	})
	if h.Resource.Spec.Name != "replaced" || h.Resource.Spec.Description != "" || len(h.Resource.Spec.Tags) != 0 {
		t.Fatalf("put should replace editable fields: %+v", h.Resource.Spec)
	}
	if h.Resource.Spec.Vendor != resource.VENDOR_TENCENT || h.Resource.Spec.Region != "ap-guangzhou" || h.Resource.Spec.Zone != "ap-guangzhou-3" {
		t.Fatalf("put should keep identity fields: %+v", h.Resource.Spec)
	}
	if h.Describe == nil || h.Describe.SerialNumber != "" {
		t.Fatalf("put should replace describe: %+v", h.Describe)
	}
}
