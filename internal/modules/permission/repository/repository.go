// Package repository persists the permission catalog and role grants.
package repository

import (
	"context"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgerr"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/permission/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
)

type Repository interface {
	List(ctx context.Context, query pagination.Query) ([]model.Permission, error)
	Count(ctx context.Context, query pagination.Query) (int64, error)
	Get(ctx context.Context, id uuid.UUID) (model.Permission, error)
	Grant(ctx context.Context, tenantID, roleID, permissionID uuid.UUID) error
	Revoke(ctx context.Context, tenantID, roleID, permissionID uuid.UUID) error
	ListForRole(ctx context.Context, tenantID, roleID uuid.UUID) ([]model.Permission, error)
	Effective(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) List(ctx context.Context, query pagination.Query) ([]model.Permission, error) {
	rows, err := r.q.ListPermissions(ctx, sqlc.ListPermissionsParams{
		Search:    pagination.Optional(query.Search),
		RowOffset: query.Offset,
		RowLimit:  int32(query.Limit),
	})
	if err != nil {
		return nil, err
	}
	return mapPermissions(rows), nil
}

func (r *Postgres) Count(ctx context.Context, query pagination.Query) (int64, error) {
	return r.q.CountPermissions(ctx, pagination.Optional(query.Search))
}

func (r *Postgres) Get(ctx context.Context, id uuid.UUID) (model.Permission, error) {
	row, err := r.q.GetPermission(ctx, id)
	if err != nil {
		return model.Permission{}, pgerr.Map(err, "permission not found", "permission already granted")
	}
	return mapPermission(row), nil
}

func (r *Postgres) Grant(ctx context.Context, tenantID, roleID, permissionID uuid.UUID) error {
	err := r.q.GrantRolePermission(ctx, sqlc.GrantRolePermissionParams{TenantID: tenantID, RoleID: roleID, PermissionID: permissionID})
	return pgerr.Map(err, "permission not found", "permission already granted")
}

func (r *Postgres) Revoke(ctx context.Context, tenantID, roleID, permissionID uuid.UUID) error {
	rows, err := r.q.RevokeRolePermission(ctx, sqlc.RevokeRolePermissionParams{TenantID: tenantID, RoleID: roleID, PermissionID: permissionID})
	if err != nil {
		return pgerr.Map(err, "permission not found", "permission already granted")
	}
	if rows == 0 {
		return apperrors.NotFound("permission not found")
	}
	return nil
}

func (r *Postgres) ListForRole(ctx context.Context, tenantID, roleID uuid.UUID) ([]model.Permission, error) {
	rows, err := r.q.ListRolePermissions(ctx, sqlc.ListRolePermissionsParams{TenantID: tenantID, RoleID: roleID})
	if err != nil {
		return nil, err
	}
	return mapPermissions(rows), nil
}

func (r *Postgres) Effective(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error) {
	rows, err := r.q.ListEffectivePermissionCodes(ctx, sqlc.ListEffectivePermissionCodesParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, len(rows))
	for _, row := range rows {
		codes = append(codes, model.Code(row.Resource, row.Action))
	}
	return codes, nil
}

func mapPermissions(rows []sqlc.Permission) []model.Permission {
	items := make([]model.Permission, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapPermission(row))
	}
	return items
}

func mapPermission(row sqlc.Permission) model.Permission {
	return model.Permission{
		ID:          row.ID,
		Resource:    row.Resource,
		Action:      row.Action,
		Code:        model.Code(row.Resource, row.Action),
		Description: row.Description,
		CreatedAt:   row.CreatedAt,
	}
}
