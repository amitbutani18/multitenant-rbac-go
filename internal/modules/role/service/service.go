// Package service implements tenant role management.
package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/modules/role/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

type Cache interface {
	InvalidateUsers(ctx context.Context, tenantID uuid.UUID, userIDs []uuid.UUID) error
}

type Service struct {
	tx    uow.Transactor
	cache Cache
}

func New(tx uow.Transactor, cache Cache) *Service {
	return &Service{tx: tx, cache: cache}
}

type CreateInput struct {
	Name        string
	Description string
}

func (s *Service) Create(ctx context.Context, tenantID, actorID uuid.UUID, in CreateInput, meta requestmeta.Meta) (model.Role, error) {
	var role model.Role
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		created, err := unit.Roles.Create(ctx, tenantID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Description))
		if err != nil {
			return err
		}
		role = created
		return audit(ctx, unit, tenantID, actorID, auditmodel.ActionRoleCreate, role.ID, nil, meta)
	})
	return role, err
}

func (s *Service) Update(ctx context.Context, tenantID, actorID, roleID uuid.UUID, in CreateInput, meta requestmeta.Meta) (model.Role, error) {
	var role model.Role
	var userIDs []uuid.UUID
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		updated, err := unit.Roles.Update(ctx, tenantID, roleID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Description))
		if err != nil {
			return err
		}
		role = updated
		userIDs, err = unit.Roles.ListUserIDs(ctx, tenantID, roleID)
		if err != nil {
			return err
		}
		return audit(ctx, unit, tenantID, actorID, auditmodel.ActionRoleUpdate, role.ID, nil, meta)
	})
	if err != nil {
		return model.Role{}, err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, userIDs); err != nil {
		return model.Role{}, apperrors.Unavailable("permission cache unavailable", err)
	}
	return role, nil
}

func (s *Service) Delete(ctx context.Context, tenantID, actorID, roleID uuid.UUID, meta requestmeta.Meta) error {
	var userIDs []uuid.UUID
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		userIDs, err = unit.Roles.ListUserIDs(ctx, tenantID, roleID)
		if err != nil {
			return err
		}
		if err := unit.Roles.Delete(ctx, tenantID, roleID); err != nil {
			return err
		}
		return audit(ctx, unit, tenantID, actorID, auditmodel.ActionRoleDelete, roleID, nil, meta)
	})
	if err != nil {
		return err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, userIDs); err != nil {
		return apperrors.Unavailable("permission cache unavailable", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, tenantID, roleID uuid.UUID) (model.Role, error) {
	var role model.Role
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		role, err = unit.Roles.Get(ctx, tenantID, roleID)
		return err
	})
	return role, err
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Role, int64, error) {
	var (
		items []model.Role
		total int64
	)
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		total, err = unit.Roles.Count(ctx, tenantID, query)
		if err != nil {
			return err
		}
		items, err = unit.Roles.List(ctx, tenantID, query)
		return err
	})
	return items, total, err
}

func (s *Service) Assign(ctx context.Context, tenantID, actorID, userID uuid.UUID, roleIDs []uuid.UUID, meta requestmeta.Meta) ([]model.Role, error) {
	var roles []model.Role
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		member, err := unit.Users.GetActiveMember(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			if _, err := unit.Roles.Get(ctx, tenantID, roleID); err != nil {
				return err
			}
			if err := unit.Roles.Assign(ctx, tenantID, member.MembershipID, roleID); err != nil {
				return err
			}
		}
		roles, err = unit.Roles.ListForMembership(ctx, tenantID, member.MembershipID)
		if err != nil {
			return err
		}
		return audit(ctx, unit, tenantID, actorID, auditmodel.ActionRoleAssign, userID, map[string]any{"role_ids": roleIDs}, meta)
	})
	if err != nil {
		return nil, err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, []uuid.UUID{userID}); err != nil {
		return nil, apperrors.Unavailable("permission cache unavailable", err)
	}
	return roles, nil
}

func (s *Service) Remove(ctx context.Context, tenantID, actorID, userID, roleID uuid.UUID, meta requestmeta.Meta) error {
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		member, err := unit.Users.GetActiveMember(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		if _, err := unit.Roles.Get(ctx, tenantID, roleID); err != nil {
			return err
		}
		if err := unit.Roles.Remove(ctx, tenantID, member.MembershipID, roleID); err != nil {
			return err
		}
		return audit(ctx, unit, tenantID, actorID, auditmodel.ActionRoleRemove, userID, map[string]any{"role_id": roleID}, meta)
	})
	if err != nil {
		return err
	}
	return s.cacheInvalidate(ctx, tenantID, userID)
}

func (s *Service) ListForUser(ctx context.Context, tenantID, userID uuid.UUID) ([]model.Role, error) {
	var roles []model.Role
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		member, err := unit.Users.GetActiveMember(ctx, tenantID, userID)
		if err != nil {
			return err
		}
		roles, err = unit.Roles.ListForMembership(ctx, tenantID, member.MembershipID)
		return err
	})
	return roles, err
}

func (s *Service) cacheInvalidate(ctx context.Context, tenantID, userID uuid.UUID) error {
	if err := s.cache.InvalidateUsers(ctx, tenantID, []uuid.UUID{userID}); err != nil {
		return apperrors.Unavailable("permission cache unavailable", err)
	}
	return nil
}

func audit(ctx context.Context, unit uow.Unit, tenantID, actorID uuid.UUID, action string, targetID uuid.UUID, metadata any, meta requestmeta.Meta) error {
	actor := actorID
	return unit.Audit.Write(ctx, auditmodel.Event{
		TenantID: &tenantID, ActorUserID: &actor, Action: action, TargetType: "role",
		TargetID: &targetID, Metadata: metadata, IPAddress: meta.IP, UserAgent: meta.UserAgent,
	})
}
