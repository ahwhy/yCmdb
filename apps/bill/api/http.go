package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/bill"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/bill) 与 mcenter 资源标识(resource)
const apiName = "bill"

var (
	h = &handler{}
)

type handler struct {
	service bill.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(bill.AppName)
	h.service = apps.GetGrpcApp(bill.AppName).(bill.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"账单管理"}

	ws.Route(ws.GET("/bills").To(h.QueryBill).
		Doc("查询按月聚合后的资源账单").
		Param(ws.QueryParameter("month", "账单月份, 格式 YYYY-MM").DataType("string")).
		Param(ws.QueryParameter("vendor", "云厂商, 如 TENCENT/HUAWEI; 注意受 proto 枚举限制, ALIYUN(0) 等价于不过滤").DataType("string")).
		Param(ws.QueryParameter("domain", "资源所属域").DataType("string")).
		Param(ws.QueryParameter("namespace", "资源所属空间").DataType("string")).
		Param(ws.QueryParameter("env", "资源所属环境").DataType("string")).
		Param(ws.QueryParameter("account_id", "云账号ID").DataType("string")).
		Param(ws.QueryParameter("region_code", "地域编码").DataType("string")).
		Param(ws.QueryParameter("product_code", "产品编码").DataType("string")).
		Param(ws.QueryParameter("instance_id", "实例ID").DataType("string")).
		Param(ws.QueryParameter("tags", "标签过滤, 格式 key=value[,key=value]").DataType("string")).
		Param(ws.QueryParameter("page_size", "分页大小").DataType("integer")).
		Param(ws.QueryParameter("page_number", "页码").DataType("integer")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(bill.BillSet{}).
		Returns(200, "OK", bill.BillSet{}))

	ws.Route(ws.POST("/bills/confirm").To(h.ConfirmBill).
		Doc("确认账单: 清理同厂商同月份的旧聚合数据, 将任务原始账单按资源聚合并回填资源域信息, 请求体 {\"task_id\": \"...\"}").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Update.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(bill.ConfirmBillRequest{}).
		Writes(bill.BillSet{}).
		Returns(200, "OK", bill.BillSet{}))

	ws.Route(ws.DELETE("/bills").To(h.DeleteBill).
		Doc("删除某个同步任务产生的原始账单与聚合账单").
		Param(ws.QueryParameter("task_id", "同步任务ID").DataType("string").Required(true)).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(bill.BillSet{}).
		Returns(200, "OK", bill.BillSet{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
