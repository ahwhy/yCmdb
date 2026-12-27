package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/task"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/task) 与 mcenter 资源标识(resource)
const apiName = "task"

var (
	h = &handler{}
)

type handler struct {
	service task.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(task.AppName)
	h.service = apps.GetGrpcApp(task.AppName).(task.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"任务管理"}
	idParam := ws.PathParameter("id", "任务ID").DataType("string")

	ws.Route(ws.POST("/tasks").To(h.CreateTask).
		Doc("创建资源同步任务(异步执行)").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(task.CreateTaskRequst{}).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	ws.Route(ws.GET("/tasks").To(h.QueryTask).
		Doc("查询任务列表, 支持 page_size/page_number/keywords/resource_type 参数").
		Param(ws.QueryParameter("page_size", "分页大小").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码").DataType("integer")).
		Param(ws.QueryParameter("keywords", "关键字").DataType("string")).
		Param(ws.QueryParameter("resource_type", "资源类型枚举, 如 HOST/RDS/BILL").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(task.TaskSet{}).
		Returns(200, "OK", task.TaskSet{}))

	ws.Route(ws.GET("/tasks/{id}").To(h.DescribeTask).
		Doc("查询任务详情").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	ws.Route(ws.GET("/tasks/{id}/records").To(h.QueryTaskRecord).
		Doc("查询任务同步记录").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(task.RecordSet{}).
		Returns(200, "OK", task.RecordSet{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
