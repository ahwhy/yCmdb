package cdb

import (
	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"

	cdb "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdb/v20170320"
)

func NewCDBOperater(client *cdb.Client) *CDBOperater {
	return &CDBOperater{
		client: client,
		log:    zap.L().Named("Tx CDB"),
	}
}

type CDBOperater struct {
	client *cdb.Client
	log    logger.Logger
}

func (o *CDBOperater) transferSet(items []*cdb.InstanceInfo) *rds.RDSSet {
	set := rds.NewRDSSet()
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

func (o *CDBOperater) transferOne(ins *cdb.InstanceInfo) *rds.RDS {
	r := rds.NewDefaultRDS()
	res := r.Resource
	res.Meta.Id = utils.PtrStrV(ins.InstanceId)
	res.Meta.CreateAt = o.parseTime(utils.PtrStrV(ins.CreateTime))

	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = utils.PtrStrV(ins.Region)
	res.Spec.Zone = utils.PtrStrV(ins.Zone)
	res.Spec.Name = utils.PtrStrV(ins.InstanceName)
	res.Spec.Category = utils.PtrStrV(ins.DeviceType)
	res.Spec.ExpireAt = o.parseTime(utils.PtrStrV(ins.DeadlineTime))

	desc := r.Describe
	desc.EngineType = "MySQL"
	desc.EngineVersion = utils.PtrStrV(ins.EngineVersion)

	return r
}

func (o *CDBOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}
