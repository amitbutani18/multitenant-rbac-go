package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"go-multitenant-rbac/internal/config"
	"go-multitenant-rbac/internal/database"
	"go-multitenant-rbac/internal/modules/auth/model"
	"go-multitenant-rbac/internal/platform/app"
	"go-multitenant-rbac/internal/platform/cache"
	"go-multitenant-rbac/internal/platform/logger"
	"go-multitenant-rbac/internal/platform/uow"
)

var server *httptest.Server

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("rbac"),
		postgres.WithUsername("rbac"),
		postgres.WithPassword("rbac"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		panic(err)
	}
	ownerDSN, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}
	root := moduleRoot()
	if err := database.Apply(ctx, ownerDSN, filepath.Join(root, "database/migrations"), filepath.Join(root, "database/seed/seed.sql")); err != nil {
		panic(err)
	}

	appDSN := strings.Replace(ownerDSN, "rbac:rbac@", "rbac_app:rbac_app@", 1)
	cfg := testConfig()
	pool, err := database.Connect(ctx, config.Database{
		URL: appDSN, MaxConns: 5, MinConns: 1,
		MaxConnLifetime: time.Minute, MaxConnIdleTime: time.Minute,
		HealthCheckPeriod: time.Minute, ConnectTimeout: 15 * time.Second,
	})
	if err != nil {
		panic(err)
	}
	redisServer, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	redisClient, err := cache.New("redis://"+redisServer.Addr()+"/0", time.Minute)
	if err != nil {
		panic(err)
	}

	server = httptest.NewServer(app.NewHandler(app.Deps{
		Config: cfg,
		Log:    logger.New(cfg.App),
		Unit:   uow.New(pool),
		Cache:  redisClient,
		DB:     pool,
	}))
	code := m.Run()
	server.Close()
	pool.Close()
	redisClient.Close()
	redisServer.Close()
	_ = container.Terminate(context.Background())
	os.Exit(code)
}

func TestTenantIsolationAndRBAC(t *testing.T) {
	platform := login(t, "admin@platform.local", "PlatformAdmin#123").PlatformToken
	if platform == "" {
		t.Fatal("platform token missing")
	}

	tenantA := createTenant(t, platform, "Isolation A", "iso-a", "Alice Admin", "alice@iso-a.test")
	tenantB := createTenant(t, platform, "Isolation B", "iso-b", "Bob Admin", "bob@iso-b.test")
	alice := login(t, "alice@iso-a.test", "Password123!")
	bob := login(t, "bob@iso-b.test", "Password123!")
	if alice.AccessToken == "" || bob.AccessToken == "" {
		t.Fatal("expected tenant access tokens")
	}

	created := createUser(t, alice.AccessToken, "Cara", "cara@iso-a.test")
	bobUser := createUser(t, bob.AccessToken, "Ben", "ben@iso-b.test")

	t.Run("tenant A cannot read tenant B user", func(t *testing.T) {
		status, _ := do(t, http.MethodGet, "/api/v1/users/"+bobUser.ID, alice.AccessToken, nil)
		if status != http.StatusNotFound {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("tenant A cannot update tenant B user", func(t *testing.T) {
		status, _ := do(t, http.MethodPut, "/api/v1/users/"+bobUser.ID, alice.AccessToken, map[string]string{"name": "Hijack", "status": "disabled"})
		if status != http.StatusNotFound {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("tenant A cannot delete tenant B user", func(t *testing.T) {
		status, _ := do(t, http.MethodDelete, "/api/v1/users/"+bobUser.ID, alice.AccessToken, nil)
		if status != http.StatusNotFound {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("tenant A role cannot be assigned to tenant B user", func(t *testing.T) {
		role := createRole(t, alice.AccessToken, "analyst")
		status, _ := do(t, http.MethodPost, "/api/v1/users/"+bobUser.ID+"/roles", alice.AccessToken, map[string]any{"role_ids": []string{role.ID}})
		if status != http.StatusNotFound {
			t.Fatalf("status = %d", status)
		}
		foreign := createRole(t, bob.AccessToken, "foreign")
		status, _ = do(t, http.MethodPost, "/api/v1/users/"+created.ID+"/roles", alice.AccessToken, map[string]any{"role_ids": []string{foreign.ID}})
		if status != http.StatusNotFound {
			t.Fatalf("foreign role status = %d", status)
		}
	})
	t.Run("tenant A permission does not reveal tenant B", func(t *testing.T) {
		status, body := do(t, http.MethodGet, "/api/v1/users?q=ben@iso-b.test", alice.AccessToken, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d", status)
		}
		if strings.Contains(string(body), "ben@iso-b.test") {
			t.Fatalf("search leaked tenant B: %s", body)
		}
	})
	t.Run("request body tenant_id cannot override the token", func(t *testing.T) {
		status, _ := do(t, http.MethodPost, "/api/v1/users", alice.AccessToken, map[string]string{
			"name": "Eve", "email": "eve@iso-a.test", "password": "Password123!", "tenant_id": tenantB,
		})
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("suspended tenant cannot access protected resources", func(t *testing.T) {
		status, _ := do(t, http.MethodPatch, "/api/v1/tenants/"+tenantA+"/status", platform, map[string]string{"status": "suspended"})
		if status != http.StatusOK {
			t.Fatalf("suspend status = %d", status)
		}
		t.Cleanup(func() {
			do(t, http.MethodPatch, "/api/v1/tenants/"+tenantA+"/status", platform, map[string]string{"status": "active"})
		})
		status, _ = do(t, http.MethodGet, "/api/v1/users", alice.AccessToken, nil)
		if status != http.StatusForbidden {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("invalid jwt returns 401", func(t *testing.T) {
		status, _ := do(t, http.MethodGet, "/api/v1/users", "not-a-jwt", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d", status)
		}
	})
	t.Run("missing permission returns 403", func(t *testing.T) {
		viewer := createUser(t, alice.AccessToken, "Vera", "vera@iso-a.test")
		role := createRole(t, alice.AccessToken, "reader")
		permissionID := permissionByCode(t, alice.AccessToken, "user:read")
		status, _ := do(t, http.MethodPost, "/api/v1/roles/"+role.ID+"/permissions", alice.AccessToken, map[string]any{"permission_ids": []string{permissionID}})
		if status != http.StatusOK {
			t.Fatalf("grant status = %d", status)
		}
		status, _ = do(t, http.MethodPost, "/api/v1/users/"+viewer.ID+"/roles", alice.AccessToken, map[string]any{"role_ids": []string{role.ID}})
		if status != http.StatusOK {
			t.Fatalf("assign status = %d", status)
		}
		viewSession := login(t, "vera@iso-a.test", "Password123!")
		status, _ = do(t, http.MethodPost, "/api/v1/users", viewSession.AccessToken, map[string]string{
			"name": "Nope", "email": "nope@iso-a.test", "password": "Password123!",
		})
		if status != http.StatusForbidden {
			t.Fatalf("status = %d", status)
		}
	})
}

func TestRefreshRotationReuseAuditAndSoftDelete(t *testing.T) {
	platform := login(t, "admin@platform.local", "PlatformAdmin#123").PlatformToken
	tenantID := createTenant(t, platform, "Refresh Co", "refresh-co", "Rita", "rita@refresh.test")
	session := login(t, "rita@refresh.test", "Password123!")

	status, refreshedRaw := do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": session.RefreshToken})
	if status != http.StatusOK {
		t.Fatalf("refresh status = %d body = %s", status, refreshedRaw)
	}
	refreshed := decodeData[model.Session](t, refreshedRaw)
	status, _ = do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": session.RefreshToken})
	if status != http.StatusUnauthorized {
		t.Fatalf("reuse status = %d", status)
	}
	status, _ = do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": refreshed.RefreshToken})
	if status != http.StatusUnauthorized {
		t.Fatalf("family after reuse status = %d", status)
	}

	session = login(t, "rita@refresh.test", "Password123!")
	status, auditBody := do(t, http.MethodGet, "/api/v1/audit-logs?action=auth.login.success", session.AccessToken, nil)
	if status != http.StatusOK || !strings.Contains(string(auditBody), "auth.login.success") {
		t.Fatalf("audit status = %d body = %s", status, auditBody)
	}

	created := createUser(t, session.AccessToken, "Sam", "sam@refresh.test")
	status, _ = do(t, http.MethodDelete, "/api/v1/users/"+created.ID, session.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("delete status = %d", status)
	}
	status, _ = do(t, http.MethodGet, "/api/v1/users/"+created.ID, session.AccessToken, nil)
	if status != http.StatusNotFound {
		t.Fatalf("deleted read status = %d", status)
	}
	status, _ = do(t, http.MethodPost, "/api/v1/users/"+created.ID+"/restore", session.AccessToken, map[string]string{})
	if status != http.StatusOK {
		t.Fatalf("restore status = %d", status)
	}

	_ = tenantID
}

func TestMultipleMembershipsRequireSelection(t *testing.T) {
	platform := login(t, "admin@platform.local", "PlatformAdmin#123").PlatformToken
	first := createTenant(t, platform, "North", "north-co", "Nina", "nina@north.test")
	second := createTenant(t, platform, "South", "south-co", "Nina South", "nina.south@south.test")
	status, _ := do(t, http.MethodPost, "/api/v1/tenants/"+second+"/members", platform, map[string]string{
		"name": "Nina", "email": "nina@north.test", "password": "Password123!",
	})
	if status != http.StatusCreated {
		t.Fatalf("second membership status = %d", status)
	}
	session := login(t, "nina@north.test", "Password123!")
	if session.SelectionToken == "" || session.AccessToken != "" || len(session.Memberships) != 2 {
		t.Fatalf("session = %+v", session)
	}
	status, selectedRaw := do(t, http.MethodPost, "/api/v1/auth/select-tenant", session.SelectionToken, map[string]string{"tenant_id": first})
	if status != http.StatusOK {
		t.Fatalf("select status = %d body = %s", status, selectedRaw)
	}
	selected := decodeData[model.Session](t, selectedRaw)
	status, _ = do(t, http.MethodGet, "/api/v1/users", selected.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("selected access status = %d", status)
	}
}

type entity struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Code  string `json:"code"`
}

type permissionEntity struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code string `json:"code"`
	} `json:"error"`
}

func login(t *testing.T, email, password string) model.Session {
	t.Helper()
	status, body := do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
	if status != http.StatusOK {
		t.Fatalf("login %s status = %d body = %s", email, status, body)
	}
	return decodeData[model.Session](t, body)
}

func createTenant(t *testing.T, token, name, code, adminName, adminEmail string) string {
	t.Helper()
	status, body := do(t, http.MethodPost, "/api/v1/tenants", token, map[string]any{
		"name": name, "code": code,
		"admin": map[string]string{"name": adminName, "email": adminEmail, "password": "Password123!"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create tenant status = %d body = %s", status, body)
	}
	return decodeData[entity](t, body).ID
}

func createUser(t *testing.T, token, name, email string) entity {
	t.Helper()
	status, body := do(t, http.MethodPost, "/api/v1/users", token, map[string]string{
		"name": name, "email": email, "password": "Password123!",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status = %d body = %s", status, body)
	}
	return decodeData[entity](t, body)
}

func createRole(t *testing.T, token, name string) entity {
	t.Helper()
	status, body := do(t, http.MethodPost, "/api/v1/roles", token, map[string]string{"name": name, "description": "test"})
	if status != http.StatusCreated {
		t.Fatalf("create role status = %d body = %s", status, body)
	}
	return decodeData[entity](t, body)
}

func permissionByCode(t *testing.T, token, code string) string {
	t.Helper()
	status, body := do(t, http.MethodGet, "/api/v1/permissions?limit=100", token, nil)
	if status != http.StatusOK {
		t.Fatalf("permissions status = %d body = %s", status, body)
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	var items []permissionEntity
	if err := json.Unmarshal(env.Data, &items); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Code == code {
			return item.ID
		}
	}
	t.Fatalf("permission %s not found", code)
	return ""
}

func do(t *testing.T, method, path, token string, payload any) (int, []byte) {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, server.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, raw
}

func decodeData[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data: %v body = %s", err, raw)
	}
	return value
}

func testConfig() config.Config {
	return config.Config{
		App: config.App{Env: config.EnvTest, LogLevel: "error"},
		Auth: config.Auth{
			JWTSecret:    "abcdefghijklmnopqrstuvwxyz012345",
			Issuer:       "go-multitenant-rbac",
			AccessTTL:    15 * time.Minute,
			RefreshTTL:   time.Hour,
			SelectionTTL: 5 * time.Minute,
			BcryptCost:   4,
		},
		Redis: config.Redis{PermissionTTL: time.Minute},
	}
}

func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found")
		}
		dir = parent
	}
}

var _ = uuid.Nil
