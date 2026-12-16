package logger

import (
	"bytes"
	"strings"
	"testing"

	"go-multitenant-rbac/internal/config"
)

func TestNewWriter_IncludesService(t *testing.T) {
	var buf bytes.Buffer
	log := NewWriter(config.App{Env: config.EnvProduction, LogLevel: "info"}, &buf)
	log.Info().Msg("ready")

	if !strings.Contains(buf.String(), `"service":"go-multitenant-rbac"`) {
		t.Fatalf("log = %s", buf.String())
	}
}
