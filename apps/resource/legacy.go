package resource

import (
	"strings"

	"github.com/ahwhy/yCmdb/utils"
)

// 本文件保留重构前 resource.Base / resource.Information 等类型定义,
// 供尚未迁移到新模型(Meta/Spec/Status/Cost)的 host/rds/secret/task 等旧模块编译使用。
// 迁移完成后应删除本文件。

// LegacyVendor 是旧版厂商枚举(注意与新版 VENDOR 区分)
type Vendor int32

const (
	Vendor_NULL    Vendor = 0
	Vendor_ALIYUN  Vendor = 1
	Vendor_TENCENT Vendor = 2
	Vendor_HUAWEI  Vendor = 3
	Vendor_VSPHERE Vendor = 4
)

func (x Vendor) String() string {
	switch x {
	case Vendor_ALIYUN:
		return "ALIYUN"
	case Vendor_TENCENT:
		return "TENCENT"
	case Vendor_HUAWEI:
		return "HUAWEI"
	case Vendor_VSPHERE:
		return "VSPHERE"
	default:
		return "NULL"
	}
}

func (t Vendor) Equal(target Vendor) bool {
	return t == target
}

func (t Vendor) IsIn(targets ...Vendor) bool {
	for _, target := range targets {
		if t.Equal(target) {
			return true
		}
	}
	return false
}

// LegacyType 是旧版资源类型枚举(注意与新版 TYPE 区分)
type Type int32

const (
	Type_UNSUPORT Type = 0
	Type_HOST     Type = 1
	Type_RDS      Type = 2
	Type_BILL     Type = 99
)

func (x Type) String() string {
	switch x {
	case Type_HOST:
		return "HOST"
	case Type_RDS:
		return "RDS"
	case Type_BILL:
		return "BILL"
	default:
		return "UNSUPORT"
	}
}

func (t Type) Equal(target Type) bool {
	return t == target
}

func (t Type) IsIn(targets ...Type) bool {
	for _, target := range targets {
		if t.Equal(target) {
			return true
		}
	}
	return false
}

// Base 旧版资源基础信息
type Base struct {
	Id           string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	SyncAt       int64  `protobuf:"varint,2,opt,name=sync_at,json=syncAt,proto3" json:"sync_at,omitempty"`
	SecretId     string `protobuf:"bytes,3,opt,name=secret_id,json=secretId,proto3" json:"secret_id,omitempty"`
	Vendor       Vendor `protobuf:"varint,4,opt,name=vendor,proto3,enum=ahwhy.yCmdb.resource.Vendor" json:"vendor,omitempty"`
	ResourceType Type   `protobuf:"varint,5,opt,name=resource_type,json=resourceType,proto3,enum=ahwhy.yCmdb.resource.Type" json:"resource_type,omitempty"`
	Region       string `protobuf:"bytes,6,opt,name=region,proto3" json:"region,omitempty"`
	Zone         string `protobuf:"bytes,7,opt,name=zone,proto3" json:"zone,omitempty"`
	CreateAt     int64  `protobuf:"varint,8,opt,name=create_at,json=createAt,proto3" json:"create_at,omitempty"`
	InstanceId   string `protobuf:"bytes,9,opt,name=instance_id,json=instanceId,proto3" json:"instance_id,omitempty"`
	ResourceHash string `protobuf:"bytes,10,opt,name=resource_hash,json=resourceHash,proto3" json:"resource_hash,omitempty"`
	DescribeHash string `protobuf:"bytes,11,opt,name=describe_hash,json=describeHash,proto3" json:"describe_hash,omitempty"`
}

func (x *Base) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Base) GetSyncAt() int64 {
	if x != nil {
		return x.SyncAt
	}
	return 0
}

func (x *Base) GetSecretId() string {
	if x != nil {
		return x.SecretId
	}
	return ""
}

func (x *Base) GetVendor() Vendor {
	if x != nil {
		return x.Vendor
	}
	return Vendor_NULL
}

func (x *Base) GetResourceType() Type {
	if x != nil {
		return x.ResourceType
	}
	return Type_UNSUPORT
}

func (x *Base) GetRegion() string {
	if x != nil {
		return x.Region
	}
	return ""
}

func (x *Base) GetZone() string {
	if x != nil {
		return x.Zone
	}
	return ""
}

func (x *Base) GetCreateAt() int64 {
	if x != nil {
		return x.CreateAt
	}
	return 0
}

func (x *Base) GetInstanceId() string {
	if x != nil {
		return x.InstanceId
	}
	return ""
}

func (x *Base) GetResourceHash() string {
	if x != nil {
		return x.ResourceHash
	}
	return ""
}

func (x *Base) GetDescribeHash() string {
	if x != nil {
		return x.DescribeHash
	}
	return ""
}

// Information 旧版资源描述信息
type Information struct {
	ExpireAt    int64             `protobuf:"varint,1,opt,name=expire_at,json=expireAt,proto3" json:"expire_at,omitempty"`
	Category    string            `protobuf:"bytes,2,opt,name=category,proto3" json:"category,omitempty"`
	Type        string            `protobuf:"bytes,3,opt,name=type,proto3" json:"type,omitempty"`
	Name        string            `protobuf:"bytes,4,opt,name=name,proto3" json:"name,omitempty"`
	Description string            `protobuf:"bytes,5,opt,name=description,proto3" json:"description,omitempty"`
	Status      string            `protobuf:"bytes,6,opt,name=status,proto3" json:"status,omitempty"`
	Tags        map[string]string `protobuf:"bytes,7,rep,name=tags,proto3" json:"tags,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	UpdateAt    int64             `protobuf:"varint,8,opt,name=update_at,json=updateAt,proto3" json:"update_at,omitempty"`
	SyncAccount string            `protobuf:"bytes,9,opt,name=sync_account,json=syncAccount,proto3" json:"sync_account,omitempty"`
	PublicIp    []string          `protobuf:"bytes,10,rep,name=public_ip,json=publicIp,proto3" json:"public_ip,omitempty"`
	PrivateIp   []string          `protobuf:"bytes,11,rep,name=private_ip,json=privateIp,proto3" json:"private_ip,omitempty"`
	PayType     string            `protobuf:"bytes,12,opt,name=pay_type,json=payType,proto3" json:"pay_type,omitempty"`
}

func (x *Information) GetExpireAt() int64 {
	if x != nil {
		return x.ExpireAt
	}
	return 0
}

func (x *Information) GetCategory() string {
	if x != nil {
		return x.Category
	}
	return ""
}

func (x *Information) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *Information) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Information) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

func (x *Information) GetStatus() string {
	if x != nil {
		return x.Status
	}
	return ""
}

func (x *Information) GetTags() map[string]string {
	if x != nil {
		return x.Tags
	}
	return nil
}

func (x *Information) GetUpdateAt() int64 {
	if x != nil {
		return x.UpdateAt
	}
	return 0
}

func (x *Information) GetSyncAccount() string {
	if x != nil {
		return x.SyncAccount
	}
	return ""
}

func (x *Information) GetPublicIp() []string {
	if x != nil {
		return x.PublicIp
	}
	return nil
}

func (x *Information) GetPrivateIp() []string {
	if x != nil {
		return x.PrivateIp
	}
	return nil
}

func (x *Information) GetPayType() string {
	if x != nil {
		return x.PayType
	}
	return ""
}

func (x *Information) PublicIPToString() string {
	if x == nil {
		return ""
	}
	return joinStrings(x.PublicIp)
}

func (x *Information) PrivateIPToString() string {
	if x == nil {
		return ""
	}
	return joinStrings(x.PrivateIp)
}

func (x *Information) LoadPublicIPString(s string) {
	if s != "" {
		x.PublicIp = strings.Split(s, ",")
	}
}

func (x *Information) LoadPrivateIPString(s string) {
	if s != "" {
		x.PrivateIp = strings.Split(s, ",")
	}
}

func (x *Information) Hash() string {
	return utils.Hash(x)
}

func joinStrings(items []string) string {
	return strings.Join(items, ",")
}
