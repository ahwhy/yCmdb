package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/bill"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) QueryBill(r *restful.Request, w *restful.Response) {
	req, err := bill.NewQueryBillRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest("new query bill request error, %s", err))
		return
	}

	set, err := h.service.QueryBill(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) ConfirmBill(r *restful.Request, w *restful.Response) {
	req := bill.NewConfirmBillRequest("")
	if err := apps.DecodeJSONBody(r, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.TaskId == "" {
		response.Failed(w, exception.NewBadRequest("task_id required"))
		return
	}

	set, err := h.service.ConfirmBill(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DeleteBill(r *restful.Request, w *restful.Response) {
	taskID := r.QueryParameter("task_id")
	if taskID == "" {
		response.Failed(w, exception.NewBadRequest("task_id required"))
		return
	}

	req := bill.NewDeleteBillRequest(taskID)
	set, err := h.service.DeleteBill(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}
