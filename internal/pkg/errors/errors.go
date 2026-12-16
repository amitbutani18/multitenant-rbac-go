// Package apperrors defines application errors that map to HTTP responses.
package apperrors

import (
	"errors"
	"net/http"
)

const (
	CodeInternal     = "INTERNAL_ERROR"
	CodeValidation   = "VALIDATION_ERROR"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	CodeNotFound     = "NOT_FOUND"
	CodeConflict     = "CONFLICT"
	CodeUnavailable  = "SERVICE_UNAVAILABLE"
)

// Error is a safe client-facing failure. The wrapped cause is for logs only.
type Error struct {
	Status  int
	Code    string
	Message string
	Details []any
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

// New builds a client-safe error. details are returned in the JSON body.
func New(status int, code, message string, details ...any) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

// Internal hides the cause from API clients.
func Internal(err error) *Error {
	return &Error{
		Status:  http.StatusInternalServerError,
		Code:    CodeInternal,
		Message: "Something went wrong",
		Err:     err,
	}
}

// NotFound is used for missing resources, including cross-tenant lookups.
func NotFound(message string) *Error {
	return New(http.StatusNotFound, CodeNotFound, message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, CodeUnauthorized, message)
}

func Forbidden(message string) *Error {
	return New(http.StatusForbidden, CodeForbidden, message)
}

func Conflict(message string) *Error {
	return New(http.StatusConflict, CodeConflict, message)
}

func Validation(message string, details ...any) *Error {
	return New(http.StatusBadRequest, CodeValidation, message, details...)
}

func IsCode(err error, code string) bool {
	var app *Error
	return errors.As(err, &app) && app.Code == code
}

func Unavailable(message string, err error) *Error {
	return &Error{
		Status:  http.StatusServiceUnavailable,
		Code:    CodeUnavailable,
		Message: message,
		Err:     err,
	}
}
