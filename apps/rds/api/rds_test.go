package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeRDSService struct {
	rds.UnimplementedServiceServer

	saveReq  *rds.RDS
	queryReq *rds.QueryRDSRequest
}

func (f *fakeRDSService) SaveRDS(_ context.Context, ins *rds.RDS) (*rds.RDS, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeRDSService) QueryRDS(_ context.Context, req *rds.QueryRDSRequest) (*rds.RDSSet, error) {
	f.queryReq = req
	set := rds.NewRDSSet()
	set.Total = 1
	set.Add(&rds.RDS{Resource: &resource.Resource{Meta: &resource.Meta{Id: "rds-1"}}})
	return set, nil
}

func newRDSContainer(svc rds.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/rds").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveRDS(t *testing.T) {
	svc := &fakeRDSService{}
	c := newRDSContainer(svc)

	body := `{"resource":{"meta":{"id":"rm-1"}},"describe":{"engine_type":"MySQL"}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/rds/rds", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "rm-1" || svc.saveReq.Describe.GetEngineType() != "MySQL" {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	// resource.Resource 采用扁平 JSON 序列化, 直接校验响应体中的 id
	if !strings.Contains(rec.Body.String(), `"rm-1"`) || !strings.Contains(rec.Body.String(), `"MySQL"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/rds/rds", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d", rec.Code)
	}
}

func TestQueryRDS(t *testing.T) {
	svc := &fakeRDSService{}
	c := newRDSContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/rds/rds?page_size=5&page_number=3&keywords=rm-1&vendor=TENCENT", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 3 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "rm-1" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_TENCENT {
		t.Fatalf("unexpected filters: keywords=%q vendor=%v", svc.queryReq.Keywords, svc.queryReq.Vendor)
	}
	var out rds.RDSSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	// 非法 vendor 返回 400
	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/rds/rds?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d, want 400, body=%s", rec.Code, rec.Body.String())
	}
}
