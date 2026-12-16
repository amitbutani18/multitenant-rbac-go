// Package validator decodes JSON requests and checks struct tags.
package validator

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	play "github.com/go-playground/validator/v10"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
)

var validate = play.New()

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Decode reads JSON with unknown fields rejected, then validates the destination.
func Decode(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return decodeError(err)
	}
	var extra struct{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return apperrors.Validation("request body must contain a single JSON object")
	}
	return Struct(dst)
}

func Struct(value any) error {
	if err := validate.Struct(value); err != nil {
		var validationErrors play.ValidationErrors
		if errors.As(err, &validationErrors) {
			details := make([]any, 0, len(validationErrors))
			for _, field := range validationErrors {
				details = append(details, fieldError{Field: field.Field(), Message: field.Tag()})
			}
			return apperrors.Validation("Validation failed", details...)
		}
		return apperrors.Validation("Validation failed")
	}
	return nil
}

func decodeError(err error) error {
	var syntax *json.SyntaxError
	var unknown *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		return apperrors.Validation("request body is required")
	case errors.As(err, &syntax), errors.As(err, &unknown):
		return apperrors.Validation("request body must be valid JSON")
	default:
		message := err.Error()
		if strings.Contains(message, "unknown field") {
			return apperrors.Validation("request body contains an unknown field", fieldError{
				Field:   unknownField(message),
				Message: "unknown",
			})
		}
		return apperrors.Validation("request body must be valid JSON")
	}
}

func unknownField(message string) string {
	start := strings.Index(message, `"`)
	end := strings.LastIndex(message, `"`)
	if start >= 0 && end > start {
		return message[start+1 : end]
	}
	return ""
}
