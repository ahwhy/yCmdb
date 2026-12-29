package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/disk"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/disk) 与 mcenter 资源标识(resource)
const apiName = "disk"

var (
	h = &handler{}
)

type handler struct {
	service disk.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(disk.AppName)
	h.service = apps.GetGrpcApp(disk.AppName).(disk.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"云盘管理"}
	idParam := ws.PathParameter("id", "云盘资源ID").DataType("string")

	ws.Route(ws.POST("/disks").To(h.SaveDisk).
		Doc("保存(创建/更新)云盘信息").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(disk.Disk{}).
		Writes(disk.Disk{}).
		Returns(200, "OK", disk.Disk{}))

	ws.Route(ws.GET("/disks").To(h.QueryDisk).
		Doc("查询云盘列表, 支持 page_size/page_number/keywords/vendor 参数").
		Param(ws.QueryParameter("page_size", "分页大小(默认 20, 最大 200)").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码, 从 1 开始").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字, 匹配资源名称/ID/公网私网 IP").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商: ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(disk.DiskSet{}).
		Returns(200, "OK", disk.DiskSet{}))

	ws.Route(ws.GET("/disks/{id}").To(h.DescribeDisk).
		Doc("查询云盘详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(disk.Disk{}).
		Returns(200, "OK", disk.Disk{}))

	ws.Route(ws.DELETE("/disks/{id}").To(h.DeleteDisk).
		Doc("删除云盘(软删除)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(disk.Disk{}).
		Returns(200, "OK", disk.Disk{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
