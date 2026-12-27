package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeResourceService struct {
	resource.UnimplementedRPCServer

	searchReq *resource.SearchRequest
	set       *resource.ResourceSet
}

func (f *fakeResourceService) Put(_ context.Context, res *resource.Resource) (*resource.Resource, error) {
	return res, nil
}

func (f *fakeResourceService) Delete(_ context.Context, req *resource.DeleteRequest) (*resource.DeleteResponse, error) {
	return &resource.DeleteResponse{}, nil
}

func (f *fakeResourceService) Search(_ context.Context, req *resource.SearchRequest) (*resource.ResourceSet, error) {
	f.searchReq = req
	if f.set != nil {
		return f.set, nil
	}
	return resource.NewResourceSet(), nil
}

func newResourceContainer(svc *fakeResourceService) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/resource").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSearchResource(t *testing.T) {
	svc := &fakeResourceService{}
	c := newResourceContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/yCmdb/api/v1/resource/search?vendor=TENCENT&resource_type=HOST&keywords=web&tag=env=prod&with_tags=true&page_size=5&page_number=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.searchReq == nil {
		t.Fatal("service not called")
	}
	if svc.searchReq.Vendor == nil || *svc.searchReq.Vendor != resource.VENDOR_TENCENT {
		t.Fatalf("vendor = %v, want TENCENT", svc.searchReq.Vendor)
	}
	if svc.searchReq.Type == nil || *svc.searchReq.Type != resource.TYPE_HOST {
		t.Fatalf("type = %v, want HOST", svc.searchReq.Type)
	}
	if svc.searchReq.Keywords != "web" || !svc.searchReq.WithTags || len(svc.searchReq.Tags) != 1 {
		t.Fatalf("unexpected search request: %+v", svc.searchReq)
	}
	if svc.searchReq.Page.GetPageSize() != 5 || svc.searchReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected page: %+v", svc.searchReq.Page)
	}

	// 非法过滤参数返回 400
	for _, q := range []string{"vendor=BAD", "resource_type=BAD"} {
		rec := httptest.NewRecorder()
		c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/resource/search?"+q, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("query %q status = %d, want 400, body=%s", q, rec.Code, rec.Body.String())
		}
	}
}

func TestDiscoveryPrometheus(t *testing.T) {
	res := resource.NewDefaultResource(resource.TYPE_HOST)
	res.Meta.Id = "ins-1"
	res.Meta.Domain = "default"
	res.Meta.Namespace = "default"
	res.Meta.Env = "prod"
	res.Spec.Vendor = resource.VENDOR_TENCENT
	res.Spec.Region = "ap-guangzhou"
	res.Spec.Owner = "acc-1"
	res.Status.PrivateAddress = []string{"10.0.0.5"}
	res.Spec.Tags = []*resource.Tag{
		{Key: "prometheus.io/node/enabled", Value: "true"},
		{Key: "prometheus.io/node/path", Value: "/metrics"},
	}
	disabled := resource.NewDefaultResource(resource.TYPE_HOST)
	disabled.Meta.Id = "ins-2"
	disabled.Status.PrivateAddress = []string{"10.0.0.6"}
	disabled.Spec.Tags = []*resource.Tag{{Key: "prometheus.io/node/enabled", Value: "false"}}

	set := resource.NewResourceSet()
	set.Add(res)
	set.Add(disabled)
	svc := &fakeResourceService{set: set}
	c := newResourceContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/yCmdb/api/v1/resource/discovery/prometheus?keywords=ins", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.searchReq == nil || !svc.searchReq.WithTags {
		t.Fatalf("with_tags should be forced true: %+v", svc.searchReq)
	}
	// 必须附加 prometheus 采集标签过滤条件
	found := false
	for _, sel := range svc.searchReq.Tags {
		if sel != nil && sel.Key == resource.PROMETHEUS_SCRAPE && len(sel.Values) == 1 && sel.Values[0] == "true" {
			found = true
		}
	}
	if !found {
		t.Fatalf("prometheus scrape selector not injected: %+v", svc.searchReq.Tags)
	}
	if !strings.Contains(rec.Body.String(), `"10.0.0.5:9100"`) {
		t.Fatalf("target missing in body: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "10.0.0.6") {
		t.Fatalf("disabled resource should be filtered: %s", rec.Body.String())
	}
	var targets []*resource.PrometheusTarget
	if err := json.Unmarshal(rec.Body.Bytes(), &targets); err != nil || len(targets) != 1 {
		t.Fatalf("unexpected targets: %s (err=%v)", rec.Body.String(), err)
	}
	if targets[0].Labels["__metrics_path__"] != "/metrics" || targets[0].Labels["account"] != "acc-1" {
		t.Fatalf("unexpected labels: %+v", targets[0].Labels)
	}
}
