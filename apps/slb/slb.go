package slb

import (
	"net/http"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "slb"
)

func NewDefaultSLB() *SLB {
	return &SLB{
		Resource: resource.NewDefaultResource(resource.TYPE_LB),
		Describe: &Describe{},
	}
}

func (s *SLB) ShortDesc() string {
	if s == nil || s.Resource == nil {
		return ""
	}
	name := ""
	if s.Resource.Spec != nil {
		name = s.Resource.Spec.Name
	}
	addr := ""
	if s.Resource.Status != nil {
		addr = s.Resource.Status.PublicIPToString()
		if addr == "" {
			addr = s.Resource.Status.PrivateIPToString()
		}
	}
	return name + " " + addr
}

func NewSLBSet() *SLBSet {
	return &SLBSet{
		Items: []*SLB{},
	}
}

func (s *SLBSet) Add(item *SLB) {
	s.Items = append(s.Items, item)
}

// NewQuerySLBRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQuerySLBRequestFromHTTP(r *http.Request) (*QuerySLBRequest, error) {
	qs := r.URL.Query()
	req := &QuerySLBRequest{
		Page:     request.NewPageRequestFromHTTP(r),
		Keywords: qs.Get("keywords"),
	}

	if v := qs.Get("vendor"); v != "" {
		vendor, err := resource.ParseVENDORFromString(v)
		if err != nil {
			return nil, err
		}
		req.Vendor = &vendor
	}
	return req, nil
}
