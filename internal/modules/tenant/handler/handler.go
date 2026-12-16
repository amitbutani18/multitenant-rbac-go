// Package handler exposes platform tenant routes.
package handler

import (
	"net/http"

	"go-multitenant-rbac/internal/modules/tenant/dto"
	"go-multitenant-rbac/internal/modules/tenant/service"
	usersvc "go-multitenant-rbac/internal/modules/user/service"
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
	in := service.CreateInput{Name: req.Name, Code: req.Code}
	if req.Admin != nil {
		in.Admin = &usersvc.CreateInput{Name: req.Admin.Name, Email: req.Admin.Email, Password: req.Admin.Password}
	}
	tenant, err := h.svc.Create(r.Context(), principal.UserID, in, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Tenant created", tenant)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	query, err := pagination.Parse(r, map[string]struct{}{"name": {}, "code": {}, "created_at": {}}, "created_at")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items, total, err := h.svc.List(r.Context(), query)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.Page(w, "Operation successful", items, pagination.Meta(query, total))
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	tenant, err := h.svc.Get(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Operation successful", tenant)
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
	tenant, err := h.svc.Update(r.Context(), principal.UserID, id, req.Name, req.Code, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Tenant updated", tenant)
}

func (h *Handler) SetStatus(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	var req dto.StatusRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	tenant, err := h.svc.SetStatus(r.Context(), principal.UserID, id, req.Status, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Tenant status updated", tenant)
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	var req dto.MemberRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	member, err := h.svc.AddMember(r.Context(), principal.UserID, id, usersvc.CreateInput{
		Name: req.Name, Email: req.Email, Password: req.Password,
	}, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Member added", member)
}
