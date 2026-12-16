package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
)

// Migrate creates the application role and applies versioned migrations.
// The role used here owns the schema. The API connects as rbac_app.
func Migrate(ctx context.Context, databaseURL, migrationDir string) error {
	if err := ensureAppRole(ctx, databaseURL); err != nil {
		return err
	}
	absMigrations, err := filepath.Abs(migrationDir)
	if err != nil {
		return err
	}
	source := (&url.URL{Scheme: "file", Path: filepath.ToSlash(absMigrations)}).String()
	migrator, err := migrate.New(source, databaseURL)
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}
	defer migrator.Close()
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

func Apply(ctx context.Context, databaseURL, migrationDir, seedFile string) error {
	if err := Migrate(ctx, databaseURL, migrationDir); err != nil {
		return err
	}
	return execFile(ctx, databaseURL, seedFile)
}

func Seed(ctx context.Context, databaseURL, seedFile string) error {
	return execFile(ctx, databaseURL, seedFile)
}

func ensureAppRole(ctx context.Context, databaseURL string) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect migrator: %w", err)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'rbac_app')").Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = conn.Exec(ctx, "CREATE ROLE rbac_app LOGIN PASSWORD 'rbac_app' NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE")
	if err != nil {
		return fmt.Errorf("create rbac_app: %w", err)
	}
	return nil
}

func execFile(ctx context.Context, databaseURL, path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read seed: %w", err)
	}
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect seed: %w", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.PgConn().Exec(ctx, string(body)).ReadAll(); err != nil {
		return fmt.Errorf("apply seed: %w", err)
	}
	return nil
}
