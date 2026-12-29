package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/eip"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveEIP(r *restful.Request, w *restful.Response) {
	ins := eip.NewDefaultEIP()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveEIP(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryEIP(r *restful.Request, w *restful.Response) {
	req, err := eip.NewQueryEIPRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryEIP(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeEIP(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("eip id required"))
		return
	}
	ins, err := h.service.DescribeEIP(r.Request.Context(), &eip.DescribeEIPRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteEIP(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("eip id required"))
		return
	}
	ins, err := h.service.DeleteEIP(r.Request.Context(), &eip.DeleteEIPRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
