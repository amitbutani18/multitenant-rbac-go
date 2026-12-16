// Package service lists immutable audit records.
package service

import (
	"context"

	"github.com/google/uuid"

	"go-multitenant-rbac/internal/modules/audit/model"
	"go-multitenant-rbac/internal/pkg/pagination"
	"go-multitenant-rbac/internal/platform/uow"
)

type Service struct {
	tx uow.Transactor
}

func New(tx uow.Transactor) *Service {
	return &Service{tx: tx}
}

// List returns a page of audit records. Records cannot be changed through this service.
func (s *Service) List(ctx context.Context, tenantID uuid.UUID, query pagination.Query) ([]model.Record, int64, error) {
	var (
		items []model.Record
		total int64
	)
	err := s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		total, err = unit.Audit.Count(ctx, tenantID, query)
		if err != nil {
			return err
		}
		items, err = unit.Audit.List(ctx, tenantID, query)
		return err
	})
	return items, total, err
}
