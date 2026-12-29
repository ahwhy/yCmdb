package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/eip"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeEIP(e *eip.EIP) error {
	if e == nil {
		return fmt.Errorf("eip is nil")
	}
	if e.Resource == nil {
		e.Resource = resource.NewDefaultResource(resource.TYPE_EIP)
	}
	if e.Resource.Meta == nil {
		e.Resource.Meta = &resource.Meta{}
	}
	if e.Resource.Spec == nil {
		e.Resource.Spec = &resource.Spec{}
	}
	if e.Resource.Cost == nil {
		e.Resource.Cost = &resource.Cost{}
	}
	if e.Resource.Status == nil {
		e.Resource.Status = &resource.Status{}
	}
	if e.Describe == nil {
		e.Describe = &eip.Describe{}
	}
	if e.Resource.Meta.Id == "" {
		e.Resource.Meta.Id = xid.New().String()
	}
	e.Resource.Spec.ResourceType = resource.TYPE_EIP
	return nil
}

func loadEIPRecord(db *gorm.DB, id string) (*EIPDescribe, error) {
	var rec EIPDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load eip describe error, %s", err)
	}
	return &rec, nil
}

func loadEIPRecords(db *gorm.DB, ids []string) (map[string]*EIPDescribe, error) {
	recMap := make(map[string]*EIPDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []EIPDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load eip describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveEIP 保存或更新弹性公网 IP 资源及其描述信息
func (s *service) SaveEIP(ctx context.Context, e *eip.EIP) (*eip.EIP, error) {
	if err := normalizeEIP(e); err != nil {
		return nil, exception.NewBadRequest("validate eip error, %s", err)
	}
	e.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := eipToResource(e)
	rec := eipToDescribeRecord(res.Meta.Id, e.Describe)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save eip describe error, %s", err)
		}
		if e.Resource != nil && e.Resource.Meta != nil {
			e.Resource.Meta.CreateBy = res.Meta.CreateBy
			e.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			e.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save eip error, %s", err)
	}
	store.InvalidateQueryCache()
	return e, nil
}

// QueryEIP 分页查询弹性公网 IP
func (s *service) QueryEIP(ctx context.Context, req *eip.QueryEIPRequest) (*eip.EIPSet, error) {
	if req == nil {
		req = &eip.QueryEIPRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_EIP
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query eip error, %s", err)
	}
	recMap, err := loadEIPRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := eip.NewEIPSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToEIP(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

// DescribeEIP 查询单个弹性公网 IP 详情
func (s *service) DescribeEIP(ctx context.Context, req *eip.DescribeEIPRequest) (*eip.EIP, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("eip id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Id})
	if err != nil {
		return nil, exception.NewInternalServerError("describe eip error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("eip %s not found", req.Id)
	}
	rec, err := loadEIPRecord(db, req.Id)
	if err != nil {
		return nil, err
	}
	return resourceToEIP(resList[0], rec), nil
}

// DeleteEIP 删除弹性公网 IP(资源软删除, 描述信息同步删除)
func (s *service) DeleteEIP(ctx context.Context, req *eip.DeleteEIPRequest) (*eip.EIP, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("eip id required")
	}
	ins, err := s.DescribeEIP(ctx, &eip.DescribeEIPRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&EIPDescribe{}).Error; err != nil {
			return fmt.Errorf("delete eip describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete eip error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
