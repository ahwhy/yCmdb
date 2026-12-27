package resource

import (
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
