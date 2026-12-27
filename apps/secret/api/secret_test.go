package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/secret"

	"github.com/emicklei/go-restful/v3"
)

type fakeSecretService struct {
	secret.UnimplementedServiceServer

	createReq   *secret.CreateSecretRequest
	queryReq    *secret.QuerySecretRequest
	describeReq *secret.DescribeSecretRequest
	deleteReq   *secret.DeleteSecretRequest
}

func (f *fakeSecretService) CreateSecret(_ context.Context, req *secret.CreateSecretRequest) (*secret.Secret, error) {
	f.createReq = req
	return &secret.Secret{Id: "sec-1", ApiKey: "ak-12345678", ApiSecret: "cipher-text"}, nil
}

func (f *fakeSecretService) QuerySecret(_ context.Context, req *secret.QuerySecretRequest) (*secret.SecretSet, error) {
	f.queryReq = req
	set := secret.NewSecretSet()
	set.Total = 1
	set.Add(&secret.Secret{Id: "sec-1", ApiKey: "ak-12345678", ApiSecret: "cipher-text"})
	return set, nil
}

func (f *fakeSecretService) DescribeSecret(_ context.Context, req *secret.DescribeSecretRequest) (*secret.Secret, error) {
	f.describeReq = req
	return &secret.Secret{Id: req.Id, ApiKey: "ak-12345678", ApiSecret: "plain-text"}, nil
}

func (f *fakeSecretService) DeleteSecret(_ context.Context, req *secret.DeleteSecretRequest) (*secret.Secret, error) {
	f.deleteReq = req
	return &secret.Secret{Id: req.Id, ApiKey: "ak-12345678", ApiSecret: "plain-text"}, nil
}

func newSecretContainer(svc secret.ServiceServer) *restful.Container {
	c := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/yCmdb/api/v1/secret").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	(&handler{service: svc}).Registry(ws)
	c.Add(ws)
	return c
}

func doSecretRequest(t *testing.T, c *restful.Container, method, target, body string) *httptest.ResponseRecorder {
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

func TestCreateSecretDesensitized(t *testing.T) {
	svc := &fakeSecretService{}
	c := newSecretContainer(svc)

	body := `{"description":"腾讯云","vendor":2,"allow_regions":["ap-guangzhou"],"api_key":"ak-12345678","api_secret":"sk-plain"}`
	rec := doSecretRequest(t, c, http.MethodPost, "/yCmdb/api/v1/secret/secrets", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.createReq == nil || svc.createReq.ApiKey != "ak-12345678" || len(svc.createReq.AllowRegions) != 1 {
		t.Fatalf("unexpected create request: %+v", svc.createReq)
	}
	var created secret.Secret
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %s", err)
	}
	if created.ApiSecret != "******" || strings.Contains(rec.Body.String(), "cipher-text") {
		t.Fatalf("api_secret should be desensitized, body = %s", rec.Body.String())
	}
}

func TestQuerySecret(t *testing.T) {
	svc := &fakeSecretService{}
	c := newSecretContainer(svc)

	rec := doSecretRequest(t, c, http.MethodGet, "/yCmdb/api/v1/secret/secrets?page_size=5&page_number=2&keywords=腾讯", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.queryReq == nil || svc.queryReq.PageSize != 5 || svc.queryReq.PageNumber != 2 || svc.queryReq.Keywords != "腾讯" {
		t.Fatalf("unexpected query request: %+v", svc.queryReq)
	}
}

func TestDescribeAndDeleteSecret(t *testing.T) {
	svc := &fakeSecretService{}
	c := newSecretContainer(svc)

	rec := doSecretRequest(t, c, http.MethodGet, "/yCmdb/api/v1/secret/secrets/sec-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("describe status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.describeReq == nil || svc.describeReq.Id != "sec-1" {
		t.Fatalf("unexpected describe request: %+v", svc.describeReq)
	}
	if strings.Contains(rec.Body.String(), "plain-text") {
		t.Fatalf("api_secret leaked in describe response: %s", rec.Body.String())
	}

	rec = doSecretRequest(t, c, http.MethodDelete, "/yCmdb/api/v1/secret/secrets/sec-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.deleteReq == nil || svc.deleteReq.Id != "sec-1" {
		t.Fatalf("unexpected delete request: %+v", svc.deleteReq)
	}
	if strings.Contains(rec.Body.String(), "plain-text") {
		t.Fatalf("api_secret leaked in delete response: %s", rec.Body.String())
	}
}

func TestListCredentialType(t *testing.T) {
	c := newSecretContainer(&fakeSecretService{})

	rec := doSecretRequest(t, c, http.MethodGet, "/yCmdb/api/v1/secret/credential_types", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "API_KEY") || !strings.Contains(body, "PASSWORD") {
		t.Fatalf("unexpected body: %s", body)
	}
}
