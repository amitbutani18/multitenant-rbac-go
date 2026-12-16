package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"go-multitenant-rbac/internal/config"
	"go-multitenant-rbac/internal/database"
	"go-multitenant-rbac/internal/platform/app"
	"go-multitenant-rbac/internal/platform/cache"
	"go-multitenant-rbac/internal/platform/logger"
	"go-multitenant-rbac/internal/platform/server"
	"go-multitenant-rbac/internal/platform/uow"
)

func main() {
	// A missing .env is expected in containers, where the environment is injected.
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.App)
	log.Info().
		Str("env", cfg.App.Env).
		Str("http_addr", cfg.HTTP.Addr).
		Str("database_host", database.Host(cfg.Database.URL)).
		Msg("starting")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	connectCtx, cancel := context.WithTimeout(ctx, cfg.Database.ConnectTimeout)
	pool, err := database.Connect(connectCtx, cfg.Database)
	cancel()
	if err != nil {
		log.Error().Err(err).Msg("database connection failed")
		os.Exit(1)
	}
	defer pool.Close()

	redisClient, err := cache.New(cfg.Redis.URL, cfg.Redis.PermissionTTL)
	if err != nil {
		log.Error().Err(err).Msg("redis configuration failed")
		os.Exit(1)
	}
	defer redisClient.Close()
	if err := redisClient.Ping(ctx); err != nil {
		log.Error().Err(err).Msg("redis connection failed")
		os.Exit(1)
	}

	log.Info().Int32("max_conns", pool.Stat().MaxConns()).Int32("min_conns", cfg.Database.MinConns).Msg("dependencies connected")

	handler := app.NewHandler(app.Deps{
		Config: cfg,
		Log:    log,
		Unit:   uow.New(pool),
		Cache:  redisClient,
		DB:     pool,
	})
	srv := server.New(cfg.HTTP, log, handler)
	if err := srv.Run(ctx, cfg.HTTP.ShutdownTimeout); err != nil {
		log.Error().Err(err).Msg("server stopped")
		os.Exit(1)
	}
}
