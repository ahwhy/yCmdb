package rds

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net/http"

	resource "github.com/ahwhy/yCmdb/apps/resource"

	"github.com/infraboard/mcube/http/request"
)

const (
	AppName = "rds"
)

func NewDefaultRDS() *RDS {
	return &RDS{
		Base:        &resource.Base{},
		Information: &resource.Information{},
		Describe:    &Describe{},
	}
}

func (r *RDS) ShortDesc() string {
	return fmt.Sprintf("%s %s", r.Information.Name, r.Information.PrivateIp)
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

// NewQueryRDSRequestFromHTTP 从 HTTP 请求解析分页参数
func NewQueryRDSRequestFromHTTP(r *http.Request) *QueryRDSRequest {
	return &QueryRDSRequest{
		Page: request.NewPageRequestFromHTTP(r),
	}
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
