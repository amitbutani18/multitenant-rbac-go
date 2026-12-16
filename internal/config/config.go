// Package config loads process configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

type Config struct {
	App      App
	HTTP     HTTP
	Database Database
	Redis    Redis
	Auth     Auth
}

type App struct {
	Env      string
	LogLevel string
}

type HTTP struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type Database struct {
	URL               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	ConnectTimeout    time.Duration
}

type Redis struct {
	URL           string
	PermissionTTL time.Duration
}

type Auth struct {
	JWTSecret    string
	Issuer       string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	SelectionTTL time.Duration
	BcryptCost   int
}

func Load() (Config, error) {
	var cfg Config
	var err error

	cfg.App.Env, err = oneOf("APP_ENV", EnvDevelopment, EnvDevelopment, EnvTest, EnvProduction)
	if err != nil {
		return Config{}, err
	}
	cfg.App.LogLevel, err = oneOf(
		"LOG_LEVEL",
		"info",
		"trace", "debug", "info", "warn", "error", "fatal", "panic", "disabled",
	)
	if err != nil {
		return Config{}, err
	}

	cfg.HTTP.Addr = getenv("HTTP_ADDR", ":8080")
	if cfg.HTTP.Addr == "" {
		return Config{}, fmt.Errorf("HTTP_ADDR is required")
	}
	cfg.HTTP.ReadTimeout, err = duration("HTTP_READ_TIMEOUT", 10*time.Second, false)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.WriteTimeout, err = duration("HTTP_WRITE_TIMEOUT", 15*time.Second, false)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.IdleTimeout, err = duration("HTTP_IDLE_TIMEOUT", 60*time.Second, false)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.ShutdownTimeout, err = duration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second, false)
	if err != nil {
		return Config{}, err
	}

	cfg.Database.URL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if cfg.Database.URL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	maxConns, err := integer("DB_MAX_CONNS", 10, 1, 500)
	if err != nil {
		return Config{}, err
	}
	minConns, err := integer("DB_MIN_CONNS", 2, 0, 500)
	if err != nil {
		return Config{}, err
	}
	if minConns > maxConns {
		return Config{}, fmt.Errorf("DB_MIN_CONNS must be less than or equal to DB_MAX_CONNS")
	}
	cfg.Database.MaxConns = int32(maxConns)
	cfg.Database.MinConns = int32(minConns)

	cfg.Database.MaxConnLifetime, err = duration("DB_MAX_CONN_LIFETIME", 30*time.Minute, true)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.MaxConnIdleTime, err = duration("DB_MAX_CONN_IDLE_TIME", 5*time.Minute, true)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.HealthCheckPeriod, err = duration("DB_HEALTH_CHECK_PERIOD", time.Minute, false)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.ConnectTimeout, err = duration("DB_CONNECT_TIMEOUT", 30*time.Second, false)
	if err != nil {
		return Config{}, err
	}

	cfg.Redis.URL = getenv("REDIS_URL", "redis://localhost:6379/0")
	if cfg.Redis.URL == "" {
		return Config{}, fmt.Errorf("REDIS_URL is required")
	}
	cfg.Redis.PermissionTTL, err = duration("PERMISSION_CACHE_TTL", 10*time.Minute, false)
	if err != nil {
		return Config{}, err
	}

	cfg.Auth.JWTSecret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len(cfg.Auth.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	cfg.Auth.Issuer = getenv("JWT_ISSUER", "go-multitenant-rbac")
	cfg.Auth.AccessTTL, err = duration("ACCESS_TOKEN_TTL", 15*time.Minute, false)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth.RefreshTTL, err = duration("REFRESH_TOKEN_TTL", 168*time.Hour, false)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth.SelectionTTL, err = duration("SELECTION_TOKEN_TTL", 5*time.Minute, false)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth.BcryptCost, err = integer("BCRYPT_COST", 12, 4, 15)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func oneOf(key, fallback string, allowed ...string) (string, error) {
	value := getenv(key, fallback)
	for _, candidate := range allowed {
		if value == candidate {
			return value, nil
		}
	}
	return "", fmt.Errorf("%s must be one of %s", key, strings.Join(allowed, ", "))
}

func integer(key string, fallback, min, max int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	if value < min || value > max {
		return 0, fmt.Errorf("%s must be between %d and %d", key, min, max)
	}
	return value, nil
}

// duration parses a time.Duration. allowZero accepts 0 as an explicit unlimited value.
func duration(key string, fallback time.Duration, allowZero bool) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration", key)
	}
	if value < 0 || (value == 0 && !allowZero) {
		return 0, fmt.Errorf("%s must be greater than 0", key)
	}
	return value, nil
}
