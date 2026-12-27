package resource

import (
	"net/http/httptest"
	"testing"

	"github.com/ahwhy/yCmdb/utils"
)

func TestSearchRequestPageBounds(t *testing.T) {
	req := NewSearchRequest()
	if got := req.PageSizeValue(); got != utils.DefaultPageSize {
		t.Fatalf("default page size = %d, want %d", got, utils.DefaultPageSize)
	}
	if got := req.PageOffset(); got != 0 {
		t.Fatalf("default offset = %d, want 0", got)
	}

	req.Page.PageSize = 100000
	req.Page.PageNumber = 1 << 40
	if got := req.PageSizeValue(); got != utils.MaxPageSize {
		t.Fatalf("huge page size = %d, want %d", got, utils.MaxPageSize)
	}
	if got := req.PageOffset(); got < 0 || got > 1<<31-1 {
		t.Fatalf("offset out of safe range: %d", got)
	}

	req.Page.PageSize = 20
	req.Page.PageNumber = 3
	if got := req.PageOffset(); got != 40 {
		t.Fatalf("third page offset = %d, want 40", got)
	}

	// 显式 offset 优先, 并做上下界保护
	req.Page.Offset = 123
	if got := req.PageOffset(); got != 123 {
		t.Fatalf("explicit offset = %d, want 123", got)
	}
	req.Page.Offset = -1
	req.Page.PageNumber = 1
	if got := req.PageOffset(); got != 0 {
		t.Fatalf("negative explicit offset = %d, want 0", got)
	}
}

func TestNewSearchRequestFromHTTP(t *testing.T) {
	r := httptest.NewRequest("GET",
		"/search?vendor=TENCENT&resource_type=HOST&keywords=web&tag=env=prod&with_tags=true&page_size=10&page_number=2&usage_mode=SHARED", nil)
	req, err := NewSearchRequestFromHTTP(r)
	if err != nil {
		t.Fatalf("parse search request error: %s", err)
	}
	if req.Vendor == nil || *req.Vendor != VENDOR_TENCENT {
		t.Fatalf("vendor = %v, want TENCENT", req.Vendor)
	}
	if req.Type == nil || *req.Type != TYPE_HOST {
		t.Fatalf("type = %v, want HOST", req.Type)
	}
	if req.UsageMode == nil || *req.UsageMode != USAGE_MODE_SHARED {
		t.Fatalf("usage_mode = %v, want SHARED", req.UsageMode)
	}
	if req.Keywords != "web" || !req.WithTags || req.Page.GetPageSize() != 10 || req.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected request: %+v", req)
	}
	if len(req.Tags) != 1 || req.Tags[0].Key != "env" || len(req.Tags[0].Values) != 1 || req.Tags[0].Values[0] != "prod" {
		t.Fatalf("unexpected tags: %+v", req.Tags)
	}

	// type 作为 resource_type 的别名, vendor 兼容数值字符串(ALIYUN=0)
	req, err = NewSearchRequestFromHTTP(httptest.NewRequest("GET", "/search?type=RDS&vendor=0", nil))
	if err != nil {
		t.Fatalf("parse alias request error: %s", err)
	}
	if req.Type == nil || *req.Type != TYPE_RDS {
		t.Fatalf("alias type = %v, want RDS", req.Type)
	}
	if req.Vendor == nil || *req.Vendor != VENDOR_ALIYUN {
		t.Fatalf("numeric vendor = %v, want ALIYUN", req.Vendor)
	}

	for _, q := range []string{"?vendor=NOTEXIST", "?resource_type=NOTEXIST", "?usage_mode=NOTEXIST", "?tag=badformat"} {
		if _, err := NewSearchRequestFromHTTP(httptest.NewRequest("GET", "/search"+q, nil)); err == nil {
			t.Errorf("query %q should return error", q)
		}
	}
}
