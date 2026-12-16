// Package handler exposes tenant user routes.
package handler

import (
	"net/http"

	"go-multitenant-rbac/internal/modules/user/dto"
	"go-multitenant-rbac/internal/modules/user/service"
	"go-multitenant-rbac/internal/pkg/httpx"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/pkg/response"
	"go-multitenant-rbac/internal/pkg/validator"
	"go-multitenant-rbac/internal/platform/requestmeta"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	var req dto.CreateRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	member, err := h.svc.Create(r.Context(), principal.TenantID, principal.UserID, service.CreateInput{
		Name: req.Name, Email: req.Email, Password: req.Password,
	}, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, "User created", member)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	query, err := pagination.Parse(r, map[string]struct{}{"name": {}, "email": {}, "created_at": {}}, "created_at")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items, query, total, err := h.svc.List(r.Context(), principal.TenantID, query)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.Page(w, "Operation successful", items, pagination.Meta(query, total))
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	member, err := h.svc.Get(r.Context(), principal.TenantID, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Operation successful", member)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	var req dto.UpdateRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	member, err := h.svc.Update(r.Context(), principal.TenantID, principal.UserID, id, req.Name, req.Status, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "User updated", member)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), principal.TenantID, principal.UserID, id, requestmeta.From(r.Context())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "User deleted", map[string]bool{"deleted": true})
}

func (h *Handler) Restore(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	member, err := h.svc.Restore(r.Context(), principal.TenantID, principal.UserID, id, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "User restored", member)
}
