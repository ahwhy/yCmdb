package utils

import "time"

// timeLayouts 各云厂商返回的时间格式集合(按常见程度排序)
var timeLayouts = []string{
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05.999999999Z07:00",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04Z07:00",
	"2006-01-02T15:04Z",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04",
	"2006-01-02",
	"2006-01-02T15:04:05.000Z",
}

// ParseTime 兼容多格式解析云厂商时间, 解析失败返回 0
func ParseTime(s string) int64 {
	if s == "" {
		return 0
	}

	for _, layout := range timeLayouts {
		if ts, err := time.Parse(layout, s); err == nil {
			return ts.UnixNano() / 1000000
		}
	}

	return 0
}
