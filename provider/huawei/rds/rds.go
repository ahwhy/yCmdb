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
	h := rds.NewDefaultRDS()
	b := h.Base
	b.Vendor = resource.Vendor_HUAWEI
	b.Region = ins.Region
	b.CreateAt = o.parseTime(ins.Created)
	b.InstanceId = ins.Id

	i := h.Information
	i.ExpireAt = o.parseTime(utils.PtrStrV(ins.ExpirationTime))
	i.Category = ins.Type
	i.Name = ins.Name
	i.Description = utils.PtrStrV(ins.Alias)
	i.Status = ins.Status
	i.Tags = o.transferTags(ins.Tags)
	i.PrivateIp, i.PublicIp = ins.PrivateIps, ins.PublicIps
	i.PayType = o.getEnumValue(ins.ChargeInfo.ChargeMode)
	i.Category = ins.FlavorRef

	d := h.Describe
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

	return h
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
