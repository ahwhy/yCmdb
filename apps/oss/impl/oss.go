package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/oss"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeOSS(o *oss.OSS) error {
	if o == nil {
		return fmt.Errorf("oss is nil")
	}
	if o.Resource == nil {
		o.Resource = resource.NewDefaultResource(resource.TYPE_BUCKET)
	}
	if o.Resource.Meta == nil {
		o.Resource.Meta = &resource.Meta{}
	}
	if o.Resource.Spec == nil {
		o.Resource.Spec = &resource.Spec{}
	}
	if o.Resource.Cost == nil {
		o.Resource.Cost = &resource.Cost{}
	}
	if o.Resource.Status == nil {
		o.Resource.Status = &resource.Status{}
	}
	if o.Describe == nil {
		o.Describe = &oss.Describe{}
	}
	if o.Resource.Meta.Id == "" {
		o.Resource.Meta.Id = xid.New().String()
	}
	o.Resource.Spec.ResourceType = resource.TYPE_BUCKET
	return nil
}

func loadOSSRecord(db *gorm.DB, id string) (*OSSDescribe, error) {
	var rec OSSDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load oss describe error, %s", err)
	}
	return &rec, nil
}

func loadOSSRecords(db *gorm.DB, ids []string) (map[string]*OSSDescribe, error) {
	recMap := make(map[string]*OSSDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []OSSDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load oss describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveOSS 保存或更新 OSS Bucket 资源及其描述信息
func (s *service) SaveOSS(ctx context.Context, o *oss.OSS) (*oss.OSS, error) {
	if err := normalizeOSS(o); err != nil {
		return nil, exception.NewBadRequest("validate oss error, %s", err)
	}
	o.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := ossToResource(o)
	rec := ossToDescribeRecord(res.Meta.Id, o.Describe)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save oss describe error, %s", err)
		}
		if o.Resource != nil && o.Resource.Meta != nil {
			o.Resource.Meta.CreateBy = res.Meta.CreateBy
			o.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			o.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save oss error, %s", err)
	}
	store.InvalidateQueryCache()
	return o, nil
}

// QueryOSS 分页查询 OSS Bucket
func (s *service) QueryOSS(ctx context.Context, req *oss.QueryOSSRequest) (*oss.OSSSet, error) {
	if req == nil {
		req = &oss.QueryOSSRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_BUCKET
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query oss error, %s", err)
	}
	recMap, err := loadOSSRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := oss.NewOSSSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToOSS(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

// DescribeOSS 查询单个 OSS Bucket 详情
func (s *service) DescribeOSS(ctx context.Context, req *oss.DescribeOSSRequest) (*oss.OSS, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("oss id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Id})
	if err != nil {
		return nil, exception.NewInternalServerError("describe oss error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("oss %s not found", req.Id)
	}
	rec, err := loadOSSRecord(db, req.Id)
	if err != nil {
		return nil, err
	}
	return resourceToOSS(resList[0], rec), nil
}

// DeleteOSS 删除 OSS Bucket(资源软删除, 描述信息同步删除)
func (s *service) DeleteOSS(ctx context.Context, req *oss.DeleteOSSRequest) (*oss.OSS, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("oss id required")
	}
	ins, err := s.DescribeOSS(ctx, &oss.DescribeOSSRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&OSSDescribe{}).Error; err != nil {
			return fmt.Errorf("delete oss describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete oss error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
