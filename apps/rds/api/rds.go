package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/rds"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveRDS(r *restful.Request, w *restful.Response) {
	ins := rds.NewDefaultRDS()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveRDS(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryRDS(r *restful.Request, w *restful.Response) {
	req, err := rds.NewQueryRDSRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryRDS(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}
