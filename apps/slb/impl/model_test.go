package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/slb"
)

func TestSLBResourceRoundTrip(t *testing.T) {
	s := slb.NewDefaultSLB()
	res := s.Resource
	res.Meta.Id = "lb-123"
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Name = "lb-1"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"team": "network"})
	res.Status.Phase = "Active"
	res.Status.PublicAddress = []string{"1.2.3.4"}

	s.Describe.Domain = "lb.aliyuncs.com"
	s.Describe.StatusAt = 1700000000
	s.Describe.IpVersion = "ipv4"
	s.Describe.NetworkType = "vpc"

	out := slbToResource(s)
	if out.Meta.Id != "lb-123" || out.Spec.ResourceType != resource.TYPE_LB {
		t.Fatalf("resource not mapped: %+v %+v", out.Meta, out.Spec)
	}

	rec := slbToDescribeRecord(out.Meta.Id, s.Describe)
	if rec.Domain != "lb.aliyuncs.com" || rec.StatusAt != 1700000000 || rec.NetworkType != "vpc" {
		t.Fatalf("describe record mismatch: %+v", rec)
	}

	got := resourceToSLB(out, rec)
	if got.Resource.Meta.Id != "lb-123" || got.Describe.Domain != "lb.aliyuncs.com" || got.Describe.IpVersion != "ipv4" {
		t.Fatalf("round trip mismatch: %+v %+v", got.Resource, got.Describe)
	}
}
