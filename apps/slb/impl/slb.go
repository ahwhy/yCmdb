package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/apps/slb"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeSLB(s *slb.SLB) error {
	if s == nil {
		return fmt.Errorf("slb is nil")
	}
	if s.Resource == nil {
		s.Resource = resource.NewDefaultResource(resource.TYPE_LB)
	}
	if s.Resource.Meta == nil {
		s.Resource.Meta = &resource.Meta{}
	}
	if s.Resource.Spec == nil {
		s.Resource.Spec = &resource.Spec{}
	}
	if s.Resource.Cost == nil {
		s.Resource.Cost = &resource.Cost{}
	}
	if s.Resource.Status == nil {
		s.Resource.Status = &resource.Status{}
	}
	if s.Describe == nil {
		s.Describe = &slb.Describe{}
	}
	if s.Resource.Meta.Id == "" {
		s.Resource.Meta.Id = xid.New().String()
	}
	s.Resource.Spec.ResourceType = resource.TYPE_LB
	return nil
}

func loadSLBRecord(db *gorm.DB, id string) (*SLBDescribe, error) {
	var rec SLBDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load slb describe error, %s", err)
	}
	return &rec, nil
}

func loadSLBRecords(db *gorm.DB, ids []string) (map[string]*SLBDescribe, error) {
	recMap := make(map[string]*SLBDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []SLBDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load slb describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveSLB 保存或更新负载均衡资源及其描述信息
func (s *service) SaveSLB(ctx context.Context, ins *slb.SLB) (*slb.SLB, error) {
	if err := normalizeSLB(ins); err != nil {
		return nil, exception.NewBadRequest("validate slb error, %s", err)
	}
	ins.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := slbToResource(ins)
	rec := slbToDescribeRecord(res.Meta.Id, ins.Describe)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save slb describe error, %s", err)
		}
		if ins.Resource != nil && ins.Resource.Meta != nil {
			ins.Resource.Meta.CreateBy = res.Meta.CreateBy
			ins.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			ins.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save slb error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}

// QuerySLB 分页查询负载均衡资源
func (s *service) QuerySLB(ctx context.Context, req *slb.QuerySLBRequest) (*slb.SLBSet, error) {
	if req == nil {
		req = &slb.QuerySLBRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_LB
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query slb error, %s", err)
	}
	recMap, err := loadSLBRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := slb.NewSLBSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToSLB(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

// DescribeSLB 查询单个负载均衡详情
func (s *service) DescribeSLB(ctx context.Context, req *slb.DescribeSLBRequest) (*slb.SLB, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("slb id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Id})
	if err != nil {
		return nil, exception.NewInternalServerError("describe slb error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("slb %s not found", req.Id)
	}
	rec, err := loadSLBRecord(db, req.Id)
	if err != nil {
		return nil, err
	}
	return resourceToSLB(resList[0], rec), nil
}

// DeleteSLB 删除负载均衡(资源软删除, 描述信息同步删除)
func (s *service) DeleteSLB(ctx context.Context, req *slb.DeleteSLBRequest) (*slb.SLB, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("slb id required")
	}
	ins, err := s.DescribeSLB(ctx, &slb.DescribeSLBRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&SLBDescribe{}).Error; err != nil {
			return fmt.Errorf("delete slb describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete slb error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
