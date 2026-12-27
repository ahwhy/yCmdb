package resource

import "strings"

// PayModeFromString 把云厂商返回的计费方式字符串转换为统一的 PAY_MODE 枚举。
func PayModeFromString(s string) PAY_MODE {
	ls := strings.ToLower(strings.TrimSpace(s))
	switch ls {
	case "prepaid", "prepaidbybandwidth", "prepaidbytraffic", "prepay", "pre_pay", "subscription", "包年包月":
		return PAY_MODE_PRE_PAY
	case "postpaid", "postpaidbybandwidth", "postpaidbytraffic", "postpay", "post_pay", "payasyougo", "按需":
		return PAY_MODE_POST_PAY
	case "reserved", "reserved_pay":
		return PAY_MODE_RESERVED_PAY
	case "spot", "spot_pay":
		return PAY_MODE_SPOT_PAY
	default:
		return PAY_MODE_NULL
	}
}

// TagsFromMap 把云厂商返回的标签 map 转换为统一标签列表(系统第三方标签, 权重 1)。
func TagsFromMap(m map[string]string) []*Tag {
	if len(m) == 0 {
		return nil
	}
	tags := make([]*Tag, 0, len(m))
	for k, v := range m {
		if k == "" {
			continue
		}
		tags = append(tags, &Tag{
			Purpose: TAG_PURPOSE_THIRDPARTY,
			Key:     k,
			Value:   v,
			Weight:  1,
		})
	}
	return tags
}
