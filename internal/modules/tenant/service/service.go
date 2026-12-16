// Package service implements platform tenant administration.
package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/modules/tenant/model"
	usermodel "go-multitenant-rbac/internal/modules/user/model"
	usersvc "go-multitenant-rbac/internal/modules/user/service"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

// Service manages tenants. Callers must already be platform administrators.
type Service struct {
	tx     uow.Transactor
	hasher usersvc.Hasher
}

func New(tx uow.Transactor, hasher usersvc.Hasher) *Service {
	return &Service{tx: tx, hasher: hasher}
}

type CreateInput struct {
	Name  string
	Code  string
	Admin *usersvc.CreateInput
}

// Create stores a tenant, an admin role holding every catalog permission, and an optional first member.
func (s *Service) Create(ctx context.Context, actorID uuid.UUID, in CreateInput, meta requestmeta.Meta) (model.Tenant, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Code = strings.ToLower(strings.TrimSpace(in.Code))
	var tenant model.Tenant
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		created, err := unit.Tenants.Create(ctx, in.Name, in.Code)
		if err != nil {
			return err
		}
		tenant = created
		role, err := unit.Roles.Create(ctx, tenant.ID, "admin", "Full tenant administration")
		if err != nil {
			return err
		}
		permissions, err := unit.Permissions.List(ctx, pagination.Query{Limit: 200})
		if err != nil {
			return err
		}
		for _, permission := range permissions {
			if err := unit.Permissions.Grant(ctx, tenant.ID, role.ID, permission.ID); err != nil {
				return err
			}
		}
		if in.Admin != nil {
			if err := s.bootstrapAdmin(ctx, unit, actorID, tenant.ID, role.ID, *in.Admin, meta); err != nil {
				return err
			}
		}
		return writeAudit(ctx, unit, actorID, tenant.ID, auditmodel.ActionTenantCreate, "tenant", tenant.ID, map[string]string{"code": tenant.Code}, meta)
	})
	return tenant, err
}

func (s *Service) Update(ctx context.Context, actorID, id uuid.UUID, name, code string, meta requestmeta.Meta) (model.Tenant, error) {
	var tenant model.Tenant
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		updated, err := unit.Tenants.Update(ctx, id, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(code)))
		if err != nil {
			return err
		}
		tenant = updated
		return writeAudit(ctx, unit, actorID, tenant.ID, auditmodel.ActionTenantUpdate, "tenant", tenant.ID, nil, meta)
	})
	return tenant, err
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (model.Tenant, error) {
	var tenant model.Tenant
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		var err error
		tenant, err = unit.Tenants.Get(ctx, id)
		return err
	})
	return tenant, err
}

func (s *Service) List(ctx context.Context, query pagination.Query) ([]model.Tenant, int64, error) {
	var (
		items []model.Tenant
		total int64
	)
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		var err error
		total, err = unit.Tenants.Count(ctx, query)
		if err != nil {
			return err
		}
		items, err = unit.Tenants.List(ctx, query)
		return err
	})
	return items, total, err
}

func (s *Service) SetStatus(ctx context.Context, actorID, id uuid.UUID, status string, meta requestmeta.Meta) (model.Tenant, error) {
	if status != model.StatusActive && status != model.StatusSuspended {
		return model.Tenant{}, apperrors.Validation("status must be active or suspended")
	}
	action := auditmodel.ActionTenantSuspend
	if status == model.StatusActive {
		action = auditmodel.ActionTenantActivate
	}
	var tenant model.Tenant
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		updated, err := unit.Tenants.SetStatus(ctx, id, status)
		if err != nil {
			return err
		}
		tenant = updated
		return writeAudit(ctx, unit, actorID, tenant.ID, action, "tenant", tenant.ID, map[string]string{"status": status}, meta)
	})
	return tenant, err
}

func (s *Service) AddMember(ctx context.Context, actorID, tenantID uuid.UUID, in usersvc.CreateInput, meta requestmeta.Meta) (usermodel.Member, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	var member usermodel.Member
	err := s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		if _, err := unit.Tenants.Get(ctx, tenantID); err != nil {
			return err
		}
		role, err := adminRole(ctx, unit, tenantID)
		if err != nil {
			return err
		}
		existing, err := lookup(ctx, unit, in.Email)
		if err != nil {
			return err
		}
		created, err := usersvc.AddMember(ctx, unit, s.hasher, tenantID, existing, in, actorID, meta)
		if err != nil {
			return err
		}
		if err := unit.Roles.Assign(ctx, tenantID, created.MembershipID, role.ID); err != nil {
			return err
		}
		member = created
		return writeAudit(ctx, unit, actorID, tenantID, auditmodel.ActionRoleAssign, "user", member.ID, map[string]any{"role_id": role.ID}, meta)
	})
	return member, err
}

func (s *Service) bootstrapAdmin(ctx context.Context, unit uow.Unit, actorID, tenantID, roleID uuid.UUID, in usersvc.CreateInput, meta requestmeta.Meta) error {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	existing, err := lookup(ctx, unit, in.Email)
	if err != nil {
		return err
	}
	member, err := usersvc.AddMember(ctx, unit, s.hasher, tenantID, existing, in, actorID, meta)
	if err != nil {
		return err
	}
	if err := unit.Roles.Assign(ctx, tenantID, member.MembershipID, roleID); err != nil {
		return err
	}
	return writeAudit(ctx, unit, actorID, tenantID, auditmodel.ActionRoleAssign, "user", member.ID, map[string]any{"role_id": roleID}, meta)
}

func adminRole(ctx context.Context, unit uow.Unit, tenantID uuid.UUID) (roleIDName, error) {
	roles, err := unit.Roles.List(ctx, tenantID, pagination.Query{Limit: 100, Sort: "name", Asc: true, Search: "admin"})
	if err != nil {
		return roleIDName{}, err
	}
	for _, role := range roles {
		if strings.EqualFold(role.Name, "admin") {
			return roleIDName{ID: role.ID}, nil
		}
	}
	return roleIDName{}, apperrors.NotFound("admin role not found")
}

type roleIDName struct {
	ID uuid.UUID
}

func lookup(ctx context.Context, unit uow.Unit, email string) (*usermodel.User, error) {
	user, err := unit.Users.GetByEmail(ctx, email)
	if apperrors.IsCode(err, apperrors.CodeNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func writeAudit(ctx context.Context, unit uow.Unit, actorID, tenantID uuid.UUID, action, targetType string, targetID uuid.UUID, metadata any, meta requestmeta.Meta) error {
	return unit.Audit.Write(ctx, auditmodel.Event{
		TenantID:    &tenantID,
		ActorUserID: idPtr(actorID),
		Action:      action,
		TargetType:  targetType,
		TargetID:    &targetID,
		Metadata:    metadata,
		IPAddress:   meta.IP,
		UserAgent:   meta.UserAgent,
	})
}

func idPtr(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	value := id
	return &value
}
