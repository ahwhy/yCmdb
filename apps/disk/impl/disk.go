package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/disk"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeDisk(d *disk.Disk) error {
	if d == nil {
		return fmt.Errorf("disk is nil")
	}
	if d.Resource == nil {
		d.Resource = resource.NewDefaultResource(resource.TYPE_DISK)
	}
	if d.Resource.Meta == nil {
		d.Resource.Meta = &resource.Meta{}
	}
	if d.Resource.Spec == nil {
		d.Resource.Spec = &resource.Spec{}
	}
	if d.Resource.Cost == nil {
		d.Resource.Cost = &resource.Cost{}
	}
	if d.Resource.Status == nil {
		d.Resource.Status = &resource.Status{}
	}
	if d.Describe == nil {
		d.Describe = &disk.Describe{}
	}
	if d.Resource.Meta.Id == "" {
		d.Resource.Meta.Id = xid.New().String()
	}
	d.Resource.Spec.ResourceType = resource.TYPE_DISK
	return nil
}

func loadDiskRecord(db *gorm.DB, id string) (*DiskDescribe, error) {
	var rec DiskDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load disk describe error, %s", err)
	}
	return &rec, nil
}

func loadDiskRecords(db *gorm.DB, ids []string) (map[string]*DiskDescribe, error) {
	recMap := make(map[string]*DiskDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []DiskDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load disk describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveDisk 保存或更新云盘资源及其描述信息
func (s *service) SaveDisk(ctx context.Context, d *disk.Disk) (*disk.Disk, error) {
	if err := normalizeDisk(d); err != nil {
		return nil, exception.NewBadRequest("validate disk error, %s", err)
	}
	d.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := diskToResource(d)
	rec := diskToDescribeRecord(res.Meta.Id, d.Describe)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save disk describe error, %s", err)
		}
		if d.Resource != nil && d.Resource.Meta != nil {
			d.Resource.Meta.CreateBy = res.Meta.CreateBy
			d.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			d.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save disk error, %s", err)
	}
	store.InvalidateQueryCache()
	return d, nil
}

// QueryDisk 分页查询云盘资源
func (s *service) QueryDisk(ctx context.Context, req *disk.QueryDiskRequest) (*disk.DiskSet, error) {
	if req == nil {
		req = &disk.QueryDiskRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_DISK
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query disk error, %s", err)
	}
	recMap, err := loadDiskRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := disk.NewDiskSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToDisk(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

// DescribeDisk 查询单个云盘详情
func (s *service) DescribeDisk(ctx context.Context, req *disk.DescribeDiskRequest) (*disk.Disk, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("disk id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Id})
	if err != nil {
		return nil, exception.NewInternalServerError("describe disk error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("disk %s not found", req.Id)
	}
	rec, err := loadDiskRecord(db, req.Id)
	if err != nil {
		return nil, err
	}
	return resourceToDisk(resList[0], rec), nil
}

// DeleteDisk 删除云盘(资源软删除, 描述信息同步删除)
func (s *service) DeleteDisk(ctx context.Context, req *disk.DeleteDiskRequest) (*disk.Disk, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("disk id required")
	}
	ins, err := s.DescribeDisk(ctx, &disk.DescribeDiskRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&DiskDescribe{}).Error; err != nil {
			return fmt.Errorf("delete disk describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete disk error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
