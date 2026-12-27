package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/resource"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/resource) 与 mcenter 资源标识(resource)
const apiName = "resource"

var (
	h = &handler{}
)

type handler struct {
	service resource.Service
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(resource.AppName)
	h.service = apps.GetGrpcApp(resource.AppName).(resource.Service)

	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"资源检索"}

	searchBuilder := ws.GET("/search").To(h.SearchResource).
		Doc("检索资源, 支持按域/空间/环境/厂商/资源类型/使用方式/状态/标签/关键字过滤").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Reads(resource.SearchRequest{}).
		Writes(resource.ResourceSet{}).
		Returns(200, "OK", resource.ResourceSet{})
	for _, p := range searchQueryParams(ws) {
		searchBuilder.Param(p)
	}
	ws.Route(searchBuilder)

	// 资源发现(供 Prometheus 抓取目标, 需要携带 mcenter 签发的 Token)
	discoveryBuilder := ws.GET("/discovery/prometheus").To(h.DiscoveryPrometheus).
		Doc("监控发现(Prometheus), 返回携带 prometheus.io/<name>/enabled=true 标签的资源目标").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, "prometheus_resource").
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Reads(resource.SearchRequest{}).
		Writes([]resource.PrometheusTarget{}).
		Returns(200, "OK", []resource.PrometheusTarget{})
	for _, p := range searchQueryParams(ws) {
		discoveryBuilder.Param(p)
	}
	ws.Route(discoveryBuilder)
}

func searchQueryParams(ws *restful.WebService) []*restful.Parameter {
	return []*restful.Parameter{
		ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer"),
		ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer"),
		ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string"),
		ws.QueryParameter("domain", "资源所属域").DataType("string"),
		ws.QueryParameter("namespace", "资源所属空间").DataType("string"),
		ws.QueryParameter("env", "资源所属环境").DataType("string"),
		ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string"),
		ws.QueryParameter("resource_type", "资源类型: HOST/RDS/BILL 等(兼容别名 type)").DataType("string"),
		ws.QueryParameter("usage_mode", "使用方式: SHARED/MONOPOLY").DataType("string"),
		ws.QueryParameter("status", "资源状态, 如 Running").DataType("string"),
		ws.QueryParameter("owner", "资源所属账号").DataType("string"),
		ws.QueryParameter("tag", "标签过滤, 支持 = != =~ !~ 与 .* 通配, 多个条件用 & 连接, 如 env=prod&team=.*data").DataType("string"),
		ws.QueryParameter("with_tags", "是否返回标签, 传 true 时返回").DataType("string"),
	}
}

func init() {
	apps.RegistryRESTfulApp(h)
}
