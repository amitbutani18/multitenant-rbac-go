package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/modules/user/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

func TestAddMemberRejectsExistingMembership(t *testing.T) {
	existing := model.User{ID: uuid.New(), Email: "ada@acme.test", Status: model.StatusActive}
	_, err := AddMember(context.Background(), uow.Unit{
		Users: memberStub{membership: model.Membership{ID: uuid.New(), UserID: existing.ID}},
		Audit: auditStub{},
	}, nopHasher{}, uuid.New(), &existing, CreateInput{Name: "Ada", Email: existing.Email, Password: "ignored"}, uuid.New(), requestmeta.Meta{})
	if !apperrors.IsCode(err, apperrors.CodeConflict) {
		t.Fatalf("err = %v", err)
	}
}

type nopHasher struct{}

func (nopHasher) Hash(string) (string, error) { return "hash", nil }

type auditStub struct{}

func (auditStub) Write(context.Context, auditmodel.Event) error { return nil }
func (auditStub) List(context.Context, uuid.UUID, pagination.Query) ([]auditmodel.Record, error) {
	return nil, errUnused
}
func (auditStub) Count(context.Context, uuid.UUID, pagination.Query) (int64, error) {
	return 0, errUnused
}

type memberStub struct {
	membership model.Membership
}

func (s memberStub) GetMembership(context.Context, uuid.UUID, uuid.UUID) (model.Membership, error) {
	return s.membership, nil
}

func (memberStub) Create(context.Context, string, string, string) (model.User, error) {
	return model.User{}, errUnused
}
func (memberStub) GetByEmail(context.Context, string) (model.User, error) {
	return model.User{}, errUnused
}
func (memberStub) GetByID(context.Context, uuid.UUID) (model.User, error) {
	return model.User{}, errUnused
}
func (memberStub) Update(context.Context, uuid.UUID, string, string) (model.User, error) {
	return model.User{}, errUnused
}
func (memberStub) GetActiveMember(context.Context, uuid.UUID, uuid.UUID) (model.Member, error) {
	return model.Member{}, errUnused
}
func (memberStub) CreateMembership(context.Context, uuid.UUID, uuid.UUID) (model.Membership, error) {
	return model.Membership{}, errUnused
}
func (memberStub) RestoreMembership(context.Context, uuid.UUID, uuid.UUID) (model.Membership, error) {
	return model.Membership{}, errUnused
}
func (memberStub) SoftDeleteMembership(context.Context, uuid.UUID, uuid.UUID) (model.Membership, error) {
	return model.Membership{}, errUnused
}
func (memberStub) List(context.Context, uuid.UUID, pagination.Query) ([]model.Member, error) {
	return nil, errUnused
}
func (memberStub) Count(context.Context, uuid.UUID, pagination.Query) (int64, error) {
	return 0, errUnused
}

type errString string

func (e errString) Error() string { return string(e) }

const errUnused errString = "unused"
