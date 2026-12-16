// Package health exposes liveness and readiness endpoints.
package health

import (
	"context"
	"net/http"
	"time"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/response"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type Check struct {
	Name string
	Ping Pinger
}

type Handler struct {
	checks []Check
}

func NewHandler(checks ...Check) *Handler {
	return &Handler{checks: checks}
}

func (h *Handler) Liveness(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, "ok", map[string]string{"status": "up"})
}

func (h *Handler) Readiness(w http.ResponseWriter, r *http.Request) {
	if len(h.checks) == 0 {
		response.Error(w, apperrors.Unavailable("service unavailable", nil))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := make(map[string]string, len(h.checks))
	for _, check := range h.checks {
		if check.Ping == nil {
			response.Error(w, apperrors.Unavailable(check.Name+" unavailable", nil))
			return
		}
		if err := check.Ping.Ping(ctx); err != nil {
			response.Error(w, apperrors.Unavailable(check.Name+" unavailable", err))
			return
		}
		status[check.Name] = "up"
	}
	response.JSON(w, http.StatusOK, "ready", status)
}
