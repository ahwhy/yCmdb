package disk

import (
	"fmt"
	"net/http"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "disk"
)

func NewDefaultDisk() *Disk {
	return &Disk{
		Resource: resource.NewDefaultResource(resource.TYPE_DISK),
		Describe: &Describe{},
	}
}

func (d *Disk) ShortDesc() string {
	if d == nil || d.Resource == nil {
		return ""
	}
	name := ""
	if d.Resource.Spec != nil {
		name = d.Resource.Spec.Name
	}
	var size uint64
	if d.Describe != nil {
		size = d.Describe.Size
	}
	return fmt.Sprintf("%s %dG", name, size)
}

func NewDiskSet() *DiskSet {
	return &DiskSet{
		Items: []*Disk{},
	}
}

func (s *DiskSet) Add(item *Disk) {
	s.Items = append(s.Items, item)
}

// NewQueryDiskRequestFromHTTP 从 HTTP 请求解析分页、关键字与厂商过滤参数
// 支持参数: page_size/page_number/keywords/vendor
func NewQueryDiskRequestFromHTTP(r *http.Request) (*QueryDiskRequest, error) {
	qs := r.URL.Query()
	req := &QueryDiskRequest{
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
