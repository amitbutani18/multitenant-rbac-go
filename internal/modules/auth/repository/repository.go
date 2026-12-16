// Package repository persists refresh tokens and authentication lookups.
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgconv"
	"go-multitenant-rbac/internal/database/pgerr"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/auth/model"
)

// RefreshToken is a stored refresh token. The raw secret is never persisted.
type RefreshToken struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	TenantID     uuid.UUID
	MembershipID uuid.UUID
	FamilyID     uuid.UUID
	ExpiresAt    time.Time
	Revoked      bool
	Replaced     bool
}

type Repository interface {
	InsertRefresh(ctx context.Context, userID, tenantID, membershipID, familyID uuid.UUID, hash string, expires time.Time, userAgent, ip string) (RefreshToken, error)
	GetRefreshByHash(ctx context.Context, hash string) (RefreshToken, error)
	RevokeRefresh(ctx context.Context, id uuid.UUID, replacedBy *uuid.UUID) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID) error
	ListActiveMemberships(ctx context.Context, userID uuid.UUID) ([]model.Membership, error)
	GetAccessContext(ctx context.Context, membershipID, tenantID, userID uuid.UUID) (model.AccessContext, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) InsertRefresh(ctx context.Context, userID, tenantID, membershipID, familyID uuid.UUID, hash string, expires time.Time, userAgent, ip string) (RefreshToken, error) {
	row, err := r.q.InsertRefreshToken(ctx, sqlc.InsertRefreshTokenParams{
		UserID:       userID,
		TenantID:     tenantID,
		MembershipID: membershipID,
		FamilyID:     familyID,
		TokenHash:    hash,
		ExpiresAt:    expires,
		UserAgent:    userAgent,
		IpAddress:    ip,
	})
	if err != nil {
		return RefreshToken{}, err
	}
	return mapToken(row), nil
}

func (r *Postgres) GetRefreshByHash(ctx context.Context, hash string) (RefreshToken, error) {
	row, err := r.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return RefreshToken{}, pgerr.Map(err, "refresh token not found", "refresh token already exists")
	}
	return mapToken(row), nil
}

func (r *Postgres) RevokeRefresh(ctx context.Context, id uuid.UUID, replacedBy *uuid.UUID) error {
	return r.q.RevokeRefreshToken(ctx, sqlc.RevokeRefreshTokenParams{ID: id, ReplacedBy: pgconv.UUIDPtr(replacedBy)})
}

func (r *Postgres) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	return r.q.RevokeRefreshFamily(ctx, familyID)
}

func (r *Postgres) ListActiveMemberships(ctx context.Context, userID uuid.UUID) ([]model.Membership, error) {
	rows, err := r.q.ListActiveMemberships(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]model.Membership, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.Membership{
			MembershipID: row.MembershipID,
			TenantID:     row.TenantID,
			TenantName:   row.TenantName,
			TenantCode:   row.TenantCode,
		})
	}
	return items, nil
}

func (r *Postgres) GetAccessContext(ctx context.Context, membershipID, tenantID, userID uuid.UUID) (model.AccessContext, error) {
	row, err := r.q.GetAccessContext(ctx, sqlc.GetAccessContextParams{MembershipID: membershipID, TenantID: tenantID, UserID: userID})
	if err != nil {
		return model.AccessContext{}, pgerr.Map(err, "session not found", "session already exists")
	}
	return model.AccessContext{
		MembershipStatus: row.MembershipStatus,
		MembershipGone:   row.MembershipDeletedAt.Valid,
		TenantStatus:     row.TenantStatus,
		TenantGone:       row.TenantDeletedAt.Valid,
		UserStatus:       row.UserStatus,
		UserGone:         row.UserDeletedAt.Valid,
		PlatformAdmin:    row.IsPlatformAdmin,
	}, nil
}

func mapToken(row sqlc.RefreshToken) RefreshToken {
	return RefreshToken{
		ID:           row.ID,
		UserID:       row.UserID,
		TenantID:     row.TenantID,
		MembershipID: row.MembershipID,
		FamilyID:     row.FamilyID,
		ExpiresAt:    row.ExpiresAt,
		Revoked:      row.RevokedAt.Valid,
		Replaced:     row.ReplacedBy.Valid,
	}
}
