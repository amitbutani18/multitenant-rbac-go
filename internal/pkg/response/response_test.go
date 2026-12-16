package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
)

func TestJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	JSON(rec, http.StatusOK, "Operation successful", map[string]string{"status": "up"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "Operation successful" || body.Error != nil {
		t.Fatalf("body = %+v", body)
	}
}

func TestError_HidesInternalCause(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, apperrors.Internal(errSecret("database password=secret")))

	var body Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Success || body.Error.Code != apperrors.CodeInternal {
		t.Fatalf("body = %+v", body)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("body leaked cause: %s", rec.Body.String())
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPage(t *testing.T) {
	rec := httptest.NewRecorder()
	Page(rec, "Operation successful", []string{}, PageMeta{Page: 1, Limit: 20, Total: 0, TotalPages: 0})

	var body Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Meta == nil || body.Meta.Page != 1 || body.Meta.Limit != 20 {
		t.Fatalf("meta = %+v", body.Meta)
	}
}

type errSecret string

func (e errSecret) Error() string { return string(e) }
