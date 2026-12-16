package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/modules/permission/model"
)

type hitCache struct {
	codes []string
}

func (c hitCache) GetPermissions(context.Context, uuid.UUID, uuid.UUID) ([]string, bool, error) {
	return c.codes, true, nil
}

func (c hitCache) SetPermissions(context.Context, uuid.UUID, uuid.UUID, []string) error {
	return nil
}

func (c hitCache) InvalidateUsers(context.Context, uuid.UUID, []uuid.UUID) error {
	return nil
}

func TestAllowsUsesCachedPermissions(t *testing.T) {
	svc := New(nil, hitCache{codes: []string{model.UserRead}})
	allowed, err := svc.Allows(context.Background(), uuid.New(), uuid.New(), model.UserRead)
	if err != nil || !allowed {
		t.Fatalf("allowed = %v err = %v", allowed, err)
	}
	denied, err := svc.Allows(context.Background(), uuid.New(), uuid.New(), model.UserDelete)
	if err != nil || denied {
		t.Fatalf("denied = %v err = %v", denied, err)
	}
}
