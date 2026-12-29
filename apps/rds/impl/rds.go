package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeRDS(r *rds.RDS) error {
	if r == nil {
		return fmt.Errorf("rds is nil")
	}
	if r.Resource == nil {
		r.Resource = resource.NewDefaultResource(resource.TYPE_RDS)
	}
	if r.Resource.Meta == nil {
		r.Resource.Meta = &resource.Meta{}
	}
	if r.Resource.Spec == nil {
		r.Resource.Spec = &resource.Spec{}
	}
	if r.Resource.Cost == nil {
		r.Resource.Cost = &resource.Cost{}
	}
	if r.Resource.Status == nil {
		r.Resource.Status = &resource.Status{}
	}
	if r.Describe == nil {
		r.Describe = &rds.Describe{}
	}
	if r.Resource.Meta.Id == "" {
		r.Resource.Meta.Id = xid.New().String()
	}
	r.Resource.Spec.ResourceType = resource.TYPE_RDS
	return nil
}

func loadRDSRecord(db *gorm.DB, id string) (*RDSDescribe, error) {
	var rec RDSDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load rds describe error, %s", err)
	}
	return &rec, nil
}

func loadRDSRecords(db *gorm.DB, ids []string) (map[string]*RDSDescribe, error) {
	recMap := make(map[string]*RDSDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []RDSDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load rds describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

// SaveRDS 保存或更新 RDS 资源及其描述信息
func (s *service) SaveRDS(ctx context.Context, r *rds.RDS) (*rds.RDS, error) {
	if err := normalizeRDS(r); err != nil {
		return nil, exception.NewBadRequest("validate rds error, %s", err)
	}
	r.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	res := rdsToResource(r)
	rec := rdsToDescribeRecord(res.Meta.Id, r.Describe)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := store.SaveResource(tx, res); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
			return fmt.Errorf("save rds describe error, %s", err)
		}
		// 把存储层写入的审计字段同步回领域对象
		if r.Resource != nil && r.Resource.Meta != nil {
			r.Resource.Meta.CreateBy = res.Meta.CreateBy
			r.Resource.Meta.UpdateAt = res.Meta.UpdateAt
			r.Resource.Meta.UpdateBy = res.Meta.UpdateBy
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save rds error, %s", err)
	}
	// 提交后再次失效, 避免提交前并发读到旧数据并回填缓存
	store.InvalidateQueryCache()
	return r, nil
}

// QueryRDS 分页查询 RDS 资源
func (s *service) QueryRDS(ctx context.Context, req *rds.QueryRDSRequest) (*rds.RDSSet, error) {
	if req == nil {
		req = &rds.QueryRDSRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_RDS
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query rds error, %s", err)
	}
	recMap, err := loadRDSRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := rds.NewRDSSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToRDS(res, recMap[res.Meta.Id]))
	}
	return set, nil
}
