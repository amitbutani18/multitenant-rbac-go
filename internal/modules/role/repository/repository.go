// Package repository persists tenant roles and assignments.
package repository

import (
	"context"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgconv"
	"go-multitenant-rbac/internal/database/pgerr"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/role/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/pagination"
)

type Repository interface {
	Create(ctx context.Context, tenantID uuid.UUID, name, description string) (model.Role, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, name, description string) (model.Role, error)
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	Get(ctx context.Context, tenantID, id uuid.UUID) (model.Role, error)
	List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Role, error)
	Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error)
	Assign(ctx context.Context, tenantID, membershipID, roleID uuid.UUID) error
	Remove(ctx context.Context, tenantID, membershipID, roleID uuid.UUID) error
	ListForMembership(ctx context.Context, tenantID, membershipID uuid.UUID) ([]model.Role, error)
	ListUserIDs(ctx context.Context, tenantID, roleID uuid.UUID) ([]uuid.UUID, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) Create(ctx context.Context, tenantID uuid.UUID, name, description string) (model.Role, error) {
	row, err := r.q.CreateRole(ctx, sqlc.CreateRoleParams{TenantID: tenantID, Name: name, Description: description})
	if err != nil {
		return model.Role{}, pgerr.Map(err, "role not found", "role name already exists")
	}
	return mapRole(row), nil
}

func (r *Postgres) Update(ctx context.Context, tenantID, id uuid.UUID, name, description string) (model.Role, error) {
	row, err := r.q.UpdateRole(ctx, sqlc.UpdateRoleParams{TenantID: tenantID, ID: id, Name: name, Description: description})
	if err != nil {
		return model.Role{}, pgerr.Map(err, "role not found", "role name already exists")
	}
	return mapRole(row), nil
}

func (r *Postgres) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	rows, err := r.q.SoftDeleteRole(ctx, sqlc.SoftDeleteRoleParams{TenantID: tenantID, ID: id})
	if err != nil {
		return pgerr.Map(err, "role not found", "role name already exists")
	}
	if rows == 0 {
		return apperrors.NotFound("role not found")
	}
	return nil
}

func (r *Postgres) Get(ctx context.Context, tenantID, id uuid.UUID) (model.Role, error) {
	row, err := r.q.GetRole(ctx, sqlc.GetRoleParams{TenantID: tenantID, ID: id})
	if err != nil {
		return model.Role{}, pgerr.Map(err, "role not found", "role name already exists")
	}
	return mapRole(row), nil
}

func (r *Postgres) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Role, error) {
	rows, err := r.q.ListRoles(ctx, sqlc.ListRolesParams{
		TenantID:  tenantID,
		Search:    pagination.Optional(query.Search),
		SortBy:    query.Sort,
		SortAsc:   query.Asc,
		RowOffset: query.Offset,
		RowLimit:  int32(query.Limit),
	})
	if err != nil {
		return nil, err
	}
	items := make([]model.Role, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapRole(row))
	}
	return items, nil
}

func (r *Postgres) Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error) {
	return r.q.CountRoles(ctx, sqlc.CountRolesParams{TenantID: tenantID, Search: pagination.Optional(query.Search)})
}

func (r *Postgres) Assign(ctx context.Context, tenantID, membershipID, roleID uuid.UUID) error {
	err := r.q.AssignUserRole(ctx, sqlc.AssignUserRoleParams{TenantID: tenantID, MembershipID: membershipID, RoleID: roleID})
	return pgerr.Map(err, "role not found", "role already assigned")
}

func (r *Postgres) Remove(ctx context.Context, tenantID, membershipID, roleID uuid.UUID) error {
	rows, err := r.q.RemoveUserRole(ctx, sqlc.RemoveUserRoleParams{TenantID: tenantID, MembershipID: membershipID, RoleID: roleID})
	if err != nil {
		return pgerr.Map(err, "role assignment not found", "role already assigned")
	}
	if rows == 0 {
		return apperrors.NotFound("role assignment not found")
	}
	return nil
}

func (r *Postgres) ListForMembership(ctx context.Context, tenantID, membershipID uuid.UUID) ([]model.Role, error) {
	rows, err := r.q.ListRolesForMembership(ctx, sqlc.ListRolesForMembershipParams{TenantID: tenantID, MembershipID: membershipID})
	if err != nil {
		return nil, err
	}
	items := make([]model.Role, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapRole(row))
	}
	return items, nil
}

func (r *Postgres) ListUserIDs(ctx context.Context, tenantID, roleID uuid.UUID) ([]uuid.UUID, error) {
	return r.q.ListUserIDsByRole(ctx, sqlc.ListUserIDsByRoleParams{TenantID: tenantID, RoleID: roleID})
}

func mapRole(row sqlc.Role) model.Role {
	return model.Role{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Description: row.Description,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   pgconv.Time(row.DeletedAt),
	}
}
