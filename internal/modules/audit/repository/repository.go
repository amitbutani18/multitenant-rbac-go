// Package repository appends and lists audit records.
package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/database/pgconv"
	"go-multitenant-rbac/internal/database/sqlc"
	"go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/pkg/pagination"
)

// Repository is the audit persistence boundary. It has no update or delete method.
type Repository interface {
	Write(ctx context.Context, event model.Event) error
	List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Record, error)
	Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error)
}

type Postgres struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Postgres {
	return &Postgres{q: q}
}

func (r *Postgres) Write(ctx context.Context, event model.Event) error {
	metadata := json.RawMessage(`{}`)
	if event.Metadata != nil {
		body, err := json.Marshal(event.Metadata)
		if err != nil {
			return err
		}
		metadata = body
	}
	return r.q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
		TenantID:    pgconv.UUIDPtr(event.TenantID),
		ActorUserID: pgconv.UUIDPtr(event.ActorUserID),
		Action:      event.Action,
		TargetType:  event.TargetType,
		TargetID:    pgconv.UUIDPtr(event.TargetID),
		Metadata:    metadata,
		IpAddress:   event.IPAddress,
		UserAgent:   event.UserAgent,
	})
}

func (r *Postgres) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Record, error) {
	rows, err := r.q.ListAuditLogs(ctx, sqlc.ListAuditLogsParams{
		TenantID:   pgconv.UUIDValue(tenantID),
		Action:     pagination.Optional(query.Action),
		TargetType: pagination.Optional(query.Target),
		RowOffset:  query.Offset,
		RowLimit:   int32(query.Limit),
	})
	if err != nil {
		return nil, err
	}
	items := make([]model.Record, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.Record{
			ID:          row.ID,
			TenantID:    pgconv.UUID(row.TenantID),
			ActorUserID: pgconv.UUID(row.ActorUserID),
			Action:      row.Action,
			TargetType:  row.TargetType,
			TargetID:    pgconv.UUID(row.TargetID),
			Metadata:    row.Metadata,
			IPAddress:   row.IpAddress,
			UserAgent:   row.UserAgent,
			CreatedAt:   row.CreatedAt,
		})
	}
	return items, nil
}

func (r *Postgres) Count(ctx context.Context, tenantID uuid.UUID, query pagination.Query) (int64, error) {
	return r.q.CountAuditLogs(ctx, sqlc.CountAuditLogsParams{
		TenantID:   pgconv.UUIDValue(tenantID),
		Action:     pagination.Optional(query.Action),
		TargetType: pagination.Optional(query.Target),
	})
}
