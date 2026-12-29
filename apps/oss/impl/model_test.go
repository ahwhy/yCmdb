package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/oss"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestOSSResourceRoundTrip(t *testing.T) {
	o := oss.NewDefaultOSS()
	res := o.Resource
	res.Meta.Id = "bucket-123"
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "oss-cn-hangzhou"
	res.Spec.Name = "my-bucket"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "storage"})
	res.Status.Phase = "Running"

	o.Describe.Acl = "private"
	o.Describe.StorageClass = "Standard"
	o.Describe.Endpoint = "oss-cn-hangzhou.aliyuncs.com"
	o.Describe.VersioningEnabled = true
	o.Describe.Extra = map[string]string{"redundancy": "LRS"}

	out := ossToResource(o)
	if out.Meta.Id != "bucket-123" || out.Spec.ResourceType != resource.TYPE_BUCKET {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}

	rec := ossToDescribeRecord(out.Meta.Id, o.Describe)
	if rec.Acl != "private" || rec.StorageClass != "Standard" || rec.Extra == "" || !rec.VersioningEnabled {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToOSS(out, rec)
	if got.Resource.Meta.Id != "bucket-123" || got.Describe.Endpoint != "oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("round trip mismatch: %+v %+v", got.Resource, got.Describe)
	}
	if got.Describe.Extra["redundancy"] != "LRS" || !got.Describe.VersioningEnabled {
		t.Fatalf("describe extra/flag not restored: %+v", got.Describe)
	}
}
