package utils

import "testing"

func TestNormalizePageSize(t *testing.T) {
	cases := []struct {
		in   int64
		want int64
	}{
		{-1, DefaultPageSize},
		{0, DefaultPageSize},
		{1, 1},
		{20, 20},
		{MaxPageSize, MaxPageSize},
		{MaxPageSize + 1, MaxPageSize},
		{1 << 30, MaxPageSize},
	}
	for _, c := range cases {
		if got := NormalizePageSize(c.in); got != c.want {
			t.Fatalf("NormalizePageSize(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestNormalizePageNumber(t *testing.T) {
	if got := NormalizePageNumber(0); got != 1 {
		t.Fatalf("NormalizePageNumber(0) = %d, want 1", got)
	}
	if got := NormalizePageNumber(-5); got != 1 {
		t.Fatalf("NormalizePageNumber(-5) = %d, want 1", got)
	}
	if got := NormalizePageNumber(3); got != 3 {
		t.Fatalf("NormalizePageNumber(3) = %d, want 3", got)
	}
}

func TestPageOffset(t *testing.T) {
	if got := PageOffset(1, 20); got != 0 {
		t.Fatalf("first page offset = %d, want 0", got)
	}
	if got := PageOffset(3, 20); got != 40 {
		t.Fatalf("third page offset = %d, want 40", got)
	}
	// 超大分页大小被截断后再计算偏移
	if got := PageOffset(2, 1<<40); got != MaxPageSize {
		t.Fatalf("offset with huge page size = %d, want %d", got, MaxPageSize)
	}
	// 超大页码/溢出保护
	if got := PageOffset(1<<40, 1<<40); got != maxPageOffset {
		t.Fatalf("offset with huge page number = %d, want %d", got, maxPageOffset)
	}
	if got := PageOffset(0, 0); got != 0 {
		t.Fatalf("offset with zero page = %d, want 0", got)
	}
	if got := int(PageOffset(1<<31, MaxPageSize)); got < 0 {
		t.Fatalf("offset overflowed on int conversion: %d", got)
	}
}

func TestClampPageOffset(t *testing.T) {
	if got := ClampPageOffset(-1); got != 0 {
		t.Fatalf("ClampPageOffset(-1) = %d, want 0", got)
	}
	if got := ClampPageOffset(maxPageOffset + 1); got != maxPageOffset {
		t.Fatalf("ClampPageOffset overflow = %d, want %d", got, maxPageOffset)
	}
}
