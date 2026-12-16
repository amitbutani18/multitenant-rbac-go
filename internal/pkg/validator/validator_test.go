package validator

import (
	"net/http"
	"strings"
	"testing"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
)

type sample struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

func TestDecodeRejectsTenantID(t *testing.T) {
	req := httptestRequest(`{"name":"Ada","email":"ada@acme.test","tenant_id":"22222222-2222-4222-8222-222222222222"}`)
	var body sample
	err := Decode(req, &body)
	if !apperrors.IsCode(err, apperrors.CodeValidation) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecodeValidatesFields(t *testing.T) {
	req := httptestRequest(`{"name":"A","email":"not-an-email"}`)
	var body sample
	err := Decode(req, &body)
	if !apperrors.IsCode(err, apperrors.CodeValidation) {
		t.Fatalf("err = %v", err)
	}
	app := err.(*apperrors.Error)
	if len(app.Details) != 2 {
		t.Fatalf("details = %#v", app.Details)
	}
}

func TestDecodeAcceptsValidBody(t *testing.T) {
	req := httptestRequest(`{"name":"Ada","email":"ada@acme.test"}`)
	var body sample
	if err := Decode(req, &body); err != nil {
		t.Fatal(err)
	}
}

func httptestRequest(body string) *http.Request {
	req, err := http.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	return req
}
