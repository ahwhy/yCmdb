package utils

import "math"

const (
	// DefaultPageSize 未指定分页大小时使用的默认值
	DefaultPageSize = 20
	// MaxPageSize 单页最大条数, 防止超大分页参数拖垮数据库或耗尽内存
	MaxPageSize = 200
	// maxPageOffset 最大分页偏移量, 避免在 32 位平台上 int 转换溢出或被用于构造超深分页
	maxPageOffset = math.MaxInt32
)

// NormalizePageSize 规整分页大小: <=0 返回默认值, 超过 MaxPageSize 时截断为 MaxPageSize。
func NormalizePageSize(size int64) int64 {
	if size <= 0 {
		return DefaultPageSize
	}
	if size > MaxPageSize {
		return MaxPageSize
	}
	return size
}

// NormalizePageNumber 规整页码(从 1 开始): <=0 返回 1。
func NormalizePageNumber(number int64) int64 {
	if number <= 0 {
		return 1
	}
	return number
}

// ClampPageOffset 把偏移量限制在 [0, maxPageOffset], 保证转成 int 时不会溢出。
func ClampPageOffset(offset int64) int64 {
	if offset < 0 {
		return 0
	}
	if offset > maxPageOffset {
		return maxPageOffset
	}
	return offset
}

// PageOffset 计算分页偏移量, 对乘法溢出与超大页码做保护。
func PageOffset(pageNumber, pageSize int64) int64 {
	pageNumber = NormalizePageNumber(pageNumber)
	pageSize = NormalizePageSize(pageSize)
	steps := pageNumber - 1
	if steps > maxPageOffset/pageSize {
		return maxPageOffset
	}
	return ClampPageOffset(steps * pageSize)
}
