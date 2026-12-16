// Package handler exposes the tenant audit log.
package handler

import (
	"net/http"

	"go-multitenant-rbac/internal/modules/audit/service"
	"go-multitenant-rbac/internal/pkg/httpx"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/pkg/response"
)

// Handler serves audit reads. There is no write, update, or delete route.
type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	query, err := pagination.Parse(r, map[string]struct{}{"created_at": {}}, "created_at")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items, total, err := h.svc.List(r.Context(), principal.TenantID, query)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.Page(w, "Operation successful", items, pagination.Meta(query, total))
}
