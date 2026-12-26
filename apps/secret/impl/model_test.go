package impl

import (
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
)

func TestSecretRecordRoundTrip(t *testing.T) {
	ins := &secret.Secret{
		Id:              "sec-1",
		CreateAt:        100,
		Description:     "aliyun prod",
		Vendor:          resource.Vendor_ALIYUN,
		AllowRegions:    []string{"cn-hangzhou", "cn-beijing"},
		Address:         "https://ecs.aliyuncs.com",
		CrendentialType: secret.CrendentialType_API_KEY,
		ApiKey:          "ak",
		ApiSecret:       "cipher",
		RequestRate:     5,
	}

	rec := secretToRecord(ins)
	if rec.Vendor != int32(resource.VENDOR_ALIYUN) {
		t.Fatalf("vendor should be stored as new enum, got %d", rec.Vendor)
	}
	if rec.AllowRegions != "cn-hangzhou,cn-beijing" {
		t.Fatalf("allow regions = %s", rec.AllowRegions)
	}

	got := recordToSecret(rec)
	if got.Vendor != resource.Vendor_ALIYUN || got.Description != "aliyun prod" {
		t.Fatalf("secret not restored: %+v", got)
	}
	if len(got.AllowRegions) != 2 || got.AllowRegions[0] != "cn-hangzhou" {
		t.Fatalf("allow regions not restored: %+v", got.AllowRegions)
	}
	if got.ApiKey != "ak" || got.RequestRate != 5 {
		t.Fatalf("fields not restored: %+v", got)
	}
}
