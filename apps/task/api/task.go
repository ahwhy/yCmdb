package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/task"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) CreateTask(r *restful.Request, w *restful.Response) {
	req := task.NewCreateTaskRequst()
	if err := apps.DecodeJSONBody(r, req); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.CreatTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryTask(r *restful.Request, w *restful.Response) {
	req, err := task.NewQueryTaskRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeTask(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("task id required"))
		return
	}

	req := task.NewDescribeTaskRequestWithId(id)
	ins, err := h.service.DescribeTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryTaskRecord(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("task id required"))
		return
	}

	req := task.NewQueryTaskRecordRequest(id)
	ins, err := h.service.QueryTaskRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
