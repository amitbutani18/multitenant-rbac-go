// Package logger builds the process logger.
package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"

	"go-multitenant-rbac/internal/config"
)

const serviceName = "go-multitenant-rbac"

// New returns a logger that writes JSON in production and a console log otherwise.
func New(cfg config.App) zerolog.Logger {
	return NewWriter(cfg, os.Stdout)
}

// NewWriter builds a logger for the given writer. Tests use it to capture output.
func NewWriter(cfg config.App, out io.Writer) zerolog.Logger {
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.TimeFieldFormat = time.RFC3339Nano

	writer := out
	if cfg.Env != config.EnvProduction {
		writer = zerolog.ConsoleWriter{Out: out, TimeFormat: time.RFC3339}
	}

	return zerolog.New(writer).Level(level).With().Timestamp().Str("service", serviceName).Logger()
}
