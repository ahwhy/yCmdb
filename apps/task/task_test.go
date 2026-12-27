package task

import (
	"net/http/httptest"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"
)

func TestNewQueryTaskRequestFromHTTPPageBounds(t *testing.T) {
	req := httptest.NewRequest("GET", "/tasks?page_size=999999&page_number=0&keywords=abc", nil)
	q, err := NewQueryTaskRequestFromHTTP(req)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if q.PageSize != utils.MaxPageSize {
		t.Fatalf("page size = %d, want %d", q.PageSize, utils.MaxPageSize)
	}
	if q.PageNumber != 1 {
		t.Fatalf("page number = %d, want 1", q.PageNumber)
	}
	if q.Keywords != "abc" {
		t.Fatalf("keywords = %q, want abc", q.Keywords)
	}
	if q.ResourceType != nil {
		t.Fatalf("resource_type should be nil when absent, got %v", q.ResourceType)
	}

	q, err = NewQueryTaskRequestFromHTTP(httptest.NewRequest("GET", "/tasks", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if q.PageSize != utils.DefaultPageSize || q.PageNumber != 1 {
		t.Fatalf("defaults = (%d, %d), want (%d, 1)", q.PageSize, q.PageNumber, utils.DefaultPageSize)
	}
}

func TestNewQueryTaskRequestFromHTTPResourceType(t *testing.T) {
	// HOST 枚举值为 0, 使用 optional 后应能区分"未指定"与"HOST"
	q, err := NewQueryTaskRequestFromHTTP(httptest.NewRequest("GET", "/tasks?resource_type=HOST", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if q.ResourceType == nil || *q.ResourceType != resource.TYPE_HOST {
		t.Fatalf("resource_type = %v, want HOST", q.ResourceType)
	}

	q, err = NewQueryTaskRequestFromHTTP(httptest.NewRequest("GET", "/tasks?resource_type=rds", nil))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if q.ResourceType == nil || *q.ResourceType != resource.TYPE_RDS {
		t.Fatalf("resource_type = %v, want RDS", q.ResourceType)
	}

	if _, err := NewQueryTaskRequestFromHTTP(httptest.NewRequest("GET", "/tasks?resource_type=NOT_EXIST", nil)); err == nil {
		t.Fatal("expected error for invalid resource_type")
	}
}
