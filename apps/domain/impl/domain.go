package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeDomain(d *domain.Domain) error {
	if d == nil {
		return fmt.Errorf("domain is nil")
	}
	if d.Resource == nil {
		d.Resource = resource.NewDefaultResource(resource.TYPE_DOMAIN)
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
		d.Describe = &domain.Describe{}
	}
	if d.Records == nil {
		d.Records = &domain.RecordSet{Items: []*domain.Record{}}
	}
	if d.Resource.Meta.Id == "" {
		d.Resource.Meta.Id = xid.New().String()
	}
	d.Resource.Spec.ResourceType = resource.TYPE_DOMAIN
	return nil
}

func loadDomainRecord(db *gorm.DB, id string) (*DomainDescribe, error) {
	var rec DomainDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load domain describe error, %s", err)
	}
	return &rec, nil
}

func loadDomainRecords(db *gorm.DB, ids []string) (map[string]*DomainDescribe, error) {
	recMap := make(map[string]*DomainDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []DomainDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load domain describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveDomain 保存或更新域名资源及其描述与解析记录
func (s *service) SaveDomain(ctx context.Context, d *domain.Domain) (*domain.Domain, error) {
	if err := normalizeDomain(d); err != nil {
		return nil, exception.NewBadRequest("validate domain error, %s", err)
	}
	d.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := domainToResource(d)
	rec := domainToDescribeRecord(res.Meta.Id, d.Describe, d.Records)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save domain describe error, %s", err)
		}
		if d.Resource != nil && d.Resource.Meta != nil {
			d.Resource.Meta.CreateBy = res.Meta.CreateBy
			d.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			d.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save domain error, %s", err)
	}
	store.InvalidateQueryCache()
	return d, nil
}

// QueryDomain 分页查询域名资源
func (s *service) QueryDomain(ctx context.Context, req *domain.QueryDomainRequest) (*domain.DomainSet, error) {
	if req == nil {
		req = &domain.QueryDomainRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_DOMAIN
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query domain error, %s", err)
	}
	recMap, err := loadDomainRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := domain.NewDomainSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToDomain(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

// DescribeDomain 查询单个域名详情
func (s *service) DescribeDomain(ctx context.Context, req *domain.DescribeDomainRequest) (*domain.Domain, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("domain id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Id})
	if err != nil {
		return nil, exception.NewInternalServerError("describe domain error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("domain %s not found", req.Id)
	}
	rec, err := loadDomainRecord(db, req.Id)
	if err != nil {
		return nil, err
	}
	return resourceToDomain(resList[0], rec), nil
}

// DeleteDomain 删除域名(资源软删除, 描述与解析记录同步删除)
func (s *service) DeleteDomain(ctx context.Context, req *domain.DeleteDomainRequest) (*domain.Domain, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("domain id required")
	}
	ins, err := s.DescribeDomain(ctx, &domain.DescribeDomainRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&DomainDescribe{}).Error; err != nil {
			return fmt.Errorf("delete domain describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete domain error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
