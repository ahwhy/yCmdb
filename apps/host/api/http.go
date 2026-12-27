package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/host"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/host) 与 mcenter 资源标识(resource)
const apiName = "host"

var (
	h = &handler{}
)

type handler struct {
	service host.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(host.AppName)
	// 复用 gRPC 服务实现, 避免 HTTP 层重复写业务逻辑
	h.service = apps.GetGrpcApp(host.AppName).(host.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"主机管理"}
	idParam := ws.PathParameter("id", "主机ID").DataType("string")

	ws.Route(ws.POST("/hosts").To(h.CreateHost).
		Doc("创建主机").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(host.Host{}).
		Writes(host.Host{}).
		Returns(200, "OK", host.Host{}))

	ws.Route(ws.GET("/hosts").To(h.QueryHost).
		Doc("查询主机列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(host.HostSet{}).
		Returns(200, "OK", host.HostSet{}))

	ws.Route(ws.GET("/hosts/{id}").To(h.DescribeHost).
		Doc("查询主机详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(host.Host{}).
		Returns(200, "OK", host.Host{}))

	ws.Route(ws.PUT("/hosts/{id}").To(h.PutHost).
		Doc("全量更新主机信息, 请求体 {\"spec\":{...},\"describe\":{...}}").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Update.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(host.UpdateHostData{}).
		Writes(host.Host{}).
		Returns(200, "OK", host.Host{}))

	ws.Route(ws.PATCH("/hosts/{id}").To(h.PatchHost).
		Doc("局部更新主机信息, 仅更新请求体中出现的字段").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Update.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(host.UpdateHostData{}).
		Writes(host.Host{}).
		Returns(200, "OK", host.Host{}))

	ws.Route(ws.DELETE("/hosts/{id}").To(h.DeleteHost).
		Doc("删除主机(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(host.Host{}).
		Returns(200, "OK", host.Host{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
