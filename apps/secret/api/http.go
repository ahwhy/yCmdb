package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/secret"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/label"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// apiName 同时作为 RESTful 路由前缀(/yCmdb/api/v1/secret) 与 mcenter 资源标识(resource)
const apiName = "secret"

var (
	h = &handler{}
)

type handler struct {
	service secret.ServiceServer
	log     logger.Logger
}

func (h *handler) Config() error {
	h.log = zap.L().Named(secret.AppName)
	h.service = apps.GetGrpcApp(secret.AppName).(secret.ServiceServer)
	return nil
}

func (h *handler) Name() string {
	return apiName
}

func (h *handler) Version() string {
	return "v1"
}

func (h *handler) Registry(ws *restful.WebService) {
	tags := []string{"凭证管理"}
	idParam := ws.PathParameter("id", "凭证ID").DataType("string")

	ws.Route(ws.POST("/secrets").To(h.CreateSecret).
		Doc("创建凭证").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Create.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Reads(secret.CreateSecretRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.GET("/secrets").To(h.QuerySecret).
		Doc("查询凭证列表(api_secret 脱敏)").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(secret.SecretSet{}).
		Returns(200, "OK", secret.SecretSet{}))

	ws.Route(ws.GET("/secrets/{id}").To(h.DescribeSecret).
		Doc("查询凭证详情(api_secret 脱敏)").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Get.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.DELETE("/secrets/{id}").To(h.DeleteSecret).
		Doc("删除凭证").
		Param(idParam).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.Delete.Value()).
		Metadata(label.Auth, label.Enable).
		Metadata(label.Permission, label.Enable).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	// 枚举字典接口: 仅要求有效 Token, 不参与 RBAC 权限判定(与原 DisablePermission 语义一致)
	ws.Route(ws.GET("/credential_types").To(h.ListCredentialType).
		Doc("凭证类型枚举").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(label.Resource, h.Name()).
		Metadata(label.Action, label.List.Value()).
		Metadata(label.Auth, label.Enable).
		Writes([]secret.CrendentialType{}).
		Returns(200, "OK", []secret.CrendentialType{}))
}

func init() {
	apps.RegistryRESTfulApp(h)
}
