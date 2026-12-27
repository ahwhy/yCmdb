package rds

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	resource "github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "rds"
)

func NewDefaultRDS() *RDS {
	return &RDS{
		Resource: resource.NewDefaultResource(resource.TYPE_RDS),
		Describe: &Describe{},
	}
}

func (r *RDS) ShortDesc() string {
	if r == nil || r.Resource == nil {
		return ""
	}
	name := ""
	if r.Resource.Spec != nil {
		name = r.Resource.Spec.Name
	}
	ip := ""
	if r.Resource.Status != nil {
		ip = strings.Join(r.Resource.Status.PrivateAddress, ",")
	}
	return fmt.Sprintf("%s %s", name, ip)
}

func (d *Describe) Hash() string {
	hash := sha1.New()
	b, err := json.Marshal(d)
	if err != nil {
		return ""
	}
	hash.Write(b)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func NewRDSSet() *RDSSet {
	return &RDSSet{
		Items: []*RDS{},
	}
}

// NewQueryRDSRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryRDSRequestFromHTTP(r *http.Request) (*QueryRDSRequest, error) {
	qs := r.URL.Query()
	req := &QueryRDSRequest{
		Page:     request.NewPageRequestFromHTTP(r),
		Keywords: qs.Get("keywords"),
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

func (s *RDSSet) Add(item *RDS) {
	s.Items = append(s.Items, item)
}

func (s *RDSSet) AddSet(set *RDSSet) {
	s.Items = append(s.Items, set.Items...)
}

// 分页迭代器
type Pager interface {
	Next() *PagerResult
}

func NewPagerResult() *PagerResult {
	return &PagerResult{
		Data: NewRDSSet(),
	}
}

type PagerResult struct {
	Data    *RDSSet
	Err     error
	HasNext bool
}
