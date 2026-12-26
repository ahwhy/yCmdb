package resource

import "testing"

func TestLegacyEnumMapping(t *testing.T) {
	vendors := []Vendor{Vendor_ALIYUN, Vendor_TENCENT, Vendor_HUAWEI, Vendor_VSPHERE}
	for _, v := range vendors {
		got := VendorToLegacyVendor(LegacyVendorToVendor(v))
		if got != v {
			t.Fatalf("vendor round trip failed: %v -> %v", v, got)
		}
	}

	types := []Type{Type_HOST, Type_RDS, Type_BILL}
	for _, tp := range types {
		got := TypeToLegacyType(LegacyTypeToType(tp))
		if got != tp {
			t.Fatalf("type round trip failed: %v -> %v", tp, got)
		}
	}
}

func TestLegacyToResourceRoundTrip(t *testing.T) {
	base := &Base{
		Id:           "local-id",
		InstanceId:   "i-123",
		Vendor:       Vendor_ALIYUN,
		ResourceType: Type_HOST,
		Region:       "cn-hangzhou",
		Zone:         "cn-hangzhou-a",
		CreateAt:     100,
		SyncAt:       200,
		SecretId:     "sec-1",
	}
	info := &Information{
		ExpireAt:    999,
		Category:    "ecs",
		Type:        "ecs.g6.large",
		Name:        "web-1",
		Description: "demo",
		Status:      "Running",
		Tags:        map[string]string{"env": "prod", "app": "web"},
		UpdateAt:    150,
		SyncAccount: "acc-1",
		PublicIp:    []string{"1.2.3.4"},
		PrivateIp:   []string{"10.0.0.1"},
		PayType:     "PrePaid",
	}

	res := LegacyToResource(base, info)
	if res.Meta.Id != "i-123" {
		t.Fatalf("meta.id = %s, want i-123", res.Meta.Id)
	}
	if res.Meta.CredentialId != "sec-1" || res.Meta.CreateAt != 100 || res.Meta.SyncAt != 200 {
		t.Fatalf("meta fields not mapped: %+v", res.Meta)
	}
	if res.Spec.Vendor != VENDOR_ALIYUN || res.Spec.ResourceType != TYPE_HOST {
		t.Fatalf("enum fields not mapped: vendor=%v type=%v", res.Spec.Vendor, res.Spec.ResourceType)
	}
	if res.Spec.Region != "cn-hangzhou" || res.Spec.Zone != "cn-hangzhou-a" || res.Spec.Name != "web-1" {
		t.Fatalf("spec fields not mapped: %+v", res.Spec)
	}
	if res.Cost.PayMode != PAY_MODE_PRE_PAY || res.Cost.PayModeDetail != "PrePaid" {
		t.Fatalf("cost not mapped: %+v", res.Cost)
	}
	if len(res.Status.PublicAddress) != 1 || res.Status.PublicAddress[0] != "1.2.3.4" {
		t.Fatalf("public address not mapped: %+v", res.Status)
	}
	if len(res.Spec.Tags) != 2 {
		t.Fatalf("tags not mapped: %d", len(res.Spec.Tags))
	}

	gotBase, gotInfo := ResourceToLegacy(res)
	if gotBase.Id != "i-123" || gotBase.InstanceId != "i-123" {
		t.Fatalf("base id not restored: %+v", gotBase)
	}
	if gotBase.Vendor != Vendor_ALIYUN || gotBase.ResourceType != Type_HOST {
		t.Fatalf("legacy enums not restored: %+v", gotBase)
	}
	if gotInfo.Name != "web-1" || gotInfo.Status != "Running" || gotInfo.PayType != "PrePaid" {
		t.Fatalf("information not restored: %+v", gotInfo)
	}
	if gotInfo.Tags["env"] != "prod" || gotInfo.PrivateIp[0] != "10.0.0.1" {
		t.Fatalf("tags/private ip not restored: %+v", gotInfo)
	}
}
