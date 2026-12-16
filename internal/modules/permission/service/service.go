// Package service calculates and caches effective permissions.
package service

import (
	"context"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/modules/permission/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

// Cache stores effective permission codes. A read error falls back to PostgreSQL.
type Cache interface {
	GetPermissions(ctx context.Context, tenantID, userID uuid.UUID) ([]string, bool, error)
	SetPermissions(ctx context.Context, tenantID, userID uuid.UUID, codes []string) error
	InvalidateUsers(ctx context.Context, tenantID uuid.UUID, userIDs []uuid.UUID) error
}

type Service struct {
	tx    uow.Transactor
	cache Cache
}

func New(tx uow.Transactor, cache Cache) *Service {
	return &Service{tx: tx, cache: cache}
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Permission, int64, error) {
	var (
		items []model.Permission
		total int64
	)
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		total, err = unit.Permissions.Count(ctx, query)
		if err != nil {
			return err
		}
		items, err = unit.Permissions.List(ctx, query)
		return err
	})
	return items, total, err
}

func (s *Service) Grant(ctx context.Context, tenantID, actorID, roleID uuid.UUID, permissionIDs []uuid.UUID, meta requestmeta.Meta) ([]model.Permission, error) {
	var (
		permissions []model.Permission
		userIDs     []uuid.UUID
	)
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		if _, err := unit.Roles.Get(ctx, tenantID, roleID); err != nil {
			return err
		}
		for _, permissionID := range permissionIDs {
			if _, err := unit.Permissions.Get(ctx, permissionID); err != nil {
				return err
			}
			if err := unit.Permissions.Grant(ctx, tenantID, roleID, permissionID); err != nil {
				return err
			}
		}
		var err error
		permissions, err = unit.Permissions.ListForRole(ctx, tenantID, roleID)
		if err != nil {
			return err
		}
		userIDs, err = unit.Roles.ListUserIDs(ctx, tenantID, roleID)
		if err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: &actorID, Action: auditmodel.ActionPermissionGrant,
			TargetType: "role", TargetID: &roleID, Metadata: map[string]any{"permission_ids": permissionIDs},
			IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	if err != nil {
		return nil, err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, userIDs); err != nil {
		return nil, apperrors.Unavailable("permission cache unavailable", err)
	}
	return permissions, nil
}

func (s *Service) Revoke(ctx context.Context, tenantID, actorID, roleID, permissionID uuid.UUID, meta requestmeta.Meta) error {
	var userIDs []uuid.UUID
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		if _, err := unit.Roles.Get(ctx, tenantID, roleID); err != nil {
			return err
		}
		if err := unit.Permissions.Revoke(ctx, tenantID, roleID, permissionID); err != nil {
			return err
		}
		var err error
		userIDs, err = unit.Roles.ListUserIDs(ctx, tenantID, roleID)
		if err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: &actorID, Action: auditmodel.ActionPermissionRevoke,
			TargetType: "role", TargetID: &roleID, Metadata: map[string]any{"permission_id": permissionID},
			IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	if err != nil {
		return err
	}
	if err := s.cache.InvalidateUsers(ctx, tenantID, userIDs); err != nil {
		return apperrors.Unavailable("permission cache unavailable", err)
	}
	return nil
}

func (s *Service) ListForRole(ctx context.Context, tenantID, roleID uuid.UUID) ([]model.Permission, error) {
	var permissions []model.Permission
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		if _, err := unit.Roles.Get(ctx, tenantID, roleID); err != nil {
			return err
		}
		var err error
		permissions, err = unit.Permissions.ListForRole(ctx, tenantID, roleID)
		return err
	})
	return permissions, err
}

func (s *Service) Allows(ctx context.Context, tenantID, userID uuid.UUID, code string) (bool, error) {
	codes, err := s.codes(ctx, tenantID, userID)
	if err != nil {
		return false, err
	}
	for _, candidate := range codes {
		if candidate == code {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) codes(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error) {
	cached, ok, err := s.cache.GetPermissions(ctx, tenantID, userID)
	if err == nil && ok {
		return cached, nil
	}
	var codes []string
	err = s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		codes, err = unit.Permissions.Effective(ctx, tenantID, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetPermissions(ctx, tenantID, userID, codes)
	return codes, nil
}
