package swagger

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestSwaggerRoutes(t *testing.T) {
	router := chi.NewRouter()
	Register(router)

	ui := httptest.NewRecorder()
	router.ServeHTTP(ui, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if ui.Code != http.StatusOK || !strings.Contains(ui.Body.String(), "swagger-ui") {
		t.Fatalf("ui status = %d body = %s", ui.Code, ui.Body.String())
	}

	spec := httptest.NewRecorder()
	router.ServeHTTP(spec, httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil))
	if spec.Code != http.StatusOK || !strings.HasPrefix(spec.Body.String(), "openapi: 3.0.3") {
		t.Fatalf("spec status = %d body = %s", spec.Code, spec.Body.String()[:80])
	}
}
