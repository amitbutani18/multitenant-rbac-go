// Package handler exposes tenant role routes.
package handler

import (
	"net/http"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/modules/role/dto"
	"go-multitenant-rbac/internal/modules/role/service"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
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
	var req dto.WriteRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	role, err := h.svc.Create(r.Context(), principal.TenantID, principal.UserID, service.CreateInput{Name: req.Name, Description: req.Description}, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Role created", role)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	query, err := pagination.Parse(r, map[string]struct{}{"name": {}, "created_at": {}}, "created_at")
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

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	role, err := h.svc.Get(r.Context(), principal.TenantID, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Operation successful", role)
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
	var req dto.WriteRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	role, err := h.svc.Update(r.Context(), principal.TenantID, principal.UserID, id, service.CreateInput{Name: req.Name, Description: req.Description}, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Role updated", role)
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
	response.JSON(w, http.StatusOK, "Role deleted", map[string]bool{"deleted": true})
}

func (h *Handler) ListForUser(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	roles, err := h.svc.ListForUser(r.Context(), principal.TenantID, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Operation successful", roles)
}

func (h *Handler) Assign(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	id, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	var req dto.AssignRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	roleIDs, err := parseIDs(req.RoleIDs)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	roles, err := h.svc.Assign(r.Context(), principal.TenantID, principal.UserID, id, roleIDs, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Roles assigned", roles)
}

func (h *Handler) Remove(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	userID, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	roleID, ok := httpx.UUID(w, r, "roleId")
	if !ok {
		return
	}
	if err := h.svc.Remove(r.Context(), principal.TenantID, principal.UserID, userID, roleID, requestmeta.From(r.Context())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Role removed", map[string]bool{"removed": true})
}

func parseIDs(values []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, apperrors.Validation("role_ids must contain UUIDs")
		}
		ids = append(ids, id)
	}
	return ids, nil
}
