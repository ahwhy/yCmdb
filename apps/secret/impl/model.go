package impl

import (
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
)

// SecretRecord 对应 secret 表
type SecretRecord struct {
	Id              string `gorm:"column:id;primaryKey"`
	CreateAt        int64  `gorm:"column:create_at"`
	Description     string `gorm:"column:description"`
	Vendor          int32  `gorm:"column:vendor"`
	Address         string `gorm:"column:address"`
	AllowRegions    string `gorm:"column:allow_regions"`
	CrendentialType int32  `gorm:"column:crendential_type"`
	ApiKey          string `gorm:"column:api_key"`
	ApiSecret       string `gorm:"column:api_secret"`
	RequestRate     int32  `gorm:"column:request_rate"`
	Domain          string `gorm:"column:domain"`
	Namespace       string `gorm:"column:namespace"`
}

func (SecretRecord) TableName() string { return "secret" }

func secretToRecord(ins *secret.Secret) *SecretRecord {
	return &SecretRecord{
		Id:              ins.Id,
		CreateAt:        ins.CreateAt,
		Description:     ins.Description,
		Vendor:          int32(resource.LegacyVendorToVendor(ins.Vendor)),
		Address:         ins.Address,
		AllowRegions:    ins.AllowRegionString(),
		CrendentialType: int32(ins.CrendentialType),
		ApiKey:          ins.ApiKey,
		ApiSecret:       ins.ApiSecret,
		RequestRate:     ins.RequestRate,
	}
}

func recordToSecret(rec *SecretRecord) *secret.Secret {
	ins := secret.NewDefaultSecret()
	ins.Id = rec.Id
	ins.CreateAt = rec.CreateAt
	ins.Description = rec.Description
	ins.Vendor = resource.VendorToLegacyVendor(resource.VENDOR(rec.Vendor))
	ins.Address = rec.Address
	ins.LoadAllowRegionFromString(rec.AllowRegions)
	ins.CrendentialType = secret.CrendentialType(rec.CrendentialType)
	ins.ApiKey = rec.ApiKey
	ins.ApiSecret = rec.ApiSecret
	ins.RequestRate = rec.RequestRate
	return ins
}
