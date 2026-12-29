package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/disk"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveDisk(r *restful.Request, w *restful.Response) {
	ins := disk.NewDefaultDisk()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveDisk(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryDisk(r *restful.Request, w *restful.Response) {
	req, err := disk.NewQueryDiskRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryDisk(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeDisk(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("disk id required"))
		return
	}
	ins, err := h.service.DescribeDisk(r.Request.Context(), &disk.DescribeDiskRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteDisk(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("disk id required"))
		return
	}
	ins, err := h.service.DeleteDisk(r.Request.Context(), &disk.DeleteDiskRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
