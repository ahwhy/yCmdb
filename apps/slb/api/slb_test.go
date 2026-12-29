package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/slb"

	"github.com/emicklei/go-restful/v3"
)

type fakeSLBService struct {
	slb.UnimplementedServiceServer

	saveReq     *slb.SLB
	queryReq    *slb.QuerySLBRequest
	describeReq *slb.DescribeSLBRequest
	deleteReq   *slb.DeleteSLBRequest
}

func (f *fakeSLBService) SaveSLB(_ context.Context, ins *slb.SLB) (*slb.SLB, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeSLBService) QuerySLB(_ context.Context, req *slb.QuerySLBRequest) (*slb.SLBSet, error) {
	f.queryReq = req
	set := slb.NewSLBSet()
	set.Total = 1
	set.Add(&slb.SLB{Resource: &resource.Resource{Meta: &resource.Meta{Id: "lb-1"}}})
	return set, nil
}

func (f *fakeSLBService) DescribeSLB(_ context.Context, req *slb.DescribeSLBRequest) (*slb.SLB, error) {
	f.describeReq = req
	return &slb.SLB{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}, Spec: &resource.Spec{Name: "lb-1"}}}, nil
}

func (f *fakeSLBService) DeleteSLB(_ context.Context, req *slb.DeleteSLBRequest) (*slb.SLB, error) {
	f.deleteReq = req
	return &slb.SLB{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newSLBContainer(svc slb.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/slb").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveAndQuerySLB(t *testing.T) {
	svc := &fakeSLBService{}
	c := newSLBContainer(svc)

	body := `{"resource":{"meta":{"id":"lb-1"},"spec":{"name":"lb-1","vendor":"ALIYUN"}},"describe":{"domain":"lb.aliyuncs.com","status_at":1700000000,"ip_version":"ipv4","network_type":"vpc"}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/slb/slbs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "lb-1" || svc.saveReq.Describe.GetNetworkType() != "vpc" {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	if !strings.Contains(rec.Body.String(), `"lb-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/slb/slbs?page_size=5&page_number=2&keywords=lb-1&vendor=ALIYUN", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "lb-1" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("unexpected filters: %+v", svc.queryReq)
	}
	var out slb.SLBSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/slb/slbs?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d", rec.Code)
	}
}

func TestDescribeAndDeleteSLB(t *testing.T) {
	svc := &fakeSLBService{}
	c := newSLBContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/slb/slbs/lb-9", nil))
	if rec.Code != http.StatusOK || svc.describeReq == nil || svc.describeReq.Id != "lb-9" {
		t.Fatalf("describe status=%d req=%+v", rec.Code, svc.describeReq)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/yCmdb/api/v1/slb/slbs/lb-9", nil))
	if rec.Code != http.StatusOK || svc.deleteReq == nil || svc.deleteReq.Id != "lb-9" {
		t.Fatalf("delete status=%d req=%+v", rec.Code, svc.deleteReq)
	}
}
