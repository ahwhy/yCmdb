package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/disk"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestDiskResourceRoundTrip(t *testing.T) {
	d := disk.NewDefaultDisk()
	res := d.Resource
	res.Meta.Id = "d-123"
	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = "ap-shanghai"
	res.Spec.Name = "data-disk-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "storage"})
	res.Cost.PayMode = resource.PAY_MODE_POST_PAY
	res.Status.Phase = "ATTACHED"

	d.Describe.Type = "data"
	d.Describe.InstanceId = "ins-1"
	d.Describe.Size = 200
	d.Describe.Device = "/dev/xvdc"
	d.Describe.Portable = true
	d.Describe.Encrypted = true
	d.Describe.EnableAutoSnapshot = true
	d.Describe.DeleteWithInstance = true

	out := diskToResource(d)
	if out.Meta.Id != "d-123" || out.Spec.ResourceType != resource.TYPE_DISK {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}
	if out.Spec.Vendor != resource.VENDOR_TENCENT || out.Spec.Name != "data-disk-1" || out.Spec.Storage != 200 {
		t.Fatalf("spec fields not mapped: %+v", out.Spec)
	}

	rec := diskToDescribeRecord(out.Meta.Id, d.Describe)
	if rec.Size != 200 || rec.InstanceId != "ins-1" || !rec.Portable || !rec.Encrypted {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToDisk(out, rec)
	if got.Resource.Meta.Id != "d-123" || got.Describe.Type != "data" || got.Describe.Size != 200 || !got.Describe.DeleteWithInstance {
		t.Fatalf("round trip mismatch: %+v %+v", got.Resource, got.Describe)
	}
}
