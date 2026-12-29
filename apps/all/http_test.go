package all_test

import (
	"reflect"
	"testing"

	"github.com/ahwhy/yCmdb/apps"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcenter/apps/endpoint"
	"github.com/infraboard/mcube/http/label"
)

// wantRoute 描述一条路由期望的 mcenter 元数据
type wantRoute struct {
	method     string
	path       string
	resource   string
	action     string
	auth       bool
	permission bool
}

type wantApp struct {
	name   string
	routes []wantRoute
}

// 各模块 RESTful 路由与鉴权元数据清单。
// Auth=Enable 的路由由 mcenter RestfulServerInterceptor 校验 AccessToken,
// Permission=Enable 的路由在 Token 合法的基础上再做 RBAC 校验。
var wantApps = []wantApp{
	{
		name: "resource",
		routes: []wantRoute{
			{"GET", "/search", "resource", "list", true, false},
			{"GET", "/discovery/prometheus", "prometheus_resource", "list", true, false},
		},
	},
	{
		name: "host",
		routes: []wantRoute{
			{"POST", "/hosts", "host", "create", true, true},
			{"GET", "/hosts", "host", "list", true, true},
			{"GET", "/hosts/{id}", "host", "get", true, true},
			{"PUT", "/hosts/{id}", "host", "update", true, true},
			{"PATCH", "/hosts/{id}", "host", "update", true, true},
			{"DELETE", "/hosts/{id}", "host", "delete", true, true},
		},
	},
	{
		name: "secret",
		routes: []wantRoute{
			{"POST", "/secrets", "secret", "create", true, true},
			{"GET", "/secrets", "secret", "list", true, true},
			{"GET", "/secrets/{id}", "secret", "get", true, true},
			{"DELETE", "/secrets/{id}", "secret", "delete", true, true},
			// 枚举字典只要求有效 Token, 不做 RBAC 判定
			{"GET", "/credential_types", "secret", "list", true, false},
		},
	},
	{
		name: "task",
		routes: []wantRoute{
			{"POST", "/tasks", "task", "create", true, true},
			{"GET", "/tasks", "task", "list", true, true},
			{"GET", "/tasks/{id}", "task", "get", true, true},
			{"GET", "/tasks/{id}/records", "task", "get", true, true},
		},
	},
	{
		name: "rds",
		routes: []wantRoute{
			{"POST", "/rds", "rds", "create", true, true},
			{"GET", "/rds", "rds", "list", true, true},
		},
	},
	{
		name: "disk",
		routes: []wantRoute{
			{"POST", "/disks", "disk", "create", true, true},
			{"GET", "/disks", "disk", "list", true, true},
			{"GET", "/disks/{id}", "disk", "get", true, true},
			{"DELETE", "/disks/{id}", "disk", "delete", true, true},
		},
	},
	{
		name: "domain",
		routes: []wantRoute{
			{"POST", "/domains", "domain", "create", true, true},
			{"GET", "/domains", "domain", "list", true, true},
			{"GET", "/domains/{id}", "domain", "get", true, true},
			{"DELETE", "/domains/{id}", "domain", "delete", true, true},
		},
	},
	{
		name: "eip",
		routes: []wantRoute{
			{"POST", "/eips", "eip", "create", true, true},
			{"GET", "/eips", "eip", "list", true, true},
			{"GET", "/eips/{id}", "eip", "get", true, true},
			{"DELETE", "/eips/{id}", "eip", "delete", true, true},
		},
	},
	{
		name: "oss",
		routes: []wantRoute{
			{"POST", "/oss", "oss", "create", true, true},
			{"GET", "/oss", "oss", "list", true, true},
			{"GET", "/oss/{id}", "oss", "get", true, true},
			{"DELETE", "/oss/{id}", "oss", "delete", true, true},
		},
	},
	{
		name: "slb",
		routes: []wantRoute{
			{"POST", "/slbs", "slb", "create", true, true},
			{"GET", "/slbs", "slb", "list", true, true},
			{"GET", "/slbs/{id}", "slb", "get", true, true},
			{"DELETE", "/slbs/{id}", "slb", "delete", true, true},
		},
	},
	{
		name: "bill",
		routes: []wantRoute{
			{"GET", "/bills", "bill", "list", true, true},
			{"POST", "/bills/confirm", "bill", "update", true, true},
			{"DELETE", "/bills", "bill", "delete", true, true},
		},
	},
}

func TestRESTfulRouteMetadata(t *testing.T) {
	for _, want := range wantApps {
		app := apps.GetRESTfulApp(want.name)
		if app.Name() != want.name {
			t.Fatalf("app name = %q, want %q", app.Name(), want.name)
		}
		if app.Version() != "v1" {
			t.Fatalf("app %s version = %q, want v1", want.name, app.Version())
		}

		ws := new(restful.WebService)
		app.Registry(ws)

		got := map[string]restful.Route{}
		for _, r := range ws.Routes() {
			got[r.Method+" "+r.Path] = r
		}
		if len(got) != len(want.routes) {
			t.Fatalf("app %s has %d routes, want %d", want.name, len(got), len(want.routes))
		}

		for _, wr := range want.routes {
			key := wr.method + " " + wr.path
			r, ok := got[key]
			if !ok {
				t.Fatalf("app %s route %s not found", want.name, key)
			}
			if r.Doc == "" {
				t.Errorf("app %s route %s missing Doc", want.name, key)
			}
			if r.Operation == "" {
				t.Errorf("app %s route %s missing Operation", want.name, key)
			}

			// 直接使用 mcenter 的解析逻辑, 确保中间件看到的元数据与期望一致
			entry := endpoint.NewEntryFromRestRoute(r)
			if entry.Resource != wr.resource {
				t.Errorf("route %s resource = %q, want %q", key, entry.Resource, wr.resource)
			}
			if entry.Labels[label.Action] != wr.action {
				t.Errorf("route %s action = %q, want %q", key, entry.Labels[label.Action], wr.action)
			}
			if entry.AuthEnable != wr.auth {
				t.Errorf("route %s auth = %v, want %v", key, entry.AuthEnable, wr.auth)
			}
			if entry.PermissionEnable != wr.permission {
				t.Errorf("route %s permission = %v, want %v", key, entry.PermissionEnable, wr.permission)
			}
			if entry.UniquePath() == "" {
				t.Errorf("route %s has empty unique path", key)
			}
		}
	}
}

func TestLoadRESTfulAppPaths(t *testing.T) {
	c := restful.NewContainer()
	apps.LoadRESTfulApp("/yCmdb/api", c)

	got := map[string]int{}
	hasRootFallback := false
	for _, ws := range c.RegisteredWebServices() {
		if ws.RootPath() == "/" {
			hasRootFallback = true
			continue
		}
		got[ws.RootPath()] = len(ws.Routes())
	}
	if !hasRootFallback {
		t.Fatalf("missing root fallback webservice")
	}

	want := map[string]int{}
	for _, app := range wantApps {
		want["/yCmdb/api/v1/"+app.name] = len(app.routes)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("registered webservices = %v, want %v", got, want)
	}
}
