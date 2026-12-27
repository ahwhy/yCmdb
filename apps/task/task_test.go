package task

import (
	"net/http/httptest"
	"testing"

	"github.com/ahwhy/yCmdb/utils"
)

func TestNewQueryTaskRequestFromHTTPPageBounds(t *testing.T) {
	req := httptest.NewRequest("GET", "/tasks?page_size=999999&page_number=0&keywords=abc", nil)
	q := NewQueryTaskRequestFromHTTP(req)
	if q.PageSize != utils.MaxPageSize {
		t.Fatalf("page size = %d, want %d", q.PageSize, utils.MaxPageSize)
	}
	if q.PageNumber != 1 {
		t.Fatalf("page number = %d, want 1", q.PageNumber)
	}
	if q.Keywords != "abc" {
		t.Fatalf("keywords = %q, want abc", q.Keywords)
	}

	q = NewQueryTaskRequestFromHTTP(httptest.NewRequest("GET", "/tasks", nil))
	if q.PageSize != utils.DefaultPageSize || q.PageNumber != 1 {
		t.Fatalf("defaults = (%d, %d), want (%d, 1)", q.PageSize, q.PageNumber, utils.DefaultPageSize)
	}
}
