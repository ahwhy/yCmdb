package resource

import "strings"

// 本文件负责旧版 Base/Information 模型与新版 Meta/Spec/Cost/Status 模型之间的转换，
// 供 host/rds/secret/task 等仍使用旧版 protobuf 的模块迁移到新表结构使用。

// LegacyVendorToVendor 旧版厂商枚举(从1开始) -> 新版 VENDOR 枚举(从0开始)
func LegacyVendorToVendor(v Vendor) VENDOR {
	switch v {
	case Vendor_ALIYUN:
		return VENDOR_ALIYUN
	case Vendor_TENCENT:
		return VENDOR_TENCENT
	case Vendor_HUAWEI:
		return VENDOR_HUAWEI
	case Vendor_VSPHERE:
		return VENDOR_VSPHERE
	default:
		return VENDOR_ALIYUN
	}
}

// VendorToLegacyVendor 新版 VENDOR 枚举 -> 旧版厂商枚举
func VendorToLegacyVendor(v VENDOR) Vendor {
	switch v {
	case VENDOR_ALIYUN:
		return Vendor_ALIYUN
	case VENDOR_TENCENT:
		return Vendor_TENCENT
	case VENDOR_HUAWEI:
		return Vendor_HUAWEI
	case VENDOR_VSPHERE:
		return Vendor_VSPHERE
	default:
		return Vendor_NULL
	}
}

// LegacyTypeToType 旧版资源类型 -> 新版 TYPE
func LegacyTypeToType(t Type) TYPE {
	switch t {
	case Type_HOST:
		return TYPE_HOST
	case Type_RDS:
		return TYPE_RDS
	case Type_BILL:
		return TYPE_BILL
	default:
		return TYPE_OTHER
	}
}

// TypeToLegacyType 新版 TYPE -> 旧版资源类型
func TypeToLegacyType(t TYPE) Type {
	switch t {
	case TYPE_HOST:
		return Type_HOST
	case TYPE_RDS:
		return Type_RDS
	case TYPE_BILL:
		return Type_BILL
	default:
		return Type_UNSUPORT
	}
}

// PayModeFromString 把旧版字符串计费方式转换为新版 PAY_MODE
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

// LegacyToResource 旧版 base+information -> 新版 Resource
func LegacyToResource(base *Base, info *Information) *Resource {
	if base == nil {
		base = &Base{}
	}
	if info == nil {
		info = &Information{}
	}

	res := NewDefaultResource(LegacyTypeToType(base.ResourceType))
	res.Meta.Id = base.InstanceId
	if res.Meta.Id == "" {
		res.Meta.Id = base.Id
	}
	res.Meta.SyncAt = base.SyncAt
	res.Meta.CreateAt = base.CreateAt
	res.Meta.CredentialId = base.SecretId

	res.Spec.Vendor = LegacyVendorToVendor(base.Vendor)
	res.Spec.ResourceType = LegacyTypeToType(base.ResourceType)
	res.Spec.Region = base.Region
	res.Spec.Zone = base.Zone
	res.Spec.Owner = info.SyncAccount
	res.Spec.Name = info.Name
	res.Spec.Category = info.Category
	res.Spec.Type = info.Type
	res.Spec.Description = info.Description
	res.Spec.ExpireAt = info.ExpireAt
	res.Spec.UpdateAt = info.UpdateAt

	for k, v := range info.Tags {
		res.AddTag(&Tag{
			Purpose: TAG_PURPOSE_THIRDPARTY,
			Key:     k,
			Value:   v,
			Weight:  1,
		})
	}

	res.Cost.PayMode = PayModeFromString(info.PayType)
	res.Cost.PayModeDetail = info.PayType

	res.Status.Phase = info.Status
	res.Status.PublicAddress = append([]string{}, info.PublicIp...)
	res.Status.PrivateAddress = append([]string{}, info.PrivateIp...)

	return res
}

// ResourceToLegacy 新版 Resource -> 旧版 base+information
func ResourceToLegacy(r *Resource) (*Base, *Information) {
	base := &Base{}
	info := &Information{}
	if r == nil {
		return base, info
	}

	if r.Meta != nil {
		base.Id = r.Meta.Id
		base.InstanceId = r.Meta.Id
		base.SyncAt = r.Meta.SyncAt
		base.CreateAt = r.Meta.CreateAt
		base.SecretId = r.Meta.CredentialId
	}

	if r.Spec != nil {
		base.Vendor = VendorToLegacyVendor(r.Spec.Vendor)
		base.ResourceType = TypeToLegacyType(r.Spec.ResourceType)
		base.Region = r.Spec.Region
		base.Zone = r.Spec.Zone
		info.ExpireAt = r.Spec.ExpireAt
		info.Category = r.Spec.Category
		info.Type = r.Spec.Type
		info.Name = r.Spec.Name
		info.Description = r.Spec.Description
		info.UpdateAt = r.Spec.UpdateAt
		info.SyncAccount = r.Spec.Owner
		if len(r.Spec.Tags) > 0 {
			info.Tags = make(map[string]string, len(r.Spec.Tags))
			for i := range r.Spec.Tags {
				t := r.Spec.Tags[i]
				if t == nil || t.Key == "" {
					continue
				}
				info.Tags[t.Key] = t.Value
			}
		}
	}

	if r.Status != nil {
		info.Status = r.Status.Phase
		info.PublicIp = append([]string{}, r.Status.PublicAddress...)
		info.PrivateIp = append([]string{}, r.Status.PrivateAddress...)
	}

	if r.Cost != nil {
		info.PayType = r.Cost.PayModeDetail
		if info.PayType == "" && r.Cost.PayMode != PAY_MODE_NULL {
			info.PayType = r.Cost.PayMode.String()
		}
	}

	if r.ContentHash != nil {
		base.ResourceHash = r.ContentHash.SpecHash
		base.DescribeHash = r.ContentHash.StatusHash
	}

	return base, info
}
