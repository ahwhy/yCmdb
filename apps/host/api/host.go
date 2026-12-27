package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/host"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) CreateHost(r *restful.Request, w *restful.Response) {
	ins := host.NewDefaultHost()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveHost(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryHost(r *restful.Request, w *restful.Response) {
	req, err := host.NewQueryHostRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryHost(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeHost(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("host id required"))
		return
	}

	req := host.NewDescribeHostRequestWithID(id)
	ins, err := h.service.DescribeHost(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) PutHost(r *restful.Request, w *restful.Response) {
	h.updateHost(r, w, host.UpdateMode_PUT)
}

func (h *handler) PatchHost(r *restful.Request, w *restful.Response) {
	h.updateHost(r, w, host.UpdateMode_PATCH)
}

// updateHost PUT/PATCH 共用: 请求体为 UpdateHostData(information + describe)
func (h *handler) updateHost(r *restful.Request, w *restful.Response, mode host.UpdateMode) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("host id required"))
		return
	}

	req := host.NewUpdateHostRequest(id)
	req.UpdateMode = mode
	if err := apps.DecodeJSONBody(r, req.UpdateHostData); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.UpdateHost(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteHost(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("host id required"))
		return
	}

	req := host.NewDeleteHostRequestWithID(id)
	ins, err := h.service.DeleteHost(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
