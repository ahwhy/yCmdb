package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/domain"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/domain) 与 mcenter 资源标识(resource)
const apiName = "domain"

var (
	h = &handler{}
)

type handler struct {
	service domain.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(domain.AppName)
	h.service = apps.GetGrpcApp(domain.AppName).(domain.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"域名管理"}
	idParam := ws.PathParameter("id", "域名资源ID").DataType("string")

	ws.Route(ws.POST("/domains").To(h.SaveDomain).
		Doc("保存(创建/更新)域名信息, 请求体包含 resource/describe/records").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(domain.Domain{}).
		Writes(domain.Domain{}).
		Returns(200, "OK", domain.Domain{}))

	ws.Route(ws.GET("/domains").To(h.QueryDomain).
		Doc("查询域名列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(domain.DomainSet{}).
		Returns(200, "OK", domain.DomainSet{}))

	ws.Route(ws.GET("/domains/{id}").To(h.DescribeDomain).
		Doc("查询域名详情(含解析记录)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(domain.Domain{}).
		Returns(200, "OK", domain.Domain{}))

	ws.Route(ws.DELETE("/domains/{id}").To(h.DeleteDomain).
		Doc("删除域名(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(domain.Domain{}).
		Returns(200, "OK", domain.Domain{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
