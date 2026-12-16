package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	rolemodel "go-multitenant-rbac/internal/modules/role/model"
	usermodel "go-multitenant-rbac/internal/modules/user/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

func TestAssignDoesNotCrossTenants(t *testing.T) {
	svc := New(&tenantTransactor{}, discardCache{})
	_, err := svc.Assign(context.Background(), uuid.New(), uuid.New(), uuid.New(), []uuid.UUID{uuid.New()}, requestmeta.Meta{})
	if !apperrors.IsCode(err, apperrors.CodeNotFound) {
		t.Fatalf("err = %v", err)
	}
}

type discardCache struct{}

func (discardCache) InvalidateUsers(context.Context, uuid.UUID, []uuid.UUID) error { return nil }

type tenantTransactor struct{}

func (tenantTransactor) WithinTenant(ctx context.Context, _ uuid.UUID, fn func(uow.Unit) error) error {
	return fn(uow.Unit{Users: missingUsers{}, Roles: roleStub{}, Audit: auditStub{}})
}
func (tenantTransactor) WithinPlatform(context.Context, func(uow.Unit) error) error {
	return errors.New("unused")
}
func (tenantTransactor) WithinIdentity(context.Context, func(uow.Unit) error) error {
	return errors.New("unused")
}

type missingUsers struct{}

func (missingUsers) GetActiveMember(context.Context, uuid.UUID, uuid.UUID) (usermodel.Member, error) {
	return usermodel.Member{}, apperrors.NotFound("user not found")
}
func (missingUsers) Create(context.Context, string, string, string) (usermodel.User, error) {
	return usermodel.User{}, errUnused
}
func (missingUsers) GetByEmail(context.Context, string) (usermodel.User, error) {
	return usermodel.User{}, errUnused
}
func (missingUsers) GetByID(context.Context, uuid.UUID) (usermodel.User, error) {
	return usermodel.User{}, errUnused
}
func (missingUsers) Update(context.Context, uuid.UUID, string, string) (usermodel.User, error) {
	return usermodel.User{}, errUnused
}
func (missingUsers) GetMembership(context.Context, uuid.UUID, uuid.UUID) (usermodel.Membership, error) {
	return usermodel.Membership{}, errUnused
}
func (missingUsers) CreateMembership(context.Context, uuid.UUID, uuid.UUID) (usermodel.Membership, error) {
	return usermodel.Membership{}, errUnused
}
func (missingUsers) RestoreMembership(context.Context, uuid.UUID, uuid.UUID) (usermodel.Membership, error) {
	return usermodel.Membership{}, errUnused
}
func (missingUsers) SoftDeleteMembership(context.Context, uuid.UUID, uuid.UUID) (usermodel.Membership, error) {
	return usermodel.Membership{}, errUnused
}
func (missingUsers) List(context.Context, uuid.UUID, pagination.Query) ([]usermodel.Member, error) {
	return nil, errUnused
}
func (missingUsers) Count(context.Context, uuid.UUID, pagination.Query) (int64, error) {
	return 0, errUnused
}

type roleStub struct{}

func (roleStub) Create(context.Context, uuid.UUID, string, string) (rolemodel.Role, error) {
	return rolemodel.Role{}, errUnused
}
func (roleStub) Update(context.Context, uuid.UUID, uuid.UUID, string, string) (rolemodel.Role, error) {
	return rolemodel.Role{}, errUnused
}
func (roleStub) Delete(context.Context, uuid.UUID, uuid.UUID) error { return errUnused }
func (roleStub) Get(context.Context, uuid.UUID, uuid.UUID) (rolemodel.Role, error) {
	return rolemodel.Role{}, errUnused
}
func (roleStub) List(context.Context, uuid.UUID, pagination.Query) ([]rolemodel.Role, error) {
	return nil, errUnused
}
func (roleStub) Count(context.Context, uuid.UUID, pagination.Query) (int64, error) {
	return 0, errUnused
}
func (roleStub) Assign(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error { return errUnused }
func (roleStub) Remove(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error { return errUnused }
func (roleStub) ListForMembership(context.Context, uuid.UUID, uuid.UUID) ([]rolemodel.Role, error) {
	return nil, errUnused
}
func (roleStub) ListUserIDs(context.Context, uuid.UUID, uuid.UUID) ([]uuid.UUID, error) {
	return nil, errUnused
}

type auditStub struct{}

func (auditStub) Write(context.Context, auditmodel.Event) error { return nil }
func (auditStub) List(context.Context, uuid.UUID, pagination.Query) ([]auditmodel.Record, error) {
	return nil, nil
}
func (auditStub) Count(context.Context, uuid.UUID, pagination.Query) (int64, error) { return 0, nil }

type errString string

func (e errString) Error() string { return string(e) }

const errUnused errString = "unused"
