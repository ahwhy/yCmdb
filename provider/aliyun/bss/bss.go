package bss

import (
	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/bssopenapi"
)

func NewBssOperater(client *bssopenapi.Client) *BssOperater {
	return &BssOperater{
		client: client,
		log:    zap.L().Named("ALI BSS"),
	}
}

type BssOperater struct {
	client *bssopenapi.Client
	log    logger.Logger
}

func (o *BssOperater) transferSet(list bssopenapi.DataInQueryInstanceBill) *bill.BillSet {
	set := bill.NewBillSet()
	items := list.Items.Item
	for i := range items {
		ins := o.transferOne(items[i])
		ins.Vendor = resource.VENDOR_ALIYUN
		ins.Month = list.BillingCycle
		set.Add(ins)
	}

	return set
}

func (o *BssOperater) transferOne(ins bssopenapi.Item) *bill.Bill {
	b := bill.NewDefaultBill()
	b.OwnerId = ins.OwnerID
	b.OwnerName = ins.OwnerName
	b.ProductType = ins.ProductType
	b.ProductCode = ins.ProductCode
	b.ProductDetail = ins.ProductDetail
	b.PayMode = resource.PAY_MODE_NULL
	b.PayModeDetail = ins.BillingType
	b.OrderId = ins.SubOrderId
	b.InstanceId = ins.InstanceID
	b.InstanceName = ins.NickName
	b.Extra = map[string]string{
		"public_ip":  ins.InternetIP,
		"private_ip": ins.IntranetIP,
	}
	b.InstanceConfig = ins.InstanceConfig
	b.RegionCode = ins.RegionNo
	b.RegionName = ins.Region

	b.Cost.SalePrice = ins.PretaxGrossAmount
	b.Cost.SaveCost = ins.InvoiceDiscount
	b.Cost.RealCost = ins.PretaxAmount
	b.Cost.StoredcardPay = ins.DeductedByPrepaidCard
	b.Cost.VoucherPay = ins.DeductedByCashCoupons
	b.Cost.CashPay = ins.PaymentAmount
	b.Cost.OutstandingAmount = ins.OutstandingAmount

	return b
}
