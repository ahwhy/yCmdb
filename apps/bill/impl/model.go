package impl

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"
)

// BillRaw 对应 bill_raw 表 (账单同步的原始明细)
type BillRaw struct {
	Vendor            int32   `gorm:"column:vendor"`
	Year              int     `gorm:"column:year"`
	Month             int     `gorm:"column:month"`
	OwnerId           string  `gorm:"column:owner_id"`
	OwnerName         string  `gorm:"column:owner_name"`
	ProductType       string  `gorm:"column:product_type"`
	ProductCode       string  `gorm:"column:product_code"`
	ProductDetail     string  `gorm:"column:product_detail"`
	PayMode           string  `gorm:"column:pay_mode"`
	OrderId           string  `gorm:"column:order_id"`
	ResourceId        string  `gorm:"column:resource_id"`
	ResourceName      string  `gorm:"column:resource_name"`
	PublicIp          string  `gorm:"column:public_ip"`
	PrivateIp         string  `gorm:"column:private_ip"`
	InstanceConfig    string  `gorm:"column:instance_config"`
	RegionCode        string  `gorm:"column:region_code"`
	RegionName        string  `gorm:"column:region_name"`
	SalePrice         float64 `gorm:"column:sale_price"`
	SaveCost          float64 `gorm:"column:save_cost"`
	RealCost          float64 `gorm:"column:real_cost"`
	CreditPay         float64 `gorm:"column:credit_pay"`
	VoucherPay        float64 `gorm:"column:voucher_pay"`
	CashPay           float64 `gorm:"column:cash_pay"`
	StoredcardPay     float64 `gorm:"column:storedcard_pay"`
	OutstandingAmount float64 `gorm:"column:outstanding_amount"`
	IsMerged          int8    `gorm:"column:is_merged"`
	TaskId            string  `gorm:"column:task_id"`
}

func (BillRaw) TableName() string { return "bill_raw" }

// BillResource 对应 bill_resource 表 (按资源聚合后的月账单)
type BillResource struct {
	Vendor            int32   `gorm:"column:vendor"`
	Year              int     `gorm:"column:year"`
	Month             int     `gorm:"column:month"`
	OwnerId           string  `gorm:"column:owner_id"`
	OwnerName         string  `gorm:"column:owner_name"`
	ProductType       string  `gorm:"column:product_type"`
	ProductCode       string  `gorm:"column:product_code"`
	ProductDetail     string  `gorm:"column:product_detail"`
	PayMode           string  `gorm:"column:pay_mode"`
	OrderId           string  `gorm:"column:order_id"`
	ResourceId        string  `gorm:"column:resource_id"`
	ResourceName      string  `gorm:"column:resource_name"`
	PublicIp          string  `gorm:"column:public_ip"`
	PrivateIp         string  `gorm:"column:private_ip"`
	InstanceConfig    string  `gorm:"column:instance_config"`
	RegionCode        string  `gorm:"column:region_code"`
	RegionName        string  `gorm:"column:region_name"`
	RealCost          float64 `gorm:"column:real_cost"`
	OutstandingAmount float64 `gorm:"column:outstanding_amount"`
	TaskId            string  `gorm:"column:task_id"`
	Domain            string  `gorm:"column:domain"`
	Namespace         string  `gorm:"column:namespace"`
	Env               string  `gorm:"column:env"`
}

func (BillResource) TableName() string { return "bill_resource" }

func billRawFromBill(b *bill.Bill) *BillRaw {
	y, m := billYearMonth(b)
	payMode := ""
	if b.PayMode != resource.PAY_MODE_NULL {
		payMode = strconv.Itoa(int(b.PayMode))
	}
	cost := b.Cost
	if cost == nil {
		cost = &bill.Cost{}
	}
	return &BillRaw{
		Vendor:            int32(b.Vendor),
		Year:              y,
		Month:             m,
		OwnerId:           b.OwnerId,
		OwnerName:         b.OwnerName,
		ProductType:       b.ProductType,
		ProductCode:       b.ProductCode,
		ProductDetail:     b.ProductDetail,
		PayMode:           payMode,
		OrderId:           b.OrderId,
		ResourceId:        b.InstanceId,
		ResourceName:      b.InstanceName,
		InstanceConfig:    b.InstanceConfig,
		RegionCode:        b.RegionCode,
		RegionName:        b.RegionName,
		SalePrice:         cost.SalePrice,
		SaveCost:          cost.SaveCost,
		RealCost:          cost.RealCost,
		CreditPay:         cost.CreditPay,
		VoucherPay:        cost.VoucherPay,
		CashPay:           cost.CashPay,
		StoredcardPay:     cost.StoredcardPay,
		OutstandingAmount: cost.OutstandingAmount,
		IsMerged:          0,
		TaskId:            b.TaskId,
	}
}

func billResourceToBill(r *BillResource) *bill.Bill {
	b := bill.NewDefaultBill()
	b.Vendor = resource.VENDOR(r.Vendor)
	b.TaskId = r.TaskId
	b.Year = strconv.Itoa(r.Year)
	b.Month = fmt.Sprintf("%d-%02d", r.Year, r.Month)
	b.OwnerId = r.OwnerId
	b.OwnerName = r.OwnerName
	b.ProductType = r.ProductType
	b.ProductCode = r.ProductCode
	b.ProductDetail = r.ProductDetail
	b.PayMode = parsePayMode(r.PayMode)
	b.OrderId = r.OrderId
	b.InstanceId = r.ResourceId
	b.InstanceName = r.ResourceName
	b.InstanceConfig = r.InstanceConfig
	b.RegionCode = r.RegionCode
	b.RegionName = r.RegionName
	b.Domain = r.Domain
	b.Namespace = r.Namespace
	b.Env = r.Env
	b.IsMerged = true
	b.Cost.RealCost = r.RealCost
	b.Cost.OutstandingAmount = r.OutstandingAmount
	return b
}

func parsePayMode(s string) resource.PAY_MODE {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return resource.PAY_MODE_NULL
	}
	return resource.PAY_MODE(v)
}

// billYearMonth 兼容 Month 为 "2006-01" 以及 Year/Month 分开填写的情况
func billYearMonth(b *bill.Bill) (int, int) {
	if y, m := b.YearMonth(); y > 0 && m > 0 {
		return y, m
	}
	y, _ := strconv.Atoi(strings.TrimSpace(b.Year))
	m, _ := strconv.Atoi(strings.TrimSpace(b.Month))
	return y, m
}

// parseMonth 解析查询参数中的月份, 支持 "2006-01" / "2006-1" / "200601"
func parseMonth(s string) (int, int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, 0, nil
	}
	for _, layout := range []string{"2006-01", "2006-1", "200601", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Year(), int(t.Month()), nil
		}
	}
	return 0, 0, fmt.Errorf("invalid month format: %s", s)
}
