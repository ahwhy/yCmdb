package impl

import (
	"context"
	"errors"

	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/conf"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/infraboard/mcube/exception"
	"gorm.io/gorm"
)

func (s *service) CreateSecret(ctx context.Context, req *secret.CreateSecretRequest) (*secret.Secret, error) {
	if req == nil {
		return nil, exception.NewBadRequest("create secret request required")
	}
	ins, err := secret.NewSecret(req)
	if err != nil {
		return nil, exception.NewBadRequest("validate create secret error, %s", err)
	}

	// 入库之前先加密，加密失败直接返回，避免明文落库
	if err := ins.EncryptAPISecret(conf.C().App.EncryptKey); err != nil {
		return nil, exception.NewInternalServerError("encrypt api secret error, %s", err)
	}

	if err := s.db.WithContext(ctx).Create(secretToRecord(ins)).Error; err != nil {
		return nil, exception.NewInternalServerError("create secret error, %s", err)
	}
	return ins, nil
}

func (s *service) querySecret(ctx context.Context, req *secret.QuerySecretRequest) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&SecretRecord{})
	if req.Keywords != "" {
		q = q.Where("(description LIKE ? OR api_key = ?)",
			"%"+req.Keywords+"%",
			req.Keywords,
		)
	}
	return q
}

func (s *service) QuerySecret(ctx context.Context, req *secret.QuerySecretRequest) (*secret.SecretSet, error) {
	if req == nil {
		req = secret.NewQuerySecretRequest()
	}
	pageSize := utils.NormalizePageSize(int64(req.PageSize))
	pageNumber := utils.NormalizePageNumber(int64(req.PageNumber))

	var total int64
	if err := s.querySecret(ctx, req).Count(&total).Error; err != nil {
		return nil, exception.NewInternalServerError("count secret error, %s", err)
	}

	var records []SecretRecord
	err := s.querySecret(ctx, req).
		Order("create_at DESC, id DESC").
		Offset(int(utils.PageOffset(pageNumber, pageSize))).
		Limit(int(pageSize)).
		Find(&records).Error
	if err != nil {
		return nil, exception.NewInternalServerError("query secret error, %s", err)
	}

	set := secret.NewSecretSet()
	set.Total = total
	for i := range records {
		ins := recordToSecret(&records[i])
		ins.Desense()
		set.Add(ins)
	}
	return set, nil
}

func (s *service) DescribeSecret(ctx context.Context, req *secret.DescribeSecretRequest) (*secret.Secret, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("secret id required")
	}
	var rec SecretRecord
	err := s.db.WithContext(ctx).Where("id = ?", req.Id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, exception.NewNotFound("secret %s not found", req.Id)
	}
	if err != nil {
		return nil, exception.NewInternalServerError("describe secret error, %s", err)
	}
	return recordToSecret(&rec), nil
}

func (s *service) DeleteSecret(ctx context.Context, req *secret.DeleteSecretRequest) (*secret.Secret, error) {
	if req == nil || req.Id == "" {
		return nil, exception.NewBadRequest("secret id required")
	}
	ins, err := s.DescribeSecret(ctx, secret.NewDescribeSecretRequest(req.Id))
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Where("id = ?", req.Id).Delete(&SecretRecord{}).Error
	if err != nil {
		return nil, exception.NewInternalServerError("delete secret error, %s", err)
	}
	return ins, nil
}
