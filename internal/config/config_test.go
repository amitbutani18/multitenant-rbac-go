package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://rbac:rbac@localhost:5432/rbac?sslmode=disable")
	clearOptionalEnv(t)
	t.Setenv("JWT_SECRET", "abcdefghijklmnopqrstuvwxyz012345")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.App.Env != EnvDevelopment {
		t.Fatalf("env = %s", cfg.App.Env)
	}
	if cfg.App.LogLevel != "info" {
		t.Fatalf("log level = %s", cfg.App.LogLevel)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Fatalf("addr = %s", cfg.HTTP.Addr)
	}
	if cfg.HTTP.ReadTimeout != 10*time.Second {
		t.Fatalf("read timeout = %s", cfg.HTTP.ReadTimeout)
	}
	if cfg.Database.MaxConns != 10 || cfg.Database.MinConns != 2 {
		t.Fatalf("pool = %d/%d", cfg.Database.MaxConns, cfg.Database.MinConns)
	}
	if cfg.Redis.URL != "redis://localhost:6379/0" {
		t.Fatalf("redis url = %s", cfg.Redis.URL)
	}
}

func TestLoad_RequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", " ")
	clearOptionalEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected DATABASE_URL error")
	}
}

func TestLoad_RejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "env", key: "APP_ENV", val: "staging"},
		{name: "level", key: "LOG_LEVEL", val: "verbose"},
		{name: "conns", key: "DB_MAX_CONNS", val: "0"},
		{name: "duration", key: "HTTP_READ_TIMEOUT", val: "soon"},
		{name: "zero timeout", key: "DB_CONNECT_TIMEOUT", val: "0s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://localhost/rbac")
			clearOptionalEnv(t)
			t.Setenv(tt.key, tt.val)

			if _, err := Load(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLoad_RejectsMinConnsAboveMax(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/rbac")
	clearOptionalEnv(t)
	t.Setenv("DB_MAX_CONNS", "2")
	t.Setenv("DB_MIN_CONNS", "4")

	if _, err := Load(); err == nil {
		t.Fatal("expected pool bounds error")
	}
}

func clearOptionalEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"APP_ENV",
		"LOG_LEVEL",
		"HTTP_ADDR",
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT",
		"HTTP_SHUTDOWN_TIMEOUT",
		"DB_MAX_CONNS",
		"DB_MIN_CONNS",
		"DB_MAX_CONN_LIFETIME",
		"DB_MAX_CONN_IDLE_TIME",
		"DB_HEALTH_CHECK_PERIOD",
		"DB_CONNECT_TIMEOUT",
		"REDIS_URL",
		"PERMISSION_CACHE_TTL",
		"JWT_SECRET",
		"JWT_ISSUER",
		"ACCESS_TOKEN_TTL",
		"REFRESH_TOKEN_TTL",
		"SELECTION_TOKEN_TTL",
		"BCRYPT_COST",
	}
	for _, key := range keys {
		t.Setenv(key, "")
	}
}
