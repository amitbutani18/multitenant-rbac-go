package database

import (
	"context"
	"strings"
	"testing"
	"time"

	"go-multitenant-rbac/internal/config"
)

func TestConnect_RejectsInvalidURL(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := Connect(ctx, config.Database{URL: "://not-a-database"})
	if err == nil {
		t.Fatal("expected parse error")
	}
	if strings.Contains(err.Error(), "rbac:rbac") {
		t.Fatal("error leaked credentials")
	}
}

func TestHost_RedactsCredentials(t *testing.T) {
	got := Host("postgres://rbac:secret@db.internal:5432/rbac?sslmode=disable")
	if got != "db.internal:5432" {
		t.Fatalf("host = %s", got)
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "rbac") {
		t.Fatalf("host leaked credentials: %s", got)
	}
}

func TestHost_UnknownOnBlank(t *testing.T) {
	if got := Host("not a url"); got != "unknown" {
		t.Fatalf("host = %s", got)
	}
}
