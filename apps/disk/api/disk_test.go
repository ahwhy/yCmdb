package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/disk"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeDiskService struct {
	disk.UnimplementedServiceServer

	saveReq     *disk.Disk
	queryReq    *disk.QueryDiskRequest
	describeReq *disk.DescribeDiskRequest
	deleteReq   *disk.DeleteDiskRequest
}

func (f *fakeDiskService) SaveDisk(_ context.Context, ins *disk.Disk) (*disk.Disk, error) {
	f.saveReq = ins
	return ins, nil
}

func (f *fakeDiskService) QueryDisk(_ context.Context, req *disk.QueryDiskRequest) (*disk.DiskSet, error) {
	f.queryReq = req
	set := disk.NewDiskSet()
	set.Total = 1
	set.Add(&disk.Disk{Resource: &resource.Resource{Meta: &resource.Meta{Id: "d-1"}}})
	return set, nil
}

func (f *fakeDiskService) DescribeDisk(_ context.Context, req *disk.DescribeDiskRequest) (*disk.Disk, error) {
	f.describeReq = req
	return &disk.Disk{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}, Spec: &resource.Spec{Name: "data-disk"}}}, nil
}

func (f *fakeDiskService) DeleteDisk(_ context.Context, req *disk.DeleteDiskRequest) (*disk.Disk, error) {
	f.deleteReq = req
	return &disk.Disk{Resource: &resource.Resource{Meta: &resource.Meta{Id: req.Id}}}, nil
}

func newDiskContainer(svc disk.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/disk").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func TestSaveAndQueryDisk(t *testing.T) {
	svc := &fakeDiskService{}
	c := newDiskContainer(svc)

	body := `{"resource":{"meta":{"id":"d-1"},"spec":{"name":"data-disk","vendor":"TENCENT"}},"describe":{"type":"data","size":100,"encrypted":true}}`
	req := httptest.NewRequest(http.MethodPost, "/yCmdb/api/v1/disk/disks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.saveReq == nil || svc.saveReq.Resource.GetMeta().GetId() != "d-1" || svc.saveReq.Describe.GetSize() != 100 || !svc.saveReq.Describe.GetEncrypted() {
		t.Fatalf("unexpected save request: %+v", svc.saveReq)
	}
	if !strings.Contains(rec.Body.String(), `"d-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/disk/disks?page_size=5&page_number=2&keywords=d-1&vendor=TENCENT", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.Page.GetPageSize() != 5 || svc.queryReq.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.Keywords != "d-1" || svc.queryReq.Vendor == nil || *svc.queryReq.Vendor != resource.VENDOR_TENCENT {
		t.Fatalf("unexpected filters: %+v", svc.queryReq)
	}
	var out disk.DiskSet
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.GetTotal() != 1 {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/disk/disks?vendor=NOTEXIST", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d", rec.Code)
	}
}

func TestDescribeAndDeleteDisk(t *testing.T) {
	svc := &fakeDiskService{}
	c := newDiskContainer(svc)

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/yCmdb/api/v1/disk/disks/d-9", nil))
	if rec.Code != http.StatusOK || svc.describeReq == nil || svc.describeReq.Id != "d-9" {
		t.Fatalf("describe status=%d req=%+v body=%s", rec.Code, svc.describeReq, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/yCmdb/api/v1/disk/disks/d-9", nil))
	if rec.Code != http.StatusOK || svc.deleteReq == nil || svc.deleteReq.Id != "d-9" {
		t.Fatalf("delete status=%d req=%+v body=%s", rec.Code, svc.deleteReq, rec.Body.String())
	}
}
