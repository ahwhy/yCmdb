package oss

import (
	"fmt"
	"net/http"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "oss"
)

func NewDefaultOSS() *OSS {
	return &OSS{
		Resource: resource.NewDefaultResource(resource.TYPE_BUCKET),
		Describe: &Describe{},
	}
}

func (o *OSS) ShortDesc() string {
	if o == nil || o.Resource == nil {
		return ""
	}
	name := ""
	if o.Resource.Spec != nil {
		name = o.Resource.Spec.Name
	}
	region := ""
	if o.Resource.Spec != nil {
		region = o.Resource.Spec.Region
	}
	return fmt.Sprintf("%s %s", name, region)
}

func NewOSSSet() *OSSSet {
	return &OSSSet{
		Items: []*OSS{},
	}
}

func (s *OSSSet) Add(item *OSS) {
	s.Items = append(s.Items, item)
}

// NewQueryOSSRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryOSSRequestFromHTTP(r *http.Request) (*QueryOSSRequest, error) {
	qs := r.URL.Query()
	req := &QueryOSSRequest{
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
