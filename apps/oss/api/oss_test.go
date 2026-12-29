package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/oss"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeOSSService struct {
	oss.UnimplementedServiceServer

	saveReq     *oss.OSS
	queryReq    *oss.QueryOSSRequest
	describeReq *oss.DescribeOSSRequest
	deleteReq   *oss.DeleteOSSRequest
}

func (f *fakeOSSService) SaveOSS(_ context.Context, ins *oss.OSS) (*oss.OSS, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeOSSService) QueryOSS(_ context.Context, req *oss.QueryOSSRequest) (*oss.OSSSet, error) {
	f.queryReq = req
	set := oss.NewOSSSet()
	set.Total = 1
	set.Add(&oss.OSS{Resource: &resource.Resource{Meta: &resource.Meta{Id: "bucket-1"}}})
	return set, nil
}

func (f *fakeOSSService) DescribeOSS(_ context.Context, req *oss.DescribeOSSRequest) (*oss.OSS, error) {
	f.describeReq = req
	return &oss.OSS{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}, Spec: &resource.Spec{Name: "my-bucket"}}}, nil
}

func (f *fakeOSSService) DeleteOSS(_ context.Context, req *oss.DeleteOSSRequest) (*oss.OSS, error) {
	f.deleteReq = req
	return &oss.OSS{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newOSSContainer(svc oss.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/oss").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveAndQueryOSS(t *testing.T) {
	svc := &fakeOSSService{}
	c := newOSSContainer(svc)

	body := `{"resource":{"meta":{"id":"bucket-1"},"spec":{"name":"my-bucket","vendor":"ALIYUN","region":"oss-cn-hangzhou"}},"describe":{"acl":"private","storage_class":"Standard","endpoint":"oss-cn-hangzhou.aliyuncs.com","versioning_enabled":true,"extra":{"redundancy":"LRS"}}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/oss/oss", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "bucket-1" || svc.saveReq.Describe.GetStorageClass() != "Standard" {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	if svc.saveReq.Describe.GetExtra()["redundancy"] != "LRS" || !svc.saveReq.Describe.GetVersioningEnabled() {
		t.Fatalf("describe fields not decoded: %+v", svc.saveReq.Describe)
	}
	if !strings.Contains(rec.Body.String(), `"bucket-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/oss/oss?page_size=5&page_number=2&keywords=bucket&vendor=ALIYUN", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "bucket" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_ALIYUN {
		t.Fatalf("unexpected filters: %+v", svc.queryReq)
	}
	var out oss.OSSSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/oss/oss?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d", rec.Code)
	}
}

func TestDescribeAndDeleteOSS(t *testing.T) {
	svc := &fakeOSSService{}
	c := newOSSContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/oss/oss/bucket-9", nil))
	if rec.Code != http.StatusOK || svc.describeReq == nil || svc.describeReq.Id != "bucket-9" {
		t.Fatalf("describe status=%d req=%+v", rec.Code, svc.describeReq)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/yCmdb/api/v1/oss/oss/bucket-9", nil))
	if rec.Code != http.StatusOK || svc.deleteReq == nil || svc.deleteReq.Id != "bucket-9" {
		t.Fatalf("delete status=%d req=%+v", rec.Code, svc.deleteReq)
	}
}
