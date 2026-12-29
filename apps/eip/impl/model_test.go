package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/eip"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestEIPResourceRoundTrip(t *testing.T) {
	e := eip.NewDefaultEIP()
	res := e.Resource
	res.Meta.Id = "eip-123"
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Name = "eip-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"role": "nat"})
	res.Status.Phase = "Available"
	res.Status.PublicAddress = []string{"1.2.3.4"}

	e.Describe.Isp = "BGP"
	e.Describe.BandWidth = "100"
	e.Describe.InstanceId = "nat-1"
	e.Describe.InstanceType = "NAT"
	e.Describe.InstanceRegion = "cn-hangzhou"
	e.Describe.Mode = "NAT"

	out := eipToResource(e)
	if out.Meta.Id != "eip-123" || out.Spec.ResourceType != resource.TYPE_EIP || out.Spec.BandWidth != 100 {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}

	rec := eipToDescribeRecord(out.Meta.Id, e.Describe)
	if rec.BandWidth != "100" || rec.InstanceId != "nat-1" || rec.Mode != "NAT" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToEIP(out, rec)
	if got.Resource.Meta.Id != "eip-123" || got.Describe.Isp != "BGP" || got.Describe.InstanceType != "NAT" {
		t.Fatalf("round trip mismatch: %+v %+v", got.Resource, got.Describe)
	}
}
