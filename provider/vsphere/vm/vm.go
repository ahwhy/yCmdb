package vm

import (
	"time"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
)

func NewVmOperater(client *vim25.Client) *VMOperater {
	return &VMOperater{
		client:  client,
		finder:  find.NewFinder(client, false),
		log:     zap.L().Named("Vsphere VM"),
		Timeout: time.Second * 60,
	}
}

type VMOperater struct {
	client  *vim25.Client
	log     logger.Logger
	finder  *find.Finder
	Timeout time.Duration
}

func (o *VMOperater) transferOne(ins *mo.VirtualMachine, dcName string) *host.Host {
	h := host.NewDefaultHost()
	res := h.Resource
	res.Meta.Id = ins.Config.Uuid
	res.Meta.CreateAt = ins.Config.CreateDate.UnixNano() / 1000000

	res.Spec.Vendor = resource.VENDOR_VSPHERE
	res.Spec.Region = o.client.URL().Host
	res.Spec.Zone = dcName
	res.Spec.Name = ins.Name

	res.Status.Phase = string(ins.Summary.Runtime.PowerState)
	res.Status.PrivateAddress = []string{ins.Guest.IpAddress}

	h.Describe.Cpu = int64(ins.Config.Hardware.NumCPU)
	h.Describe.Memory = int64(ins.Config.Hardware.MemoryMB)
	h.Describe.OsType = ins.Guest.GuestFamily
	h.Describe.OsName = ins.Guest.GuestFullName
	h.Describe.SerialNumber = ins.Config.Uuid

	return h
}
