package impl

import (
	"math"

	"github.com/ahwhy/yCmdb/apps/disk"
	"github.com/ahwhy/yCmdb/apps/resource"

	"google.golang.org/protobuf/proto"
)

// DiskDescribe 对应 resource_disk 表
type DiskDescribe struct {
	ResourceId         string `gorm:"column:resource_id;primaryKey"`
	Type               string `gorm:"column:type"`
	InstanceId         string `gorm:"column:instance_id"`
	Size               uint64 `gorm:"column:size"`
	DetachedTime       int64  `gorm:"column:detached_time"`
	AttachedTime       int64  `gorm:"column:attached_time"`
	Portable           bool   `gorm:"column:portable"`
	Device             string `gorm:"column:device"`
	Encrypted          bool   `gorm:"column:encrypted"`
	EnableAutoSnapshot bool   `gorm:"column:enable_auto_snapshot"`
	DeleteWithInstance bool   `gorm:"column:delete_with_instance"`
}

func (DiskDescribe) TableName() string { return "resource_disk" }

func diskToDescribeRecord(id string, d *disk.Describe) *DiskDescribe {
	if d == nil {
		d = &disk.Describe{}
	}
	return &DiskDescribe{
		ResourceId:         id,
		Type:               d.Type,
		InstanceId:         d.InstanceId,
		Size:               d.Size,
		DetachedTime:       d.DetachedTime,
		AttachedTime:       d.AttachedTime,
		Portable:           d.Portable,
		Device:             d.Device,
		Encrypted:          d.Encrypted,
		EnableAutoSnapshot: d.EnableAutoSnapshot,
		DeleteWithInstance: d.DeleteWithInstance,
	}
}

func describeRecordToDiskDescribe(rec *DiskDescribe) *disk.Describe {
	if rec == nil {
		return &disk.Describe{}
	}
	return &disk.Describe{
		Type:               rec.Type,
		InstanceId:         rec.InstanceId,
		Size:               rec.Size,
		DetachedTime:       rec.DetachedTime,
		AttachedTime:       rec.AttachedTime,
		Portable:           rec.Portable,
		Device:             rec.Device,
		Encrypted:          rec.Encrypted,
		EnableAutoSnapshot: rec.EnableAutoSnapshot,
		DeleteWithInstance: rec.DeleteWithInstance,
	}
}

// diskToResource 把 Disk 领域对象转换为统一 Resource 模型并写入存储
func diskToResource(d *disk.Disk) *resource.Resource {
	if d == nil {
		d = disk.NewDefaultDisk()
	}
	if d.Resource == nil {
		d.Resource = resource.NewDefaultResource(resource.TYPE_DISK)
	}
	res := proto.Clone(d.Resource).(*resource.Resource)
	if res.Meta == nil {
		res.Meta = &resource.Meta{}
	}
	if res.Spec == nil {
		res.Spec = &resource.Spec{}
	}
	if res.Cost == nil {
		res.Cost = &resource.Cost{}
	}
	if res.Status == nil {
		res.Status = &resource.Status{}
	}
	res.Spec.ResourceType = resource.TYPE_DISK
	if d.Describe != nil && d.Describe.Size != 0 && d.Describe.Size <= math.MaxInt32 {
		res.Spec.Storage = int32(d.Describe.Size)
	}
	return res
}

// resourceToDisk 把统一 Resource 模型与 resource_disk 记录组装为 Disk 领域对象
func resourceToDisk(res *resource.Resource, rec *DiskDescribe) *disk.Disk {
	out := &disk.Disk{
		Resource: res,
		Describe: describeRecordToDiskDescribe(rec),
	}
	if out.Resource == nil {
		out.Resource = resource.NewDefaultResource(resource.TYPE_DISK)
	}
	if rec == nil && out.Resource.Spec != nil {
		out.Describe.Size = uint64(out.Resource.Spec.Storage)
	}
	return out
}
