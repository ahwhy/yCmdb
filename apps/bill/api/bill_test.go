package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/resource"

	"github.com/emicklei/go-restful/v3"
)

type fakeBillService struct {
	bill.UnimplementedServiceServer

	queryReq   *bill.QueryBillRequest
	confirmReq *bill.ConfirmBillRequest
	deleteReq  *bill.DeleteBillRequest
}

func (f *fakeBillService) QueryBill(_ context.Context, req *bill.QueryBillRequest) (*bill.BillSet, error) {
	f.queryReq = req
	set := bill.NewBillSet()
	set.Total = 1
	set.Sum.RealCost = 12.5
	set.Add(&bill.Bill{Id: "bill-1"})
	return set, nil
}

func (f *fakeBillService) ConfirmBill(_ context.Context, req *bill.ConfirmBillRequest) (*bill.BillSet, error) {
	f.confirmReq = req
	set := bill.NewBillSet()
	set.Total = 2
	return set, nil
}

func (f *fakeBillService) DeleteBill(_ context.Context, req *bill.DeleteBillRequest) (*bill.BillSet, error) {
	f.deleteReq = req
	set := bill.NewBillSet()
	set.Total = 3
	return set, nil
}

func newBillContainer(svc bill.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/bill").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func doBillRequest(t *testing.T, c *restful.Container, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	return rec
}

func TestQueryBill(t *testing.T) {
	svc := &fakeBillService{}
	c := newBillContainer(svc)

	target := "/yCmdb/api/v1/bill/bills?month=2026-12&vendor=TENCENT&domain=default&env=prod" +
		"&account_id=1001&region_code=ap-guangzhou&product_code=cvm&instance_id=ins-1" +
		"&tags=env=prod,team=infra&page_size=5&page_number=2"
	rec := doBillRequest(t, c, http.MethodGet, target, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	req := svc.queryReq
	if req == nil {
		t.Fatal("service not called")
	}
	if req.Month != "2026-12" || req.Vendor == nil || *req.Vendor != resource.VENDOR_TENCENT || req.Domain != "default" ||
		req.Env != "prod" || req.AccountId != "1001" || req.RegionCode != "ap-guangzhou" ||
		req.ProductCode != "cvm" || req.InstanceId != "ins-1" {
		t.Fatalf("unexpected query request: %+v", req)
	}
	if req.Page == nil || req.Page.GetPageSize() != 5 || req.Page.GetPageNumber() != 2 {
		t.Fatalf("unexpected page: %+v", req.Page)
	}
	if len(req.Tags) != 2 || req.Tags[0].Key != "env" || req.Tags[0].Value != "prod" ||
		req.Tags[1].Key != "team" || req.Tags[1].Value != "infra" {
		t.Fatalf("unexpected tags: %+v", req.Tags)
	}
	if !strings.Contains(rec.Body.String(), "bill-1") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	// 非法 vendor -> 400
	rec = doBillRequest(t, c, http.MethodGet, "/yCmdb/api/v1/bill/bills?vendor=NOT_EXIST", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendor status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestConfirmBill(t *testing.T) {
	svc := &fakeBillService{}
	c := newBillContainer(svc)

	rec := doBillRequest(t, c, http.MethodPost, "/yCmdb/api/v1/bill/bills/confirm", `{"task_id":"task-1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.confirmReq == nil || svc.confirmReq.TaskId != "task-1" {
		t.Fatalf("unexpected confirm request: %+v", svc.confirmReq)
	}

	// 缺少 task_id -> 400, 不调用服务
	svc.confirmReq = nil
	rec = doBillRequest(t, c, http.MethodPost, "/yCmdb/api/v1/bill/bills/confirm", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing task_id status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.confirmReq != nil {
		t.Fatalf("service should not be called, got %+v", svc.confirmReq)
	}
}

func TestDeleteBill(t *testing.T) {
	svc := &fakeBillService{}
	c := newBillContainer(svc)

	rec := doBillRequest(t, c, http.MethodDelete, "/yCmdb/api/v1/bill/bills", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing task_id status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = doBillRequest(t, c, http.MethodDelete, "/yCmdb/api/v1/bill/bills?task_id=task-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.deleteReq == nil || svc.deleteReq.TaskId != "task-1" {
		t.Fatalf("unexpected delete request: %+v", svc.deleteReq)
	}
}
