package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/platform/requestmeta"
)

func TestSetStatusRejectsUnknownValue(t *testing.T) {
	svc := New(nil, nil)
	_, err := svc.SetStatus(context.Background(), uuid.New(), uuid.New(), "deleted", requestmeta.Meta{})
	if !apperrors.IsCode(err, apperrors.CodeValidation) {
		t.Fatalf("err = %v", err)
	}
}
