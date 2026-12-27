package impl

import (
	"context"
	"fmt"

	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/infraboard/mcube/exception"
	"gorm.io/gorm"
)

// SyncBill 写入原始账单明细, 等待按任务确认后聚合到 bill_resource
func (s *service) SyncBill(ctx context.Context, req *bill.Bill) (*bill.Bill, error) {
	if req == nil || req.Cost == nil {
		return nil, exception.NewBadRequest("bill and cost required")
	}
	y, m := billYearMonth(req)
	if y <= 0 || m <= 0 {
		return nil, exception.NewBadRequest("invalid bill month: %s", req.Month)
	}

	if err := s.db.WithContext(ctx).Create(billRawFromBill(req)).Error; err != nil {
		return nil, exception.NewInternalServerError("save bill error, %s", err)
	}
	return req, nil
}

// QueryBill 查询按月聚合后的资源账单
// 注意: proto 中 vendor 为普通枚举(阿里云为 0), 无法区分"未指定", 因此 vendor 为 0 时不做厂商过滤
func (s *service) QueryBill(ctx context.Context, req *bill.QueryBillRequest) (*bill.BillSet, error) {
	if req == nil {
		req = &bill.QueryBillRequest{}
	}
	set := bill.NewBillSet()

	year, month, err := parseMonth(req.Month)
	if err != nil {
		return nil, exception.NewBadRequest(err.Error())
	}

	filter := func() *gorm.DB {
		q := s.db.WithContext(ctx).Table("bill_resource br")
		if req.Domain != "" {
			q = q.Where("br.domain = ?", req.Domain)
		}
		if req.Namespace != "" {
			q = q.Where("br.namespace = ?", req.Namespace)
		}
		if req.Env != "" {
			q = q.Where("br.env = ?", req.Env)
		}
		if req.Vendor != resource.VENDOR_ALIYUN {
			q = q.Where("br.vendor = ?", int32(req.Vendor))
		}
		if year > 0 && month > 0 {
			q = q.Where("br.year = ? AND br.month = ?", year, month)
		}
		if req.AccountId != "" {
			q = q.Where("br.owner_id = ?", req.AccountId)
		}
		if req.RegionCode != "" {
			q = q.Where("br.region_code = ?", req.RegionCode)
		}
		if req.ProductCode != "" {
			q = q.Where("br.product_code = ?", req.ProductCode)
		}
		if req.InstanceId != "" {
			q = q.Where("br.resource_id = ?", req.InstanceId)
		}
		for _, selector := range req.Tags {
			if selector == nil || selector.Key == "" {
				continue
			}
			sub := s.db.WithContext(ctx).Table("resource_tag t").
				Select("1").
				Where("t.resource_id = br.resource_id AND t.t_key = ? AND t.t_value = ?", selector.Key, selector.Value)
			q = q.Where("EXISTS (?)", sub)
		}
		return q
	}

	if err := filter().Count(&set.Total).Error; err != nil {
		return nil, exception.NewInternalServerError("count bill error, %s", err)
	}
	if set.Total == 0 {
		return set, nil
	}

	var sum struct {
		RealCost          float64 `gorm:"column:real_cost"`
		OutstandingAmount float64 `gorm:"column:outstanding_amount"`
	}
	if err := filter().
		Select("COALESCE(SUM(br.real_cost),0) AS real_cost, COALESCE(SUM(br.outstanding_amount),0) AS outstanding_amount").
		Scan(&sum).Error; err != nil {
		return nil, exception.NewInternalServerError("sum bill error, %s", err)
	}
	set.Sum.RealCost = sum.RealCost
	set.Sum.OutstandingAmount = sum.OutstandingAmount

	pageSize := utils.NormalizePageSize(int64(req.Page.GetPageSize()))
	pageNumber := utils.NormalizePageNumber(int64(req.Page.GetPageNumber()))

	var rows []*BillResource
	if err := filter().
		Select("br.*").
		Order("br.real_cost DESC, br.resource_id ASC").
		Offset(int(utils.PageOffset(pageNumber, pageSize))).
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, exception.NewInternalServerError("query bill error, %s", err)
	}
	for i := range rows {
		set.Add(billResourceToBill(rows[i]))
	}
	return set, nil
}

// 确认账单, 以当前任务同步的数据为准:
// 1. 清理同厂商同月份之前同步的聚合账单
// 2. 将本任务的原始账单按资源聚合写入 bill_resource
// 3. 标记原始账单为已聚合
func (s *service) ConfirmBill(ctx context.Context, req *bill.ConfirmBillRequest) (*bill.BillSet, error) {
	if req == nil || req.TaskId == "" {
		return nil, exception.NewBadRequest("task_id required")
	}

	type scope struct {
		Vendor int32
		Year   int
		Month  int
	}
	var scopes []scope
	if err := s.db.WithContext(ctx).Model(&BillRaw{}).
		Select("vendor, year, month").
		Where("task_id = ?", req.TaskId).
		Group("vendor, year, month").
		Scan(&scopes).Error; err != nil {
		return nil, exception.NewInternalServerError("query task bill scope error, %s", err)
	}

	set := bill.NewBillSet()
	if len(scopes) == 0 {
		return set, nil
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, sc := range scopes {
			if err := tx.Where("vendor = ? AND year = ? AND month = ?", sc.Vendor, sc.Year, sc.Month).
				Delete(&BillResource{}).Error; err != nil {
				return fmt.Errorf("clean old bill resource error, %s", err)
			}
			if err := tx.Exec(mergeBillSQL, req.TaskId, sc.Vendor, sc.Year, sc.Month).Error; err != nil {
				return fmt.Errorf("merge bill error, %s", err)
			}
		}
		if err := tx.Model(&BillRaw{}).
			Where("task_id = ?", req.TaskId).
			Update("is_merged", 1).Error; err != nil {
			return fmt.Errorf("mark bill merged error, %s", err)
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("confirm bill error, %s", err)
	}

	var rows []*BillResource
	if err := s.db.WithContext(ctx).
		Where("task_id = ?", req.TaskId).
		Order("real_cost DESC, resource_id ASC").
		Find(&rows).Error; err != nil {
		return nil, exception.NewInternalServerError("load confirmed bill error, %s", err)
	}
	set.Total = int64(len(rows))
	for i := range rows {
		b := billResourceToBill(rows[i])
		set.Sum.RealCost += b.Cost.RealCost
		set.Sum.OutstandingAmount += b.Cost.OutstandingAmount
		set.Add(b)
	}
	return set, nil
}

func (s *service) DeleteBill(ctx context.Context, req *bill.DeleteBillRequest) (*bill.BillSet, error) {
	if req == nil {
		return nil, exception.NewBadRequest("delete bill request required")
	}
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("validate delete bill error, %s", err)
	}

	set := bill.NewBillSet()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		raw := tx.Where("task_id = ?", req.TaskId).Delete(&BillRaw{})
		if raw.Error != nil {
			return raw.Error
		}
		merged := tx.Where("task_id = ?", req.TaskId).Delete(&BillResource{})
		if merged.Error != nil {
			return merged.Error
		}
		set.Total = raw.RowsAffected
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("delete bill error, %s", err)
	}
	return set, nil
}

const mergeBillSQL = `INSERT INTO bill_resource (
	vendor,year,month,owner_id,owner_name,product_type,product_code,product_detail,
	pay_mode,order_id,resource_id,resource_name,public_ip,private_ip,instance_config,
	region_code,region_name,real_cost,outstanding_amount,task_id,domain,namespace,env
)
SELECT
	b.vendor,b.year,b.month,
	MAX(b.owner_id),MAX(b.owner_name),MAX(b.product_type),MAX(b.product_code),MAX(b.product_detail),
	MAX(b.pay_mode),MAX(b.order_id),b.resource_id,MAX(b.resource_name),MAX(b.public_ip),MAX(b.private_ip),MAX(b.instance_config),
	MAX(b.region_code),MAX(b.region_name),SUM(b.real_cost),SUM(b.outstanding_amount),MAX(b.task_id),
	COALESCE(MAX(m.domain),''),COALESCE(MAX(m.namespace),''),COALESCE(MAX(m.env),'')
FROM bill_raw b
LEFT JOIN resource_meta m ON m.id = b.resource_id
WHERE b.task_id = ? AND b.vendor = ? AND b.year = ? AND b.month = ?
GROUP BY b.vendor,b.year,b.month,b.resource_id`
