package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeDomainService struct {
	domain.UnimplementedServiceServer

	saveReq     *domain.Domain
	queryReq    *domain.QueryDomainRequest
	describeReq *domain.DescribeDomainRequest
	deleteReq   *domain.DeleteDomainRequest
}

func (f *fakeDomainService) SaveDomain(_ context.Context, ins *domain.Domain) (*domain.Domain, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeDomainService) QueryDomain(_ context.Context, req *domain.QueryDomainRequest) (*domain.DomainSet, error) {
	f.queryReq = req
	set := domain.NewDomainSet()
	set.Total = 1
	set.Add(&domain.Domain{Resource: &resource.Resource{Meta: &resource.Meta{Id: "dm-1"}}})
	return set, nil
}

func (f *fakeDomainService) DescribeDomain(_ context.Context, req *domain.DescribeDomainRequest) (*domain.Domain, error) {
	f.describeReq = req
	return &domain.Domain{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}, Spec: &resource.Spec{Name: "example.com"}}}, nil
}

func (f *fakeDomainService) DeleteDomain(_ context.Context, req *domain.DeleteDomainRequest) (*domain.Domain, error) {
	f.deleteReq = req
	return &domain.Domain{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newDomainContainer(svc domain.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/domain").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveAndQueryDomain(t *testing.T) {
	svc := &fakeDomainService{}
	c := newDomainContainer(svc)

	body := `{"resource":{"meta":{"id":"dm-1"},"spec":{"name":"example.com","vendor":"ALIYUN"}},"describe":{"grade":"normal","ttl":600},"records":{"total":1,"items":[{"id":"r-1","name":"www","type":"A","value":"1.2.3.4"}]}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/domain/domains", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "dm-1" || svc.saveReq.Describe.GetTtl() != 600 {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	if svc.saveReq.GetRecords().GetTotal() != 1 || len(svc.saveReq.GetRecords().GetItems()) != 1 {
		t.Fatalf("records not decoded: %+v", svc.saveReq.GetRecords())
	}
	if !strings.Contains(rec.Body.String(), `"dm-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/domain/domains?page_size=5&page_number=2&keywords=example&vendor=ALIYUN", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "example" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("unexpected filters: %+v", svc.queryReq)
	}
	var out domain.DomainSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/domain/domains?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d", rec.Code)
	}
}

func TestDescribeAndDeleteDomain(t *testing.T) {
	svc := &fakeDomainService{}
	c := newDomainContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/domain/domains/dm-9", nil))
	if rec.Code != http.StatusOK || svc.describeReq == nil || svc.describeReq.Id != "dm-9" {
		t.Fatalf("describe status=%d req=%+v", rec.Code, svc.describeReq)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/yCmdb/api/v1/domain/domains/dm-9", nil))
	if rec.Code != http.StatusOK || svc.deleteReq == nil || svc.deleteReq.Id != "dm-9" {
		t.Fatalf("delete status=%d req=%+v", rec.Code, svc.deleteReq)
	}
}
