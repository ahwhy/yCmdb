package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/task"

	"github.com/emicklei/go-restful/v3"
)

type fakeTaskService struct {
	task.UnimplementedServiceServer

	createReq   *task.CreateTaskRequst
	queryReq    *task.QueryTaskRequest
	describeReq *task.DescribeTaskRequest
	recordReq   *task.QueryTaskRecordRequest
}

func (f *fakeTaskService) CreatTask(_ context.Context, req *task.CreateTaskRequst) (*task.Task, error) {
	f.createReq = req
	return &task.Task{Id: "task-1", SecretId: req.SecretId, Region: req.Region}, nil
}

func (f *fakeTaskService) QueryTask(_ context.Context, req *task.QueryTaskRequest) (*task.TaskSet, error) {
	f.queryReq = req
	set := task.NewTaskSet()
	set.Total = 1
	set.Add(&task.Task{Id: "task-1"})
	return set, nil
}

func (f *fakeTaskService) DescribeTask(_ context.Context, req *task.DescribeTaskRequest) (*task.Task, error) {
	f.describeReq = req
	return &task.Task{Id: req.Id}, nil
}

func (f *fakeTaskService) QueryTaskRecord(_ context.Context, req *task.QueryTaskRecordRequest) (*task.RecordSet, error) {
	f.recordReq = req
	set := task.NewRecordSet()
	set.Total = 0
	return set, nil
}

func newTaskContainer(svc task.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/task").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func doTaskRequest(t *testing.T, c *restful.Container, method, target, body string) *httptest.ResponseRecorder {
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

func TestCreateTask(t *testing.T) {
	svc := &fakeTaskService{}
	c := newTaskContainer(svc)

	body := `{"secret_id":"sec-1","region":"ap-guangzhou","resource_type":"HOST","timeout":30}`
	rec := doTaskRequest(t, c, http.MethodPost, "/yCmdb/api/v1/task/tasks", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.createReq == nil || svc.createReq.SecretId != "sec-1" || svc.createReq.Region != "ap-guangzhou" {
		t.Fatalf("unexpected create request: %+v", svc.createReq)
	}
	if svc.createReq.ResourceType.String() != "HOST" || svc.createReq.Timeout != 30 {
		t.Fatalf("unexpected resource_type/timeout: %+v", svc.createReq)
	}
	var created task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.Id != "task-1" {
		t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
	}

	// 非法 JSON -> 400
	rec = doTaskRequest(t, c, http.MethodPost, "/yCmdb/api/v1/task/tasks", `{bad`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d", rec.Code)
	}
}

func TestQueryTask(t *testing.T) {
	svc := &fakeTaskService{}
	c := newTaskContainer(svc)

	rec := doTaskRequest(t, c, http.MethodGet, "/yCmdb/api/v1/task/tasks?page_size=10&page_number=2&keywords=abc&resource_type=HOST", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.PageSize != 10 || svc.queryReq.PageNumber != 2 || svc.queryReq.Keywords != "abc" {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
	if svc.queryReq.ResourceType == nil || *svc.queryReq.ResourceType != resource.TYPE_HOST {
		t.Fatalf("resource_type = %v, want HOST", svc.queryReq.ResourceType)
	}

	// 非法 resource_type -> 400
	rec = doTaskRequest(t, c, http.MethodGet, "/yCmdb/api/v1/task/tasks?resource_type=NOT_EXIST", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid resource_type status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestDescribeTaskAndRecords(t *testing.T) {
	svc := &fakeTaskService{}
	c := newTaskContainer(svc)

	rec := doTaskRequest(t, c, http.MethodGet, "/yCmdb/api/v1/task/tasks/task-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("describe status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.describeReq == nil || svc.describeReq.Id != "task-1" {
		t.Fatalf("unexpected describe request: %+v", svc.describeReq)
	}

	rec = doTaskRequest(t, c, http.MethodGet, "/yCmdb/api/v1/task/tasks/task-1/records", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("records status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.recordReq == nil || svc.recordReq.TaskId != "task-1" {
		t.Fatalf("unexpected record request: %+v", svc.recordReq)
	}
}
