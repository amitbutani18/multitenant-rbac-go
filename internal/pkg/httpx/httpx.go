// Package httpx binds requests and writes the standard error envelope.
package httpx

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/response"
	"go-multitenant-rbac/internal/platform/authctx"
)

func Error(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperrors.Error
	if !errors.As(err, &appErr) {
		zerolog.Ctx(r.Context()).Error().Err(err).Str("path", r.URL.Path).Msg("request failed")
	}
	response.Error(w, err)
}

func UUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		Error(w, r, apperrors.Validation("invalid "+name))
		return uuid.Nil, false
	}
	return id, true
}

func Principal(w http.ResponseWriter, r *http.Request) (authctx.Principal, bool) {
	principal, ok := authctx.From(r.Context())
	if !ok {
		Error(w, r, apperrors.Unauthorized("authentication required"))
		return authctx.Principal{}, false
	}
	return principal, true
}
