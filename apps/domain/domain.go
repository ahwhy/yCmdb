package domain

import (
	"net/http"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "domain"
)

func NewDefaultDomain() *Domain {
	return &Domain{
		Resource: resource.NewDefaultResource(resource.TYPE_DOMAIN),
		Describe: &Describe{},
		Records:  &RecordSet{Items: []*Record{}},
	}
}

func (d *Domain) ShortDesc() string {
	if d == nil || d.Resource == nil {
		return ""
	}
	name := ""
	if d.Resource.Spec != nil {
		name = d.Resource.Spec.Name
	}
	if name == "" && d.Describe != nil {
		name = d.Describe.Name
	}
	return name
}

func NewDomainSet() *DomainSet {
	return &DomainSet{
		Items: []*Domain{},
	}
}

func (s *DomainSet) Add(item *Domain) {
	s.Items = append(s.Items, item)
}

// NewQueryDomainRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryDomainRequestFromHTTP(r *http.Request) (*QueryDomainRequest, error) {
	qs := r.URL.Query()
	req := &QueryDomainRequest{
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
