package rds

import (
	"strconv"
	"strings"

	cmdbRds "github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/rds"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

func NewRdsOperater(client *rds.Client) *RdsOperater {
	return &RdsOperater{
		client: client,
		log:    zap.L().Named("ALI RDS"),
	}
}

type RdsOperater struct {
	client *rds.Client
	log    logger.Logger
}

func (o *RdsOperater) transferSet(items []rds.DBInstanceAttribute) *cmdbRds.RDSSet {
	set := cmdbRds.NewRDSSet()
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

func (o *RdsOperater) transferOne(ins rds.DBInstanceAttribute) *cmdbRds.RDS {
	r := cmdbRds.NewDefaultRDS()
	res := r.Resource
	res.Meta.Id = ins.DBInstanceId
	res.Meta.CreateAt = o.parseTime(ins.CreationTime)

	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = ins.RegionId
	res.Spec.Zone = ins.ZoneId
	res.Spec.Name = ins.DBInstanceDescription
	res.Spec.Description = ins.DBInstanceDescription
	res.Spec.Type = ins.DBInstanceType
	res.Spec.Category = ins.Category
	res.Spec.ExpireAt = o.parseTime(ins.ExpireTime)

	res.Cost.PayMode = resource.PayModeFromString(ins.PayType)
	res.Cost.PayModeDetail = ins.PayType

	res.Status.Phase = ins.DBInstanceStatus

	desc := r.Describe
	desc.EngineType = ins.Engine
	desc.EngineVersion = ins.EngineVersion
	desc.InstanceClass = ins.DBInstanceClass
	desc.ClassType = ins.DBInstanceClass
	desc.ExportType = ins.DBInstanceNetType
	desc.NetworkType = ins.InstanceNetworkType
	desc.Type = ins.DBInstanceType

	cpu, _ := strconv.Atoi(ins.DBInstanceCPU)
	desc.Cpu = int32(cpu)
	desc.Memory = ins.DBInstanceMemory
	desc.DbMaxQuantity = int64(ins.DBMaxQuantity)
	desc.AccountMaxQuantity = int64(ins.AccountMaxQuantity)
	desc.MaxConnections = int64(ins.MaxConnections)
	desc.MaxIops = int64(ins.MaxIOPS)
	desc.Collation = ins.Collation
	desc.TimeZone = ins.TimeZone
	desc.StorageCapacity = int64(ins.DBInstanceStorage)
	desc.StorageType = ins.DBInstanceStorageType
	desc.SecurityIpMode = ins.SecurityIPMode
	desc.SecurityIpList = strings.Split(ins.SecurityIPList, ",")
	desc.ConnectionMode = ins.ConnectionMode
	desc.IpType = ins.IPType
	desc.LockMode = ins.LockMode
	desc.LockReason = ins.LockReason
	port, _ := strconv.Atoi(ins.Port)
	desc.Port = int64(port)

	return r
}

func (o *RdsOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}
