package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/jwt"
	"go-multitenant-rbac/internal/pkg/response"
	"go-multitenant-rbac/internal/platform/authctx"
)

type Denylist func(ctx context.Context, jti string) error

type Validator func(ctx context.Context, claims jwt.Claims) (authctx.Principal, error)

type PermissionChecker func(ctx context.Context, tenantID, userID uuid.UUID, code string) (bool, error)

// The tenant, when required, comes from the token rather than the request.
func Authenticate(tokens *jwt.Manager, denylist Denylist, typ string, validate Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearer(r)
			if !ok {
				response.Error(w, apperrors.Unauthorized("authentication required"))
				return
			}
			claims, err := tokens.Parse(raw, typ)
			if err != nil {
				response.Error(w, apperrors.Unauthorized("invalid token"))
				return
			}
			if err := denylist(r.Context(), claims.ID); err != nil {
				response.Error(w, err)
				return
			}
			principal, err := validate(r.Context(), claims)
			if err != nil {
				response.Error(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(authctx.With(r.Context(), principal)))
		})
	}
}

// RequirePermission rejects an authenticated request that lacks code.
func RequirePermission(check PermissionChecker, code string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := authctx.From(r.Context())
			if !ok {
				response.Error(w, apperrors.Unauthorized("authentication required"))
				return
			}
			allowed, err := check(r.Context(), principal.TenantID, principal.UserID, code)
			if err != nil {
				response.Error(w, err)
				return
			}
			if !allowed {
				response.Error(w, apperrors.Forbidden("permission denied"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearer(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}
