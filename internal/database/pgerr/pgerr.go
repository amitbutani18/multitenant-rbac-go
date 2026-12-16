// Package pgerr maps driver errors to application errors.
package pgerr

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
)

// Map converts no-row and constraint failures. Other errors are returned unchanged.
func Map(err error, notFound, conflict string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.NotFound(notFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperrors.Conflict(conflict)
		case "23503":
			return apperrors.NotFound(notFound)
		}
	}
	return err
}
