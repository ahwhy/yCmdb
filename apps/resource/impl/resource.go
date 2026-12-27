package impl

import (
	"context"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"github.com/infraboard/mcube/exception"
	"gorm.io/gorm"
)

// Put 更新资源(包含创建)：meta/spec/cost/status/tag 在同一事务内完成
func (s *service) Put(ctx context.Context, res *resource.Resource) (*resource.Resource, error) {
	if res == nil || res.Meta == nil {
		return nil, exception.NewBadRequest("resource meta required")
	}
	if err := res.Validate(); err != nil {
		return nil, exception.NewBadRequest("validate resource error, %s", err)
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return store.SaveResource(tx, res)
	})
	if err != nil {
		return nil, exception.NewInternalServerError("save resource error, %s", err)
	}
	// 提交后再次失效, 避免提交前并发读到旧数据并回填缓存
	store.InvalidateQueryCache()
	return res, nil
}

// Delete 删除资源：meta/spec/cost/status/tag 在同一事务内删除
func (s *service) Delete(ctx context.Context, req *resource.DeleteRequest) (*resource.DeleteResponse, error) {
	if req == nil || len(req.ResourceIds) == 0 {
		return nil, exception.NewBadRequest("resource_ids required")
	}
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("validate delete request error, %s", err)
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return store.DeleteResources(tx, req.ResourceIds)
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete resource error, %s", err)
	}
	store.InvalidateQueryCache()

	resp := &resource.DeleteResponse{
		DeleteRecords: []*resource.DeleteRecord{},
		SuccessCount:  int64(len(req.ResourceIds)),
	}
	for _, id := range req.ResourceIds {
		resp.DeleteRecords = append(resp.DeleteRecords, &resource.DeleteRecord{
			Id:      id,
			Success: true,
		})
	}
	return resp, nil
}

// Search 资源检索
func (s *service) Search(ctx context.Context, req *resource.SearchRequest) (*resource.ResourceSet, error) {
	if req == nil {
		req = resource.NewSearchRequest()
	}
	set, err := store.Search(s.db.WithContext(ctx), req)
	if err != nil {
		return nil, exception.NewInternalServerError(err.Error())
	}
	return set, nil
}
