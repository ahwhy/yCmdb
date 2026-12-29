package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/eip"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeEIPService struct {
	eip.UnimplementedServiceServer

	saveReq     *eip.EIP
	queryReq    *eip.QueryEIPRequest
	describeReq *eip.DescribeEIPRequest
	deleteReq   *eip.DeleteEIPRequest
}

func (f *fakeEIPService) SaveEIP(_ context.Context, ins *eip.EIP) (*eip.EIP, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeEIPService) QueryEIP(_ context.Context, req *eip.QueryEIPRequest) (*eip.EIPSet, error) {
	f.queryReq = req
	set := eip.NewEIPSet()
	set.Total = 1
	set.Add(&eip.EIP{Resource: &resource.Resource{Meta: &resource.Meta{Id: "eip-1"}}})
	return set, nil
}

func (f *fakeEIPService) DescribeEIP(_ context.Context, req *eip.DescribeEIPRequest) (*eip.EIP, error) {
	f.describeReq = req
	return &eip.EIP{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}, Spec: &resource.Spec{Name: "eip-1"}}}, nil
}

func (f *fakeEIPService) DeleteEIP(_ context.Context, req *eip.DeleteEIPRequest) (*eip.EIP, error) {
	f.deleteReq = req
	return &eip.EIP{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newEIPContainer(svc eip.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/eip").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveAndQueryEIP(t *testing.T) {
	svc := &fakeEIPService{}
	c := newEIPContainer(svc)

	body := `{"resource":{"meta":{"id":"eip-1"},"spec":{"name":"eip-1","vendor":"ALIYUN"}},"describe":{"isp":"BGP","band_width":"10","mode":"NAT"}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/eip/eips", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "eip-1" || svc.saveReq.Describe.GetBandWidth() != "10" {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	if !strings.Contains(rec.Body.String(), `"eip-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/eip/eips?page_size=5&page_number=2&keywords=eip-1&vendor=ALIYUN", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "eip-1" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("unexpected filters: %+v", svc.queryReq)
	}
	var out eip.EIPSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/eip/eips?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d", rec.Code)
	}
}

func TestDescribeAndDeleteEIP(t *testing.T) {
	svc := &fakeEIPService{}
	c := newEIPContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/eip/eips/eip-9", nil))
	if rec.Code != http.StatusOK || svc.describeReq == nil || svc.describeReq.Id != "eip-9" {
		t.Fatalf("describe status=%d req=%+v", rec.Code, svc.describeReq)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/yCmdb/api/v1/eip/eips/eip-9", nil))
	if rec.Code != http.StatusOK || svc.deleteReq == nil || svc.deleteReq.Id != "eip-9" {
		t.Fatalf("delete status=%d req=%+v", rec.Code, svc.deleteReq)
	}
}
