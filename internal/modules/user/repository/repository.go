// Package repository persists users and tenant memberships.
package repository

import (
	"context"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgconv"
	"go-multitenant-rbac/internal/database/pgerr"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/user/model"
	"go-multitenant-rbac/internal/pkg/pagination"
)

type Repository interface {
	Create(ctx context.Context, name, email, passwordHash string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.User, error)
	Update(ctx context.Context, id uuid.UUID, name, status string) (model.User, error)
	GetMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error)
	GetActiveMember(ctx context.Context, tenantID, userID uuid.UUID) (model.Member, error)
	CreateMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error)
	RestoreMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error)
	SoftDeleteMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error)
	List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Member, error)
	Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) Create(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{Name: name, Email: email, PasswordHash: passwordHash})
	if err != nil {
		return model.User{}, pgerr.Map(err, "user not found", "email already exists")
	}
	return mapUser(row), nil
}

func (r *Postgres) GetByEmail(ctx context.Context, email string) (model.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return model.User{}, pgerr.Map(err, "user not found", "email already exists")
	}
	return mapUser(row), nil
}

func (r *Postgres) GetByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return model.User{}, pgerr.Map(err, "user not found", "email already exists")
	}
	return mapUser(row), nil
}

func (r *Postgres) Update(ctx context.Context, id uuid.UUID, name, status string) (model.User, error) {
	row, err := r.q.UpdateUser(ctx, sqlc.UpdateUserParams{ID: id, Name: name, Status: status})
	if err != nil {
		return model.User{}, pgerr.Map(err, "user not found", "email already exists")
	}
	return mapUser(row), nil
}

func (r *Postgres) GetMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error) {
	row, err := r.q.GetMembership(ctx, sqlc.GetMembershipParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.Membership{}, pgerr.Map(err, "user not found", "membership already exists")
	}
	return mapMembership(row), nil
}

func (r *Postgres) GetActiveMember(ctx context.Context, tenantID, userID uuid.UUID) (model.Member, error) {
	row, err := r.q.GetMembershipByID(ctx, sqlc.GetMembershipByIDParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.Member{}, pgerr.Map(err, "user not found", "membership already exists")
	}
	return memberFromActive(row), nil
}

func (r *Postgres) CreateMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error) {
	row, err := r.q.CreateMembership(ctx, sqlc.CreateMembershipParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.Membership{}, pgerr.Map(err, "user not found", "membership already exists")
	}
	return model.Membership{ID: row.ID, TenantID: row.TenantID, UserID: row.UserID, Status: row.Status, DeletedAt: pgconv.Time(row.DeletedAt)}, nil
}

func (r *Postgres) RestoreMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error) {
	row, err := r.q.RestoreMembership(ctx, sqlc.RestoreMembershipParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.Membership{}, pgerr.Map(err, "user not found", "membership already exists")
	}
	return model.Membership{ID: row.ID, TenantID: row.TenantID, UserID: row.UserID, Status: row.Status, DeletedAt: pgconv.Time(row.DeletedAt)}, nil
}

func (r *Postgres) SoftDeleteMembership(ctx context.Context, tenantID, userID uuid.UUID) (model.Membership, error) {
	row, err := r.q.SoftDeleteMembership(ctx, sqlc.SoftDeleteMembershipParams{TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.Membership{}, pgerr.Map(err, "user not found", "membership already exists")
	}
	return model.Membership{ID: row.ID, TenantID: row.TenantID, UserID: row.UserID, Status: row.Status, DeletedAt: pgconv.Time(row.DeletedAt)}, nil
}

func (r *Postgres) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Member, error) {
	rows, err := r.q.ListMembers(ctx, sqlc.ListMembersParams{
		TenantID:  tenantID,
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
	items := make([]model.Member, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.Member{
			ID:               row.ID,
			MembershipID:     row.MembershipID,
			Name:             row.Name,
			Email:            row.Email,
			Status:           row.Status,
			MembershipStatus: row.MembershipStatus,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
			DeletedAt:        pgconv.Time(row.DeletedAt),
		})
	}
	return items, nil
}

func (r *Postgres) Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error) {
	return r.q.CountMembers(ctx, sqlc.CountMembersParams{
		TenantID: tenantID,
		Status:   pagination.Optional(query.Status),
		Search:   pagination.Optional(query.Search),
	})
}

func mapUser(row sqlc.User) model.User {
	return model.User{
		ID:              row.ID,
		Name:            row.Name,
		Email:           row.Email,
		PasswordHash:    row.PasswordHash,
		Status:          row.Status,
		IsPlatformAdmin: row.IsPlatformAdmin,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       pgconv.Time(row.DeletedAt),
	}
}

func mapMembership(row sqlc.GetMembershipRow) model.Membership {
	return model.Membership{
		ID:            row.ID,
		TenantID:      row.TenantID,
		UserID:        row.UserID,
		Status:        row.Status,
		DeletedAt:     pgconv.Time(row.DeletedAt),
		Name:          row.Name,
		Email:         row.Email,
		UserStatus:    row.UserStatus,
		UserDeletedAt: pgconv.Time(row.UserDeletedAt),
	}
}

func memberFromActive(row sqlc.GetMembershipByIDRow) model.Member {
	return model.Member{
		ID:               row.UserID,
		MembershipID:     row.ID,
		Name:             row.Name,
		Email:            row.Email,
		Status:           row.UserStatus,
		MembershipStatus: row.Status,
		CreatedAt:        row.UserCreatedAt,
		UpdatedAt:        row.UserUpdatedAt,
		DeletedAt:        pgconv.Time(row.UserDeletedAt),
	}
}
