// Package service implements tenant-scoped user membership rules.
package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/modules/user/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

type Hasher interface {
	Hash(password string) (string, error)
}

type Cache interface {
	InvalidateUsers(ctx context.Context, tenantID uuid.UUID, userIDs []uuid.UUID) error
}

type CreateInput struct {
	Name     string
	Email    string
	Password string
}

type Service struct {
	tx     uow.Transactor
	hasher Hasher
	cache  Cache
}

func New(tx uow.Transactor, hasher Hasher, cache Cache) *Service {
	return &Service{tx: tx, hasher: hasher, cache: cache}
}

// Create adds a global identity when needed and a membership in the caller's tenant.
// An existing email is attached without changing that account's password.
func (s *Service) Create(ctx context.Context, tenantID, actorID uuid.UUID, in CreateInput, meta requestmeta.Meta) (model.Member, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	existing, err := s.lookup(ctx, in.Email)
	if err != nil {
		return model.Member{}, err
	}
	// A new identity is inserted in identity mode. INSERT ... RETURNING is also
	// checked against the users SELECT policy, which hides people who are not
	// members of the caller's tenant yet.
	if existing == nil {
		created, err := s.createIdentity(ctx, in)
		if err != nil {
			return model.Member{}, err
		}
		existing = &created
	}
	var member model.Member
	err = s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		member, err = AddMember(ctx, unit, s.hasher, tenantID, existing, in, actorID, meta)
		return err
	})
	if err != nil {
		return model.Member{}, err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, []uuid.UUID{member.ID}); err != nil {
		return model.Member{}, apperrors.Unavailable("permission cache unavailable", err)
	}
	return member, nil
}

// Update changes the global name and status of a member of the caller's tenant.
func (s *Service) Update(ctx context.Context, tenantID, actorID, userID uuid.UUID, name, status string, meta requestmeta.Meta) (model.Member, error) {
	var member model.Member
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		if _, err := unit.Users.GetActiveMember(ctx, tenantID, userID); err != nil {
			return err
		}
		if _, err := unit.Users.Update(ctx, userID, strings.TrimSpace(name), status); err != nil {
			return err
		}
		var err error
		member, err = unit.Users.GetActiveMember(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: idPtr(actorID), Action: auditmodel.ActionUserUpdate,
			TargetType: "user", TargetID: &userID, Metadata: map[string]any{"status": status},
			IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	if err != nil {
		return model.Member{}, err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, []uuid.UUID{userID}); err != nil {
		return model.Member{}, apperrors.Unavailable("permission cache unavailable", err)
	}
	return member, nil
}

func (s *Service) Get(ctx context.Context, tenantID, userID uuid.UUID) (model.Member, error) {
	var member model.Member
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		member, err = unit.Users.GetActiveMember(ctx, tenantID, userID)
		return err
	})
	return member, err
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Member, pagination.Query, int64, error) {
	var (
		items []model.Member
		total int64
	)
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		total, err = unit.Users.Count(ctx, tenantID, query)
		if err != nil {
			return err
		}
		items, err = unit.Users.List(ctx, tenantID, query)
		return err
	})
	return items, query, total, err
}

// Delete soft-deletes the membership in the caller's tenant. Other tenants keep their membership.
func (s *Service) Delete(ctx context.Context, tenantID, actorID, userID uuid.UUID, meta requestmeta.Meta) error {
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		if _, err := unit.Users.SoftDeleteMembership(ctx, tenantID, userID); err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: idPtr(actorID), Action: auditmodel.ActionUserDelete,
			TargetType: "user", TargetID: &userID, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	if err != nil {
		return err
	}
	return s.invalidate(ctx, tenantID, userID)
}

func (s *Service) Restore(ctx context.Context, tenantID, actorID, userID uuid.UUID, meta requestmeta.Meta) (model.Member, error) {
	var member model.Member
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		membership, err := unit.Users.GetMembership(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		if membership.DeletedAt == nil {
			return apperrors.Conflict("user is already active")
		}
		if _, err := unit.Users.RestoreMembership(ctx, tenantID, userID); err != nil {
			return err
		}
		member, err = unit.Users.GetActiveMember(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: idPtr(actorID), Action: auditmodel.ActionUserRestore,
			TargetType: "user", TargetID: &userID, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	if err != nil {
		return model.Member{}, err
	}
	if err := s.invalidate(ctx, tenantID, userID); err != nil {
		return model.Member{}, err
	}
	return member, nil
}

func AddMember(ctx context.Context, unit uow.Unit, hasher Hasher, tenantID uuid.UUID, existing *model.User, in CreateInput, actorID uuid.UUID, meta requestmeta.Meta) (model.Member, error) {
	userID, err := ensureUser(ctx, unit, hasher, existing, in)
	if err != nil {
		return model.Member{}, err
	}
	membership, err := unit.Users.GetMembership(ctx, tenantID, userID)
	if apperrors.IsCode(err, apperrors.CodeNotFound) {
		if _, err = unit.Users.CreateMembership(ctx, tenantID, userID); err != nil {
			return model.Member{}, err
		}
	} else if err != nil {
		return model.Member{}, err
	} else if membership.DeletedAt != nil {
		if _, err = unit.Users.RestoreMembership(ctx, tenantID, userID); err != nil {
			return model.Member{}, err
		}
	} else {
		return model.Member{}, apperrors.Conflict("user is already a member of this tenant")
	}
	member, err := unit.Users.GetActiveMember(ctx, tenantID, userID)
	if err != nil {
		return model.Member{}, err
	}
	err = unit.Audit.Write(ctx, auditmodel.Event{
		TenantID: &tenantID, ActorUserID: idPtr(actorID), Action: auditmodel.ActionUserCreate,
		TargetType: "user", TargetID: &userID, Metadata: map[string]string{"email": member.Email},
		IPAddress: meta.IP, UserAgent: meta.UserAgent,
	})
	return member, err
}

func (s *Service) createIdentity(ctx context.Context, in CreateInput) (model.User, error) {
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return model.User{}, err
	}
	var created model.User
	err = s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		var err error
		created, err = unit.Users.Create(ctx, in.Name, in.Email, hash)
		return err
	})
	return created, err
}

func (s *Service) lookup(ctx context.Context, email string) (*model.User, error) {
	var existing *model.User
	err := s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		user, err := unit.Users.GetByEmail(ctx, email)
		if apperrors.IsCode(err, apperrors.CodeNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		existing = &user
		return nil
	})
	return existing, err
}

func ensureUser(ctx context.Context, unit uow.Unit, hasher Hasher, existing *model.User, in CreateInput) (uuid.UUID, error) {
	if existing != nil {
		if existing.DeletedAt != nil {
			return uuid.Nil, apperrors.Conflict("email already exists")
		}
		return existing.ID, nil
	}
	hash, err := hasher.Hash(in.Password)
	if err != nil {
		return uuid.Nil, err
	}
	created, err := unit.Users.Create(ctx, in.Name, in.Email, hash)
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (s *Service) invalidate(ctx context.Context, tenantID, userID uuid.UUID) error {
	if err := s.cache.InvalidateUsers(ctx, tenantID, []uuid.UUID{userID}); err != nil {
		return apperrors.Unavailable("permission cache unavailable", err)
	}
	return nil
}

func idPtr(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	value := id
	return &value
}
