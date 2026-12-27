package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
	"google.golang.org/protobuf/proto"
)

type fakeHostService struct {
	host.UnimplementedServiceServer

	describeReq *host.DescribeHostRequest
	updateReq   *host.UpdateHostRequest
	deleteReq   *host.DeleteHostRequest
	saveReq     *host.Host
	queryReq    *host.QueryHostRequest
}

func (f *fakeHostService) SaveHost(_ context.Context, h *host.Host) (*host.Host, error) {
	f.saveReq = proto.Clone(h).(*host.Host)
	if h.Resource == nil {
		h.Resource = resource.NewDefaultResource(resource.TYPE_HOST)
	}
	if h.Resource.Meta == nil {
		h.Resource.Meta = &resource.Meta{}
	}
	h.Resource.Meta.Id = "host-created"
	return h, nil
}

func (f *fakeHostService) QueryHost(_ context.Context, req *host.QueryHostRequest) (*host.HostSet, error) {
	f.queryReq = req
	set := host.NewHostSet()
	set.Total = 1
	set.Add(&host.Host{Resource: &resource.Resource{Meta: &resource.Meta{Id: "host-1"}}})
	return set, nil
}

func (f *fakeHostService) DescribeHost(_ context.Context, req *host.DescribeHostRequest) (*host.Host, error) {
	f.describeReq = req
	return &host.Host{Resource: &resource.Resource{
		Meta: &resource.Meta{Id: req.Value},
		Spec: &resource.Spec{Name: "web-01"},
	}}, nil
}

func (f *fakeHostService) UpdateHost(_ context.Context, req *host.UpdateHostRequest) (*host.Host, error) {
	f.updateReq = req
	return &host.Host{Resource: &resource.Resource{
		Meta: &resource.Meta{Id: req.Id},
		Spec: req.UpdateHostData.Spec,
	}}, nil
}

func (f *fakeHostService) DeleteHost(_ context.Context, req *host.DeleteHostRequest) (*host.Host, error) {
	f.deleteReq = req
	return &host.Host{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newHostContainer(svc host.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/host").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func doRequest(t *testing.T, c *restful.Container, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		// go-restful 按 Consumes 选择路由, 写接口未带 Content-Type 会直接返回 415
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	return rec
}

func TestQueryHost(t *testing.T) {
	svc := &fakeHostService{}
	c := newHostContainer(svc)

	rec := doRequest(t, c, http.MethodGet, "/yCmdb/api/v1/host/hosts?page_size=10&page_number=2&keywords=web&vendor=TENCENT", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil {
		t.Fatal("service not called")
	}
	if svc.queryReq.Page.GetPageSize() != 10 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected page: %+v", svc.queryReq.Page)
	}
	if svc.queryReq.Keywords != "web" {
		t.Fatalf("keywords = %q, want web", svc.queryReq.Keywords)
	}
	if svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_TENCENT {
		t.Fatalf("vendor = %v, want TENCENT", svc.queryReq.Vendor)
	}
	var out struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Total != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	// 非法 vendor 返回 400
	rec = doRequest(t, c, http.MethodGet, "/yCmdb/api/v1/host/hosts?vendor=NOTEXIST", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d, want 400, body=%s", rec.Code, rec.Body.String())
	}
}

func TestDescribeHost(t *testing.T) {
	svc := &fakeHostService{}
	c := newHostContainer(svc)

	rec := doRequest(t, c, http.MethodGet, "/yCmdb/api/v1/host/hosts/host-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.describeReq == nil || svc.describeReq.Value != "host-1" || svc.describeReq.DescribeBy != host.DescribeBy_HOST_ID {
		t.Fatalf("unexpected describe request: %+v", svc.describeReq)
	}
	// resource.Resource 采用扁平 JSON 序列化(meta/spec 字段直接平铺在 resource 对象内)
	var out struct {
		Resource map[string]interface{} `json:"resource"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %s", err)
	}
	if out.Resource["id"] != "host-1" || out.Resource["name"] != "web-01" {
		t.Fatalf("unexpected host: %v", out.Resource)
	}
}

func TestUpdateHostModes(t *testing.T) {
	body := `{"spec":{"name":"web-01"},"describe":{"key_pair_name":["kp-1"]}}`

	for _, tc := range []struct {
		method string
		mode   host.UpdateMode
	}{
		{http.MethodPut, host.UpdateMode_PUT},
		{http.MethodPatch, host.UpdateMode_PATCH},
	} {
		t.Run(tc.method, func(t *testing.T) {
			svc := &fakeHostService{}
			c := newHostContainer(svc)

			rec := doRequest(t, c, tc.method, "/yCmdb/api/v1/host/hosts/host-1", body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if svc.updateReq == nil {
				t.Fatal("service not called")
			}
			if svc.updateReq.Id != "host-1" {
				t.Errorf("id = %q, want host-1", svc.updateReq.Id)
			}
			if svc.updateReq.UpdateMode != tc.mode {
				t.Errorf("mode = %v, want %v", svc.updateReq.UpdateMode, tc.mode)
			}
			if svc.updateReq.UpdateHostData.GetSpec().GetName() != "web-01" {
				t.Errorf("spec.name not decoded: %+v", svc.updateReq.UpdateHostData)
			}
			if got := svc.updateReq.UpdateHostData.GetDescribe().GetKeyPairName(); len(got) != 1 || got[0] != "kp-1" {
				t.Errorf("describe.key_pair_name = %v", got)
			}
		})
	}
}

func TestCreateHostAndBadBody(t *testing.T) {
	svc := &fakeHostService{}
	c := newHostContainer(svc)

	rec := doRequest(t, c, http.MethodPost, "/yCmdb/api/v1/host/hosts", `{"resource":{"meta":{"id":"i-123"},"spec":{"name":"web-01"}},"describe":{}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "i-123" || svc.saveReq.Resource.GetSpec().GetName() != "web-01" {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	var created struct {
		Resource map[string]interface{} `json:"resource"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.Resource["id"] != "host-created" {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	// 非法 JSON -> 400
	rec = doRequest(t, c, http.MethodPost, "/yCmdb/api/v1/host/hosts", `{bad`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 缺少路径参数 / 空请求体 -> 400
	rec = doRequest(t, c, http.MethodPut, "/yCmdb/api/v1/host/hosts/host-1", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty body status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteHost(t *testing.T) {
	svc := &fakeHostService{}
	c := newHostContainer(svc)

	rec := doRequest(t, c, http.MethodDelete, "/yCmdb/api/v1/host/hosts/host-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.deleteReq == nil || svc.deleteReq.Id != "host-1" {
		t.Fatalf("unexpected delete request: %+v", svc.deleteReq)
	}
}
