// Package handler exposes authentication routes.
package handler

import (
	"net/http"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/modules/auth/dto"
	"go-multitenant-rbac/internal/modules/auth/service"
	"go-multitenant-rbac/internal/pkg/httpx"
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

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	user, err := h.svc.Register(r.Context(), req.Name, req.Email, req.Password, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, "User registered", dto.UserResponse{
		ID: user.ID.String(), Name: user.Name, Email: user.Email, Status: user.Status,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := h.svc.Login(r.Context(), req.Email, req.Password, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Login successful", session)
}

func (h *Handler) SelectTenant(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	var req dto.SelectTenantRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := h.svc.SelectTenant(r.Context(), principal.UserID, tenantID, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Tenant selected", session)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := h.svc.Refresh(r.Context(), req.RefreshToken, requestmeta.From(r.Context()))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Token refreshed", session)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, ok := httpx.Principal(w, r)
	if !ok {
		return
	}
	var req dto.RefreshRequest
	if err := validator.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.svc.Logout(r.Context(), principal, req.RefreshToken, requestmeta.From(r.Context())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, "Logged out", map[string]bool{"revoked": true})
}
