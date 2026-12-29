package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/slb"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveSLB(r *restful.Request, w *restful.Response) {
	ins := slb.NewDefaultSLB()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveSLB(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QuerySLB(r *restful.Request, w *restful.Response) {
	req, err := slb.NewQuerySLBRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QuerySLB(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeSLB(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("slb id required"))
		return
	}
	ins, err := h.service.DescribeSLB(r.Request.Context(), &slb.DescribeSLBRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteSLB(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("slb id required"))
		return
	}
	ins, err := h.service.DeleteSLB(r.Request.Context(), &slb.DeleteSLBRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
