package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/eip"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/eip) 与 mcenter 资源标识(resource)
const apiName = "eip"

var (
	h = &handler{}
)

type handler struct {
	service eip.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(eip.AppName)
	h.service = apps.GetGrpcApp(eip.AppName).(eip.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"弹性公网IP管理"}
	idParam := ws.PathParameter("id", "EIP 资源ID").DataType("string")

	ws.Route(ws.POST("/eips").To(h.SaveEIP).
		Doc("保存(创建/更新)弹性公网IP信息").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(eip.EIP{}).
		Writes(eip.EIP{}).
		Returns(200, "OK", eip.EIP{}))

	ws.Route(ws.GET("/eips").To(h.QueryEIP).
		Doc("查询弹性公网IP列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(eip.EIPSet{}).
		Returns(200, "OK", eip.EIPSet{}))

	ws.Route(ws.GET("/eips/{id}").To(h.DescribeEIP).
		Doc("查询弹性公网IP详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(eip.EIP{}).
		Returns(200, "OK", eip.EIP{}))

	ws.Route(ws.DELETE("/eips/{id}").To(h.DeleteEIP).
		Doc("删除弹性公网IP(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(eip.EIP{}).
		Returns(200, "OK", eip.EIP{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
