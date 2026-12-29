package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/types/ftime"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func normalizeHost(h *host.Host) error {
	if h == nil {
		return fmt.Errorf("host is nil")
	}
	if h.Resource == nil {
		h.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	if h.Resource.Meta == nil {
		h.Resource.Meta = &resource.Meta{}
	}
	if h.Resource.Spec == nil {
		h.Resource.Spec = &resource.Spec{}
	}
	if h.Resource.Cost == nil {
		h.Resource.Cost = &resource.Cost{}
	}
	if h.Resource.Status == nil {
		h.Resource.Status = &resource.Status{}
	}
	if h.Describe == nil {
		h.Describe = &host.Describe{}
	}
	if h.Resource.Meta.Id == "" {
		h.Resource.Meta.Id = xid.New().String()
	}
	h.Resource.Spec.ResourceType = resource.TYPE_HOST
	return nil
}

func saveHostTx(tx *gorm.DB, h *host.Host) error {
	res := hostToResource(h)
	if err := store.SaveResource(tx, res); err != nil {
		return err
	}
	rec := hostToDescribeRecord(res.Meta.Id, h.Describe)
	if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(rec).Error; err != nil {
		return fmt.Errorf("save host describe error, %s", err)
	}
	// 把存储层写入的审计字段同步回领域对象
	if h.Resource != nil && h.Resource.Meta != nil {
		h.Resource.Meta.CreateBy = res.Meta.CreateBy
		h.Resource.Meta.UpdateAt = res.Meta.UpdateAt
		h.Resource.Meta.UpdateBy = res.Meta.UpdateBy
	}
	return nil
}

func loadHostRecord(db *gorm.DB, id string) (*HostDescribe, error) {
	var rec HostDescribe
	err := db.Where("resource_id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, exception.NewInternalServerError("load host describe error, %s", err)
	}
	return &rec, nil
}

func loadHostRecords(db *gorm.DB, ids []string) (map[string]*HostDescribe, error) {
	recMap := make(map[string]*HostDescribe, len(ids))
	if len(ids) == 0 {
		return recMap, nil
	}
	var recs []HostDescribe
	if err := db.Where("resource_id IN ?", ids).Find(&recs).Error; err != nil {
		return nil, exception.NewInternalServerError("load host describes error, %s", err)
	}
	for i := range recs {
		recMap[recs[i].ResourceId] = &recs[i]
	}
	return recMap, nil
}

func (s *service) SaveHost(ctx context.Context, h *host.Host) (*host.Host, error) {
	if err := normalizeHost(h); err != nil {
		return nil, exception.NewBadRequest("validate host error, %s", err)
	}
	h.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return saveHostTx(tx, h)
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save host error, %s", err)
	}
	// 提交后再次失效, 避免提交前并发读到旧数据并回填缓存
	store.InvalidateQueryCache()
	return h, nil
}

func (s *service) QueryHost(ctx context.Context, req *host.QueryHostRequest) (*host.HostSet, error) {
	if req == nil {
		req = &host.QueryHostRequest{}
	}
	sreq := resource.NewSearchRequest()
	sreq.Keywords = req.Keywords
	sreq.Vendor = req.Vendor
	sreq.WithTags = true
	if req.Page != nil {
		sreq.Page = req.Page
	}
	rt := resource.TYPE_HOST
	sreq.Type = &rt

	db := s.db.WithContext(ctx)
	resSet, err := store.Search(db, sreq)
	if err != nil {
		return nil, exception.NewInternalServerError("query host error, %s", err)
	}

	recMap, err := loadHostRecords(db, resSet.ResourceIds())
	if err != nil {
		return nil, err
	}

	set := host.NewHostSet()
	set.Total = resSet.Total
	for i := range resSet.Items {
		res := resSet.Items[i]
		set.Add(resourceToHost(res, recMap[res.Meta.Id]))
	}
	return set, nil
}

func (s *service) DescribeHost(ctx context.Context, req *host.DescribeHostRequest) (*host.Host, error) {
	if req == nil || req.Value == "" {
		return nil, exception.NewBadRequest("host id required")
	}
	db := s.db.WithContext(ctx)
	resList, err := store.LoadResources(db, []string{req.Value})
	if err != nil {
		return nil, exception.NewInternalServerError("describe host error, %s", err)
	}
	if len(resList) == 0 {
		return nil, exception.NewNotFound("host %s not found", req.Value)
	}
	rec, err := loadHostRecord(db, req.Value)
	if err != nil {
		return nil, err
	}
	return resourceToHost(resList[0], rec), nil
}

func (s *service) UpdateHost(ctx context.Context, req *host.UpdateHostRequest) (*host.Host, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("host id required")
	}
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("validate update host error, %s", err)
	}
	if req.UpdateHostData == nil {
		return nil, exception.NewBadRequest("update_host_data required")
	}

	ins, err := s.DescribeHost(ctx, host.NewDescribeHostRequestWithID(req.Id))
	if err != nil {
		return nil, err
	}

	switch req.UpdateMode {
	case host.UpdateMode_PATCH:
		if err := ins.Patch(req.UpdateHostData); err != nil {
			return nil, exception.NewInternalServerError("patch host error, %s", err)
		}
	default:
		ins.Put(req.UpdateHostData)
	}

	if err := normalizeHost(ins); err != nil {
		return nil, exception.NewBadRequest("validate host error, %s", err)
	}
	ins.Resource.Meta.SyncAt = ftime.Now().Timestamp()

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return saveHostTx(tx, ins)
	})
	if err != nil {
		return nil, exception.NewInternalServerError("update host error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}

func (s *service) SaveOrUpdateHost(ctx context.Context, ins *host.Host) (*host.Host, error) {
	if err := normalizeHost(ins); err != nil {
		return nil, exception.NewBadRequest("validate host error, %s", err)
	}

	id := ins.Resource.Meta.Id
	if id != "" {
		exist, err := s.DescribeHost(ctx, host.NewDescribeHostRequestInstanceID(id))
		if err != nil && !exception.IsNotFoundError(err) {
			return nil, err
		}
		if exist != nil {
			// 保持原有资源 Id 一致
			ins.Resource.Meta.Id = exist.Resource.Meta.Id
			// 同步任务未携带创建人时沿用已有创建人
			if ins.Resource.Meta.CreateBy == "" {
				ins.Resource.Meta.CreateBy = exist.Resource.Meta.CreateBy
			}
		}
	}
	return s.SaveHost(ctx, ins)
}

func (s *service) DeleteHost(ctx context.Context, req *host.DeleteHostRequest) (*host.Host, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("host id required")
	}
	ins, err := s.DescribeHost(ctx, host.NewDescribeHostRequestWithID(req.Id))
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", req.Id).Delete(&HostDescribe{}).Error; err != nil {
			return fmt.Errorf("delete host describe error, %s", err)
		}
		return store.DeleteResources(tx, []string{req.Id})
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete host error, %s", err)
	}
	store.InvalidateQueryCache()
	return ins, nil
}
