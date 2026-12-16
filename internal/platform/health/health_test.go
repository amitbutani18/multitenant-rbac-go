package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-multitenant-rbac/internal/pkg/response"
)

func TestLiveness(t *testing.T) {
	rec := httptest.NewRecorder()
	NewHandler().Liveness(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestReadiness(t *testing.T) {
	t.Run("up", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		NewHandler(Check{Name: "database", Ping: stubDB{}}).Readiness(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("down", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		NewHandler(Check{Name: "database", Ping: stubDB{err: errors.New("connection refused")}}).Readiness(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d", rec.Code)
		}
		var body response.Envelope
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Success || body.Error == nil || body.Error.Code != "SERVICE_UNAVAILABLE" {
			t.Fatalf("body = %+v", body)
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Fatalf("body leaked driver error: %s", rec.Body.String())
		}
	})
}

type stubDB struct {
	err error
}

func (s stubDB) Ping(context.Context) error { return s.err }
