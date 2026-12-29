package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/oss"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/oss) 与 mcenter 资源标识(resource)
const apiName = "oss"

var (
	h = &handler{}
)

type handler struct {
	service oss.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(oss.AppName)
	h.service = apps.GetGrpcApp(oss.AppName).(oss.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"对象存储管理"}
	idParam := ws.PathParameter("id", "OSS 资源ID").DataType("string")

	ws.Route(ws.POST("/oss").To(h.SaveOSS).
		Doc("保存(创建/更新) OSS Bucket 信息").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(oss.OSS{}).
		Writes(oss.OSS{}).
		Returns(200, "OK", oss.OSS{}))

	ws.Route(ws.GET("/oss").To(h.QueryOSS).
		Doc("查询 OSS Bucket 列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(oss.OSSSet{}).
		Returns(200, "OK", oss.OSSSet{}))

	ws.Route(ws.GET("/oss/{id}").To(h.DescribeOSS).
		Doc("查询 OSS Bucket 详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(oss.OSS{}).
		Returns(200, "OK", oss.OSS{}))

	ws.Route(ws.DELETE("/oss/{id}").To(h.DeleteOSS).
		Doc("删除 OSS Bucket(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(oss.OSS{}).
		Returns(200, "OK", oss.OSS{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
