package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/jwt"
	"go-multitenant-rbac/internal/platform/authctx"
)

func TestAuthenticateRejectsMissingAndInvalidTokens(t *testing.T) {
	tokens := jwt.New(jwt.Config{
		Secret: "abcdefghijklmnopqrstuvwxyz012345", Issuer: "go-multitenant-rbac",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, SelectionTTL: time.Minute,
	})
	handler := Authenticate(tokens, func(context.Context, string) error { return nil }, jwt.TypeAccess, func(context.Context, jwt.Claims) (authctx.Principal, error) {
		return authctx.Principal{}, nil
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid status = %d", rec.Code)
	}
}

func TestRequirePermission(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := RequirePermission(func(context.Context, uuid.UUID, uuid.UUID, string) (bool, error) {
		return false, nil
	}, "user:read")(next)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req = req.WithContext(authctx.With(req.Context(), authctx.Principal{UserID: uuid.New(), TenantID: uuid.New()}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rec.Code)
	}

	handler = RequirePermission(func(_ context.Context, _, _ uuid.UUID, code string) (bool, error) {
		return code == "user:read", nil
	}, "user:read")(next)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("allowed status = %d body denied", rec.Code)
	}
}

func TestAuthenticateSuspendedTenant(t *testing.T) {
	tokens := jwt.New(jwt.Config{
		Secret: "abcdefghijklmnopqrstuvwxyz012345", Issuer: "go-multitenant-rbac",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, SelectionTTL: time.Minute,
	})
	raw, _, err := tokens.IssueAccess(uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	handler := Authenticate(tokens, func(context.Context, string) error { return nil }, jwt.TypeAccess, func(context.Context, jwt.Claims) (authctx.Principal, error) {
		return authctx.Principal{}, apperrors.Forbidden("tenant access is suspended")
	})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}
