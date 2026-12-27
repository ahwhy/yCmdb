package host

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/go-playground/validator/v10"
	"github.com/infraboard/mcube/pb/page"
	"github.com/infraboard/mcube/types/ftime"
)

const (
	AppName = "Host"
)

// use a single instance of Validate, it caches struct info
var (
	validate = validator.New()
)

func NewDefaultHost() *Host {
	return &Host{
		Resource: resource.NewDefaultResource(resource.TYPE_HOST),
		Describe: &Describe{},
	}
}

// ensure 保证 Host 内部结构完整, 避免调用方构造空对象导致空指针
func (h *Host) ensure() {
	if h.Resource == nil {
		h.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	if h.Resource.Meta == nil {
		h.Resource.Meta = &resource.Meta{}
	}
	if h.Resource.Spec == nil {
		h.Resource.Spec = &resource.Spec{}
	}
	if h.Resource.Cost == nil {
		h.Resource.Cost = &resource.Cost{}
	}
	if h.Resource.Status == nil {
		h.Resource.Status = &resource.Status{}
	}
	if h.Describe == nil {
		h.Describe = &Describe{}
	}
}

func (h *Host) ShortDesc() string {
	if h == nil || h.Resource == nil {
		return ""
	}
	name := ""
	if h.Resource.Spec != nil {
		name = h.Resource.Spec.Name
	}
	return fmt.Sprintf("%s %s", name, h.PrivateIPToString())
}

func (h *Host) PrivateIPToString() string {
	if h == nil || h.Resource == nil || h.Resource.Status == nil {
		return ""
	}
	return strings.Join(h.Resource.Status.PrivateAddress, ",")
}

// Put 全量替换可编辑字段: 只替换 Spec 的可编辑字段与 Describe, 保留资源身份字段
// (Id/Vendor/ResourceType/Region/Zone/Owner) 以及 Meta/Cost/Status。
func (h *Host) Put(req *UpdateHostData) {
	if h == nil || req == nil {
		return
	}
	h.ensure()

	if req.Describe == nil {
		req.Describe = &Describe{}
	}
	h.Describe = req.Describe

	cur := h.Resource.Spec
	now := ftime.Now().Timestamp()
	if req.Spec != nil {
		h.Resource.Spec = &resource.Spec{
			Vendor:            cur.Vendor,
			ResourceType:      resource.TYPE_HOST,
			Region:            cur.Region,
			Zone:              cur.Zone,
			Owner:             cur.Owner,
			Name:              req.Spec.Name,
			Category:          req.Spec.Category,
			Type:              req.Spec.Type,
			Description:       req.Spec.Description,
			ExpireAt:          req.Spec.ExpireAt,
			UpdateAt:          now,
			ReleaseProtection: req.Spec.ReleaseProtection,
			Cpu:               req.Spec.Cpu,
			Gpu:               req.Spec.Gpu,
			Memory:            req.Spec.Memory,
			Storage:           req.Spec.Storage,
			BandWidth:         req.Spec.BandWidth,
			Tags:              req.Spec.Tags,
			Extra:             req.Spec.Extra,
		}
	} else {
		cur.UpdateAt = now
	}
}

// Patch 局部更新: 仅覆盖请求中出现的字段, 未出现的字段保持原值。
func (h *Host) Patch(req *UpdateHostData) error {
	if h == nil || req == nil {
		return nil
	}
	h.ensure()

	if req.Spec != nil {
		// 身份字段不允许通过 PATCH 修改
		identity := &resource.Spec{
			Vendor:       h.Resource.Spec.Vendor,
			ResourceType: h.Resource.Spec.ResourceType,
			Region:       h.Resource.Spec.Region,
			Zone:         h.Resource.Spec.Zone,
			Owner:        h.Resource.Spec.Owner,
		}
		if err := objectPatch(h.Resource.Spec, req.Spec); err != nil {
			return err
		}
		h.Resource.Spec.Vendor = identity.Vendor
		h.Resource.Spec.ResourceType = resource.TYPE_HOST
		h.Resource.Spec.Region = identity.Region
		h.Resource.Spec.Zone = identity.Zone
		h.Resource.Spec.Owner = identity.Owner
		h.Resource.Spec.UpdateAt = ftime.Now().Timestamp()
	}
	if req.Describe != nil {
		if err := objectPatch(h.Describe, req.Describe); err != nil {
			return err
		}
	}
	return nil
}

// patch JSON {a: 1, b: 2}, {b: 20}  ==> {a: 1, b: 20}
func objectPatch(old, new interface{}) error {
	// {b: 20}
	newByte, err := json.Marshal(new)
	if err != nil {
		return err
	}

	// {a: 1, b: 20}
	return json.Unmarshal(newByte, old)
}

func (d *Describe) KeyPairNameToString() string {
	return strings.Join(d.KeyPairName, ",")
}

func (d *Describe) SecurityGroupsToString() string {
	return strings.Join(d.SecurityGroups, ",")
}

func (d *Describe) LoadKeyPairNameString(s string) {
	if s != "" {
		d.KeyPairName = strings.Split(s, ",")
	}
}

func (d *Describe) LoadSecurityGroupsString(s string) {
	if s != "" {
		d.SecurityGroups = strings.Split(s, ",")
	}
}

func NewHostSet() *HostSet {
	return &HostSet{
		Items: []*Host{},
	}
}

func (s *HostSet) Add(item *Host) {
	s.Items = append(s.Items, item)
}

func (s *HostSet) ToJsonString() string {
	b, _ := json.Marshal(s)
	return string(b)
}

// NewQueryHostRequestFromHTTP 从 HTTP 查询参数解析主机列表请求
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryHostRequestFromHTTP(r *http.Request) (*QueryHostRequest, error) {
	qs := r.URL.Query()

	ps := qs.Get("page_size")
	pn := qs.Get("page_number")
	kw := qs.Get("keywords")

	psUint64, _ := strconv.ParseUint(ps, 10, 64)
	pnUint64, _ := strconv.ParseUint(pn, 10, 64)

	if psUint64 == 0 {
		psUint64 = 20
	}
	if pnUint64 == 0 {
		pnUint64 = 1
	}
	req := &QueryHostRequest{
		Page: &page.PageRequest{
			PageSize:   psUint64,
			PageNumber: pnUint64,
		},
		Keywords: kw,
	}

	if v := qs.Get("vendor"); v != "" {
		vendor, err := resource.ParseVENDORFromString(v)
		if err != nil {
			return nil, fmt.Errorf("invalid vendor %q: %s", v, err)
		}
		req.Vendor = &vendor
	}
	return req, nil
}

func (req *QueryHostRequest) OffSet() int64 {
	if req.Page == nil {
		return 0
	}
	return int64(req.Page.PageSize) * int64(req.Page.PageNumber-1)
}

func NewDescribeHostRequestWithID(id string) *DescribeHostRequest {
	return &DescribeHostRequest{
		DescribeBy: DescribeBy_HOST_ID,
		Value:      id,
	}
}

func NewDescribeHostRequestInstanceID(instanceId string) *DescribeHostRequest {
	return &DescribeHostRequest{
		DescribeBy: DescribeBy_INSTANCE_ID,
		Value:      instanceId,
	}
}

func (req *DescribeHostRequest) Where() (string, interface{}) {
	switch req.DescribeBy {
	case DescribeBy_HOST_ID:
		return "id = ?", req.Value
	case DescribeBy_INSTANCE_ID:
		return "instance_id = ?", req.Value
	default:
		return "", nil
	}
}

func NewUpdateHostRequest(id string) *UpdateHostRequest {
	return &UpdateHostRequest{
		Id:             id,
		UpdateMode:     UpdateMode_PUT,
		UpdateHostData: &UpdateHostData{},
	}
}

func (req *UpdateHostRequest) Validate() error {
	return validate.Struct(req)
}

func NewDeleteHostRequestWithID(id string) *DeleteHostRequest {
	return &DeleteHostRequest{Id: id}
}

// 分页迭代器
type Pager interface {
	Next() *PagerResult
}

func NewPagerResult() *PagerResult {
	return &PagerResult{
		Data: NewHostSet(),
	}
}

type PagerResult struct {
	Data    *HostSet
	Err     error
	HasNext bool
}
