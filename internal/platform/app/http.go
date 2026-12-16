package app

import (
	"net/http"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/response"
)

func httpNotFound(w http.ResponseWriter, _ *http.Request) {
	response.Error(w, apperrors.NotFound("resource not found"))
}

func httpMethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	response.Error(w, apperrors.New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))
}
