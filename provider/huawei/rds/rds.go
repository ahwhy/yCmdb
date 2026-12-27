package rds

import (
	"bytes"
	"encoding/json"
	"strconv"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"

	hw_rds "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/model"
)

func NewEcsOperater(client *hw_rds.RdsClient) *RdsOperater {
	return &RdsOperater{
		client: client,
		log:    zap.L().Named("Huawei Rds"),
	}
}

type RdsOperater struct {
	client *hw_rds.RdsClient
	log    logger.Logger
}

func (o *RdsOperater) transferSet(list *[]model.InstanceResponse) *rds.RDSSet {
	set := rds.NewRDSSet()
	items := *list
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

func (o *RdsOperater) transferOne(ins model.InstanceResponse) *rds.RDS {
	r := rds.NewDefaultRDS()
	res := r.Resource
	res.Meta.Id = ins.Id
	res.Meta.CreateAt = o.parseTime(ins.Created)

	res.Spec.Vendor = resource.VENDOR_HUAWEI
	res.Spec.Region = ins.Region
	res.Spec.Name = ins.Name
	res.Spec.Description = utils.PtrStrV(ins.Alias)
	res.Spec.Category = ins.FlavorRef
	res.Spec.ExpireAt = o.parseTime(utils.PtrStrV(ins.ExpirationTime))
	res.Spec.Tags = resource.TagsFromMap(o.transferTags(ins.Tags))

	chargeMode := o.getEnumValue(ins.ChargeInfo.ChargeMode)
	res.Cost.PayMode = resource.PayModeFromString(chargeMode)
	res.Cost.PayModeDetail = chargeMode

	res.Status.Phase = ins.Status
	res.Status.PrivateAddress = ins.PrivateIps
	res.Status.PublicAddress = ins.PublicIps

	d := r.Describe
	cpu, _ := strconv.ParseInt(utils.PtrStrV(ins.Cpu), 10, 32)
	mem, _ := strconv.ParseInt(utils.PtrStrV(ins.Mem), 10, 64)

	d.EngineType = o.getEnumValue(ins.Datastore.Type)
	d.EngineVersion = ins.Datastore.Version
	d.Cpu = int32(cpu)
	d.Memory = mem * 1024
	d.TimeZone = ins.TimeZone
	d.MaxIops = utils.PtrInt64(ins.MaxIops)

	d.StorageType = o.getEnumValue(ins.Volume.Type)
	d.StorageCapacity = int64(ins.Volume.Size)
	d.Port = int64(ins.Port)

	return r
}

func (o *RdsOperater) transferTags(tags []model.TagResponse) map[string]string {
	out := make(map[string]string, len(tags))
	for i := range tags {
		if tags[i].Key == "" {
			continue
		}
		out[tags[i].Key] = tags[i].Value
	}
	return out
}

func (o *RdsOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}

func (o *RdsOperater) getEnumValue(m json.Marshaler) string {
	vb, err := m.MarshalJSON()
	if err != nil {
		o.log.Errorf("marshal enum error, %s", err)
		return ""
	}

	new := []byte{}
	new = bytes.ReplaceAll(vb, []byte("\""), []byte(""))
	new = bytes.ReplaceAll(new, []byte("\n"), []byte(""))
	return string(new)
}
