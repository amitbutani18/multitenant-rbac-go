// Package uow opens transactions and sets the tenant session variables used by row-level security.
package uow

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-multitenant-rbac/internal/database/sqlc"
	auditrepo "go-multitenant-rbac/internal/modules/audit/repository"
	authrepo "go-multitenant-rbac/internal/modules/auth/repository"
	permrepo "go-multitenant-rbac/internal/modules/permission/repository"
	rolerepo "go-multitenant-rbac/internal/modules/role/repository"
	tenantrepo "go-multitenant-rbac/internal/modules/tenant/repository"
	userrepo "go-multitenant-rbac/internal/modules/user/repository"
)

const (
	modeTenant   = "tenant"
	modePlatform = "platform"
	modeIdentity = "identity"
)

type Unit struct {
	Tenants     tenantrepo.Repository
	Users       userrepo.Repository
	Roles       rolerepo.Repository
	Permissions permrepo.Repository
	Auth        authrepo.Repository
	Audit       auditrepo.Repository
}

// Transactor runs work inside a transaction with the access mode required by row-level security.
type Transactor interface {
	WithinTenant(ctx context.Context, tenantID uuid.UUID, fn func(Unit) error) error
	WithinPlatform(ctx context.Context, fn func(Unit) error) error
	WithinIdentity(ctx context.Context, fn func(Unit) error) error
}

type Manager struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool}
}

func (m *Manager) WithinTenant(ctx context.Context, tenantID uuid.UUID, fn func(Unit) error) error {
	return m.within(ctx, modeTenant, tenantID.String(), fn)
}

func (m *Manager) WithinPlatform(ctx context.Context, fn func(Unit) error) error {
	return m.within(ctx, modePlatform, "", fn)
}

// WithinIdentity is reserved for login, refresh, and email lookup before a tenant is selected.
func (m *Manager) WithinIdentity(ctx context.Context, fn func(Unit) error) error {
	return m.within(ctx, modeIdentity, "", fn)
}

func (m *Manager) within(ctx context.Context, mode, tenantID string, fn func(Unit) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "SELECT set_config('app.access_mode', $1, true)", mode); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenantID); err != nil {
		return err
	}

	queries := sqlc.New(tx)
	unit := Unit{
		Tenants:     tenantrepo.New(queries),
		Users:       userrepo.New(queries),
		Roles:       rolerepo.New(queries),
		Permissions: permrepo.New(queries),
		Auth:        authrepo.New(queries),
		Audit:       auditrepo.New(queries),
	}
	if err := fn(unit); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
