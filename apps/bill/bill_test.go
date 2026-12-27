package bill

import (
	"net/http/httptest"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
)

func TestNewQueryBillRequestFromHTTP(t *testing.T) {
	// 默认请求: 默认分页, 无条件
	req, err := NewQueryBillRequestFromHTTP(httptest.NewRequest("GET", "/bills", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if req.Page.GetPageSize() != 20 || req.Page.GetPageNumber() != 1 {
		t.Fatalf("default page = %+v", req.Page)
	}
	if req.Vendor != nil || req.Month != "" || len(req.Tags) != 0 {
		t.Fatalf("unexpected default request: %+v", req)
	}

	// 完整条件
	target := "/bills?page_size=15&page_number=3&offset=7&domain=d1&namespace=ns1&env=prod" +
		"&vendor=huawei&month=2026-12&account_id=1001&region_code=cn-north-4" +
		"&product_code=ecs&instance_id=i-1&tags=env=prod,team=infra"
	req, err = NewQueryBillRequestFromHTTP(httptest.NewRequest("GET", target, nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if req.Page.GetPageSize() != 15 || req.Page.GetPageNumber() != 3 || req.Page.GetOffset() != 7 {
		t.Fatalf("page = %+v", req.Page)
	}
	if req.Vendor == nil || *req.Vendor != resource.VENDOR_HUAWEI {
		t.Fatalf("vendor = %v", req.Vendor)
	}
	if req.Domain != "d1" || req.Namespace != "ns1" || req.Env != "prod" || req.Month != "2026-12" ||
		req.AccountId != "1001" || req.RegionCode != "cn-north-4" || req.ProductCode != "ecs" || req.InstanceId != "i-1" {
		t.Fatalf("unexpected request: %+v", req)
	}
	if len(req.Tags) != 2 || req.Tags[0].Key != "env" || req.Tags[0].Value != "prod" ||
		req.Tags[1].Key != "team" || req.Tags[1].Value != "infra" {
		t.Fatalf("tags = %+v", req.Tags)
	}

	// 显式传 vendor=ALIYUN(枚举 0) 时应能区分于未指定
	req, err = NewQueryBillRequestFromHTTP(httptest.NewRequest("GET", "/bills?vendor=ALIYUN", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if req.Vendor == nil || *req.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("aliyun vendor = %v, want non-nil ALIYUN(0)", req.Vendor)
	}

	// 重复 tag 参数也支持
	req, err = NewQueryBillRequestFromHTTP(httptest.NewRequest("GET", "/bills?tag=a=1&tag=b=2", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if len(req.Tags) != 2 || req.Tags[0].Key != "a" || req.Tags[1].Key != "b" {
		t.Fatalf("tags = %+v", req.Tags)
	}
}

func TestNewQueryBillRequestFromHTTPInvalid(t *testing.T) {
	for _, target := range []string{
		"/bills?vendor=not_exist",
		"/bills?tags=no_equal_sign",
		"/bills?tags==novalue",
	} {
		if _, err := NewQueryBillRequestFromHTTP(httptest.NewRequest("GET", target, nil)); err == nil {
			t.Errorf("%s: expected error, got nil", target)
		}
	}
}
