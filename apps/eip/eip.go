package eip

import (
	"fmt"
	"net/http"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "eip"
)

func NewDefaultEIP() *EIP {
	return &EIP{
		Resource: resource.NewDefaultResource(resource.TYPE_EIP),
		Describe: &Describe{},
	}
}

func (e *EIP) ShortDesc() string {
	if e == nil || e.Resource == nil {
		return ""
	}
	name := ""
	if e.Resource.Spec != nil {
		name = e.Resource.Spec.Name
	}
	ip := ""
	if e.Resource.Status != nil {
		ip = e.Resource.Status.PublicIPToString()
	}
	return fmt.Sprintf("%s %s", name, ip)
}

func NewEIPSet() *EIPSet {
	return &EIPSet{
		Items: []*EIP{},
	}
}

func (s *EIPSet) Add(item *EIP) {
	s.Items = append(s.Items, item)
}

// NewQueryEIPRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryEIPRequestFromHTTP(r *http.Request) (*QueryEIPRequest, error) {
	qs := r.URL.Query()
	req := &QueryEIPRequest{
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
