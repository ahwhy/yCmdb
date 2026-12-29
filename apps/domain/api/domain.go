package api

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/domain"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/restful/response"
)

func (h *handler) SaveDomain(r *restful.Request, w *restful.Response) {
	ins := domain.NewDefaultDomain()
	if err := apps.DecodeJSONBody(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.service.SaveDomain(r.Request.Context(), ins)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) QueryDomain(r *restful.Request, w *restful.Response) {
	req, err := domain.NewQueryDomainRequestFromHTTP(r.Request)
	if err != nil {
		response.Failed(w, exception.NewBadRequest(err.Error()))
		return
	}
	set, err := h.service.QueryDomain(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *handler) DescribeDomain(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("domain id required"))
		return
	}
	ins, err := h.service.DescribeDomain(r.Request.Context(), &domain.DescribeDomainRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *handler) DeleteDomain(r *restful.Request, w *restful.Response) {
	id := r.PathParameter("id")
	if id == "" {
		response.Failed(w, exception.NewBadRequest("domain id required"))
		return
	}
	ins, err := h.service.DeleteDomain(r.Request.Context(), &domain.DeleteDomainRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}
