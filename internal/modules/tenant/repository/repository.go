// Package repository persists tenants.
package repository

import (
	"context"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgconv"
	"go-multitenant-rbac/internal/database/pgerr"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/tenant/model"
	"go-multitenant-rbac/internal/pkg/pagination"
)

type Repository interface {
	Create(ctx context.Context, name, code string) (model.Tenant, error)
	Update(ctx context.Context, id uuid.UUID, name, code string) (model.Tenant, error)
	Get(ctx context.Context, id uuid.UUID) (model.Tenant, error)
	SetStatus(ctx context.Context, id uuid.UUID, status string) (model.Tenant, error)
	List(ctx context.Context, query pagination.Query) ([]model.Tenant, error)
	Count(ctx context.Context, query pagination.Query) (int64, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) Create(ctx context.Context, name, code string) (model.Tenant, error) {
	row, err := r.q.CreateTenant(ctx, sqlc.CreateTenantParams{Name: name, Code: code})
	if err != nil {
		return model.Tenant{}, pgerr.Map(err, "tenant not found", "tenant code already exists")
	}
	return mapTenant(row), nil
}

func (r *Postgres) Update(ctx context.Context, id uuid.UUID, name, code string) (model.Tenant, error) {
	row, err := r.q.UpdateTenant(ctx, sqlc.UpdateTenantParams{ID: id, Name: name, Code: code})
	if err != nil {
		return model.Tenant{}, pgerr.Map(err, "tenant not found", "tenant code already exists")
	}
	return mapTenant(row), nil
}

func (r *Postgres) Get(ctx context.Context, id uuid.UUID) (model.Tenant, error) {
	row, err := r.q.GetTenant(ctx, id)
	if err != nil {
		return model.Tenant{}, pgerr.Map(err, "tenant not found", "tenant code already exists")
	}
	return mapTenant(row), nil
}

func (r *Postgres) SetStatus(ctx context.Context, id uuid.UUID, status string) (model.Tenant, error) {
	row, err := r.q.SetTenantStatus(ctx, sqlc.SetTenantStatusParams{ID: id, Status: status})
	if err != nil {
		return model.Tenant{}, pgerr.Map(err, "tenant not found", "tenant code already exists")
	}
	return mapTenant(row), nil
}

func (r *Postgres) List(ctx context.Context, query pagination.Query) ([]model.Tenant, error) {
	rows, err := r.q.ListTenants(ctx, sqlc.ListTenantsParams{
		Status:    pagination.Optional(query.Status),
		Search:    pagination.Optional(query.Search),
		SortBy:    query.Sort,
		SortAsc:   query.Asc,
		RowOffset: query.Offset,
		RowLimit:  int32(query.Limit),
	})
	if err != nil {
		return nil, err
	}
	items := make([]model.Tenant, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapTenant(row))
	}
	return items, nil
}

func (r *Postgres) Count(ctx context.Context, query pagination.Query) (int64, error) {
	return r.q.CountTenants(ctx, sqlc.CountTenantsParams{
		Status: pagination.Optional(query.Status),
		Search: pagination.Optional(query.Search),
	})
}

func mapTenant(row sqlc.Tenant) model.Tenant {
	return model.Tenant{
		ID:        row.ID,
		Name:      row.Name,
		Code:      row.Code,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: pgconv.Time(row.DeletedAt),
	}
}
