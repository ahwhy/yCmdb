package ecs

import (
	"strconv"
	"strings"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	ecs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

func NewEcsOperater(client *ecs.EcsClient) *EcsOperater {
	return &EcsOperater{
		client: client,
		log:    zap.L().Named("Huawei ECS"),
	}
}

type EcsOperater struct {
	client *ecs.EcsClient
	log    logger.Logger
}

func (o *EcsOperater) transferSet(list *[]model.ServerDetail) *host.HostSet {
	set := host.NewHostSet()
	items := *list
	for i := range items {
		set.Add(o.transferOne(items[i]))
	}

	return set
}

func (o *EcsOperater) transferOne(ins model.ServerDetail) *host.Host {
	h := host.NewDefaultHost()
	res := h.Resource
	res.Meta.Id = ins.Id
	res.Meta.CreateAt = o.parseTime(ins.Created)

	res.Spec.Vendor = resource.VENDOR_HUAWEI
	res.Spec.Zone = ins.OSEXTAZavailabilityZone
	res.Spec.Name = ins.Name
	res.Spec.Description = utils.PtrStrV(ins.Description)
	res.Spec.Category = ins.Flavor.Name
	res.Spec.ExpireAt = o.parseTime(ins.AutoTerminateTime)
	res.Spec.Tags = resource.TagsFromMap(o.transferTags(ins.Tags))

	chargingMode := ins.Metadata["charging_mode"]
	res.Cost.PayMode = resource.PayModeFromString(chargingMode)
	res.Cost.PayModeDetail = chargingMode

	res.Status.Phase = ins.Status
	res.Status.PrivateAddress, res.Status.PublicAddress = o.parseIp(ins.Addresses)

	h.Describe.SerialNumber = ins.Id
	h.Describe.Cpu, _ = strconv.ParseInt(ins.Flavor.Vcpus, 10, 64)
	h.Describe.Memory, _ = strconv.ParseInt(ins.Flavor.Ram, 10, 64)
	h.Describe.OsType = ins.Metadata["os_type"]
	h.Describe.OsName = ins.Metadata["image_name"]
	h.Describe.ImageId = ins.Image.Id
	h.Describe.KeyPairName = []string{ins.KeyName}

	return h
}

func (o *EcsOperater) transferTags(tags *[]string) map[string]string {
	out := map[string]string{}
	if tags == nil {
		return out
	}
	for _, item := range *tags {
		k, v, ok := strings.Cut(item, "=")
		if !ok || k == "" {
			continue
		}
		out[k] = v
	}
	return out
}

func (o *EcsOperater) parseTime(t string) int64 {
	ts := utils.ParseTime(t)
	if ts == 0 && t != "" {
		o.log.Warnf("parse time %s failed", t)
	}
	return ts
}

func (o *EcsOperater) parseIp(address map[string][]model.ServerAddress) (privateIps []string, publicIps []string) {
	for _, addrs := range address {
		for i := range addrs {
			switch *addrs[i].OSEXTIPStype {
			case model.GetServerAddressOSEXTIPStypeEnum().FIXED:
				privateIps = append(privateIps, addrs[i].Addr)
			case model.GetServerAddressOSEXTIPStypeEnum().FLOATING:
				publicIps = append(publicIps, addrs[i].Addr)
			}
		}
	}

	return
}
