package impl

import (
	"encoding/json"
	"strings"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
)

// RDSDescribe 对应 resource_rds 表
type RDSDescribe struct {
	ResourceId         string `gorm:"column:resource_id;primaryKey"`
	EngineType         string `gorm:"column:engine_type"`
	EngineVersion      string `gorm:"column:engine_version"`
	InstanceClass      string `gorm:"column:instance_class"`
	ClassType          string `gorm:"column:class_type"`
	ExportType         string `gorm:"column:export_type"`
	NetworkType        string `gorm:"column:network_type"`
	Type               string `gorm:"column:type"`
	Cpu                int64  `gorm:"column:cpu"`
	Memory             int64  `gorm:"column:memory"`
	DbMaxQuantity      int64  `gorm:"column:db_max_quantity"`
	AccountMaxQuantity int64  `gorm:"column:account_max_quantity"`
	MaxConnections     int64  `gorm:"column:max_connections"`
	MaxIops            int64  `gorm:"column:max_iops"`
	Collation          string `gorm:"column:collation"`
	TimeZone           string `gorm:"column:time_zone"`
	StorageCapacity    int64  `gorm:"column:storage_capacity"`
	StorageType        string `gorm:"column:storage_type"`
	SecurityIpMode     string `gorm:"column:security_ip_mode"`
	SecurityIpList     string `gorm:"column:security_ip_list"`
	ConnectionMode     string `gorm:"column:connection_mode"`
	IpType             string `gorm:"column:ip_type"`
	LockMode           string `gorm:"column:lock_mode"`
	LockReason         string `gorm:"column:lock_reason"`
	DeployMode         string `gorm:"column:deploy_mode"`
	Port               int64  `gorm:"column:port"`
	Extra              string `gorm:"column:extra"`
}

func (RDSDescribe) TableName() string { return "resource_rds" }

func rdsToDescribeRecord(id string, d *rds.Describe) *RDSDescribe {
	if d == nil {
		d = &rds.Describe{}
	}
	extra := ""
	if len(d.Extra) > 0 {
		if b, err := json.Marshal(d.Extra); err == nil {
			extra = string(b)
		}
	}
	return &RDSDescribe{
		ResourceId:         id,
		EngineType:         d.EngineType,
		EngineVersion:      d.EngineVersion,
		InstanceClass:      d.InstanceClass,
		ClassType:          d.ClassType,
		ExportType:         d.ExportType,
		NetworkType:        d.NetworkType,
		Type:               d.Type,
		Cpu:                int64(d.Cpu),
		Memory:             d.Memory,
		DbMaxQuantity:      d.DbMaxQuantity,
		AccountMaxQuantity: d.AccountMaxQuantity,
		MaxConnections:     d.MaxConnections,
		MaxIops:            d.MaxIops,
		Collation:          d.Collation,
		TimeZone:           d.TimeZone,
		StorageCapacity:    d.StorageCapacity,
		StorageType:        d.StorageType,
		SecurityIpMode:     d.SecurityIpMode,
		SecurityIpList:     strings.Join(d.SecurityIpList, ","),
		ConnectionMode:     d.ConnectionMode,
		IpType:             d.IpType,
		LockMode:           d.LockMode,
		LockReason:         d.LockReason,
		DeployMode:         d.DeployMode,
		Port:               d.Port,
		Extra:              extra,
	}
}

func describeRecordToRDSDescribe(rec *RDSDescribe) *rds.Describe {
	if rec == nil {
		return &rds.Describe{}
	}
	d := &rds.Describe{
		EngineType:         rec.EngineType,
		EngineVersion:      rec.EngineVersion,
		InstanceClass:      rec.InstanceClass,
		ClassType:          rec.ClassType,
		ExportType:         rec.ExportType,
		NetworkType:        rec.NetworkType,
		Type:               rec.Type,
		Cpu:                int32(rec.Cpu),
		Memory:             rec.Memory,
		DbMaxQuantity:      rec.DbMaxQuantity,
		AccountMaxQuantity: rec.AccountMaxQuantity,
		MaxConnections:     rec.MaxConnections,
		MaxIops:            rec.MaxIops,
		Collation:          rec.Collation,
		TimeZone:           rec.TimeZone,
		StorageCapacity:    rec.StorageCapacity,
		StorageType:        rec.StorageType,
		SecurityIpMode:     rec.SecurityIpMode,
		ConnectionMode:     rec.ConnectionMode,
		IpType:             rec.IpType,
		LockMode:           rec.LockMode,
		LockReason:         rec.LockReason,
		DeployMode:         rec.DeployMode,
		Port:               rec.Port,
	}
	if rec.SecurityIpList != "" {
		d.SecurityIpList = strings.Split(rec.SecurityIpList, ",")
	}
	if rec.Extra != "" {
		_ = json.Unmarshal([]byte(rec.Extra), &d.Extra)
	}
	return d
}

// rdsToResource 旧版 RDS 模型转换为新版 Resource 模型
func rdsToResource(r *rds.RDS) *resource.Resource {
	if r.Base == nil {
		r.Base = &resource.Base{}
	}
	if r.Information == nil {
		r.Information = &resource.Information{}
	}
	if r.Describe == nil {
		r.Describe = &rds.Describe{}
	}

	res := resource.LegacyToResource(r.Base, r.Information)
	res.Spec.ResourceType = resource.TYPE_RDS

	d := r.Describe
	res.Spec.Cpu = d.Cpu
	res.Spec.Memory = int32(d.Memory)
	res.Spec.Storage = int32(d.StorageCapacity)

	return res
}

// resourceToRDS 新版 Resource + resource_rds 记录 转换为旧版 RDS 模型
func resourceToRDS(res *resource.Resource, rec *RDSDescribe) *rds.RDS {
	base, info := resource.ResourceToLegacy(res)
	base.ResourceType = resource.Type_RDS

	out := &rds.RDS{
		Base:        base,
		Information: info,
		Describe:    describeRecordToRDSDescribe(rec),
	}
	if rec == nil && res != nil && res.Spec != nil {
		out.Describe.Cpu = res.Spec.Cpu
		out.Describe.Memory = int64(res.Spec.Memory)
		out.Describe.StorageCapacity = int64(res.Spec.Storage)
	}
	return out
}
