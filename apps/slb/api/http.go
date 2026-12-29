package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/slb"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/slb) 与 mcenter 资源标识(resource)
const apiName = "slb"

var (
	h = &handler{}
)

type handler struct {
	service slb.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(slb.AppName)
	h.service = apps.GetGrpcApp(slb.AppName).(slb.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"负载均衡管理"}
	idParam := ws.PathParameter("id", "SLB 资源ID").DataType("string")

	ws.Route(ws.POST("/slbs").To(h.SaveSLB).
		Doc("保存(创建/更新)负载均衡信息").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(slb.SLB{}).
		Writes(slb.SLB{}).
		Returns(200, "OK", slb.SLB{}))

	ws.Route(ws.GET("/slbs").To(h.QuerySLB).
		Doc("查询负载均衡列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(slb.SLBSet{}).
		Returns(200, "OK", slb.SLBSet{}))

	ws.Route(ws.GET("/slbs/{id}").To(h.DescribeSLB).
		Doc("查询负载均衡详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(slb.SLB{}).
		Returns(200, "OK", slb.SLB{}))

	ws.Route(ws.DELETE("/slbs/{id}").To(h.DeleteSLB).
		Doc("删除负载均衡(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(slb.SLB{}).
		Returns(200, "OK", slb.SLB{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
