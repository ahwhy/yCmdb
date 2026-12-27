package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/rds"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/rds) 与 mcenter 资源标识(resource)
const apiName = "rds"

var (
	h = &handler{}
)

type handler struct {
	service rds.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(rds.AppName)
	h.service = apps.GetGrpcApp(rds.AppName).(rds.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"RDS 管理"}

	ws.Route(ws.POST("/rds").To(h.SaveRDS).
		Doc("保存(创建/更新) RDS 实例信息").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(rds.RDS{}).
		Writes(rds.RDS{}).
		Returns(200, "OK", rds.RDS{}))

	ws.Route(ws.GET("/rds").To(h.QueryRDS).
		Doc("查询 RDS 实例列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(rds.RDSSet{}).
		Returns(200, "OK", rds.RDSSet{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
