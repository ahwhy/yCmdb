package api

import (
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/utils"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) ListCredentialType(r *restful.Request, w *restful.Response) {
	resp := []utils.EnumDescribe{
		{Value: secret.CrendentialType_API_KEY.String(), Describe: "API凭证"},
		{Value: secret.CrendentialType_PASSWORD.String(), Describe: "用户名密码"},
	}

	response.Success(w, resp)
}
