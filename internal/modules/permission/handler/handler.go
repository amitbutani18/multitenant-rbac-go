// Package handler exposes permission catalog and role-permission routes.
package handler

import (
	"net/http"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/modules/permission/dto"
	"go-multitenant-rbac/internal/modules/permission/service"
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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	query, err := pagination.Parse(r, map[string]struct{}{"resource": {}, "created_at": {}}, "created_at")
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

func (h *Handler) Grant(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	roleID, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	var req dto.GrantRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	ids := make([]uuid.UUID, 0, len(req.PermissionIDs))
	for _, value := range req.PermissionIDs {
		id, err := uuid.Parse(value)
		if err != nil {
			httpx.Error(w, r, apperrors.Validation("permission_ids must contain UUIDs"))
			return
		}
		ids = append(ids, id)
	}
	permissions, err := h.svc.Grant(r.Context(), principal.TenantID, principal.UserID, roleID, ids, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Permissions granted", permissions)
}

func (h *Handler) ListForRole(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	roleID, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	permissions, err := h.svc.ListForRole(r.Context(), principal.TenantID, roleID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Operation successful", permissions)
}

func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	roleID, ok := httpx.UUID(w, r, "id")
	if !ok {
		return
	}
	permissionID, ok := httpx.UUID(w, r, "permissionId")
	if !ok {
		return
	}
	if err := h.svc.Revoke(r.Context(), principal.TenantID, principal.UserID, roleID, permissionID, requestmeta.From(r.Context())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Permission revoked", map[string]bool{"revoked": true})
}
