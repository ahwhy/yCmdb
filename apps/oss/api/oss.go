package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/oss"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveOSS(r *restful.Request, w *restful.Response) {
	ins := oss.NewDefaultOSS()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveOSS(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryOSS(r *restful.Request, w *restful.Response) {
	req, err := oss.NewQueryOSSRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryOSS(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeOSS(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("oss id required"))
		return
	}
	ins, err := h.service.DescribeOSS(r.Request.Context(), &oss.DescribeOSSRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteOSS(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("oss id required"))
		return
	}
	ins, err := h.service.DeleteOSS(r.Request.Context(), &oss.DeleteOSSRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
