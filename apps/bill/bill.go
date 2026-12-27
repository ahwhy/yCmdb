package bill

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/go-playground/validator/v10"
	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "bill"
)

var (
	validate = validator.New()
)

func NewDefaultBill() *Bill {
	return &Bill{
		Cost: &Cost{},
	}
}

func (b *Bill) YearMonth() (int, int) {
	if b.Month == "" {
		return 0, 0
	}

	ym := strings.Split(b.Month, "-")
	if len(ym) > 1 {
		y, _ := strconv.Atoi(ym[0])
		m, _ := strconv.Atoi(ym[1])
		return y, m
	}

	return 0, 0
}

func (b *Bill) ShortDesc() string {
	return fmt.Sprintf("%s %s", b.InstanceId, b.InstanceName)
}

func (b *Bill) ToJsonString() string {
	data, err := json.Marshal(b)
	if err != nil {
		return ""
	}
	return string(data)
}

func NewBillSet() *BillSet {
	return &BillSet{
		Sum:   &Cost{},
		Items: []*Bill{},
	}
}

func (s *BillSet) ToAny() (items []any) {
	for i := range s.Items {
		items = append(items, s.Items[i])
	}

	return
}

func (s *BillSet) Add(items ...any) {
	for i := range items {
		s.Items = append(s.Items, items[i].(*Bill))
	}
}

func (s *BillSet) Length() int64 {
	return int64(len(s.Items))
}

// Pager 分页迭代器
type Pager interface {
	Next() *PagerResult
}

func NewPagerResult() *PagerResult {
	return &PagerResult{
		Data: NewBillSet(),
	}
}

type PagerResult struct {
	Data    *BillSet
	Err     error
	HasNext bool
}

func NewDeleteBillRequest(taskId string) *DeleteBillRequest {
	return &DeleteBillRequest{
		TaskId: taskId,
	}
}

func (req *DeleteBillRequest) Validate() error {
	return validate.Struct(req)
}

func NewConfirmBillRequest(taskId string) *ConfirmBillRequest {
	return &ConfirmBillRequest{
		TaskId: taskId,
	}
}

// NewQueryBillRequestFromHTTP 从 HTTP 请求解析账单查询条件
// 支持参数: page_size/page_number/offset/domain/namespace/env/vendor/month/
// account_id/region_code/product_code/instance_id/tags(格式 key=value[,key=value])
func NewQueryBillRequestFromHTTP(r *http.Request) (*QueryBillRequest, error) {
	qs := r.URL.Query()
	req := &QueryBillRequest{
		Page:        request.NewPageRequestFromHTTP(r),
		Domain:      qs.Get("domain"),
		Namespace:   qs.Get("namespace"),
		Env:         qs.Get("env"),
		Month:       qs.Get("month"),
		AccountId:   qs.Get("account_id"),
		RegionCode:  qs.Get("region_code"),
		ProductCode: qs.Get("product_code"),
		InstanceId:  qs.Get("instance_id"),
	}

	if v := qs.Get("vendor"); v != "" {
		vendor, err := resource.ParseVENDORFromString(v)
		if err != nil {
			return nil, fmt.Errorf("invalid vendor %q: %s", v, err)
		}
		req.Vendor = &vendor
	}

	tags, err := parseBillTags(qs)
	if err != nil {
		return nil, err
	}
	req.Tags = tags

	return req, nil
}

// parseBillTags 解析标签过滤条件, 支持 tags=k1=v1,k2=v2 或重复的 tag=k=v
func parseBillTags(qs map[string][]string) ([]*resource.Tag, error) {
	raw := qs["tag"]
	if len(raw) == 0 {
		raw = qs["tags"]
	}

	var tags []*resource.Tag
	for _, item := range raw {
		for _, pair := range strings.Split(item, ",") {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}
			kv := strings.SplitN(pair, "=", 2)
			if len(kv) != 2 || kv[0] == "" {
				return nil, fmt.Errorf("invalid tag %q, required key=value", pair)
			}
			tags = append(tags, &resource.Tag{Key: kv[0], Value: kv[1]})
		}
	}
	return tags, nil
}
