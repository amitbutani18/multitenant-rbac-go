// Package app wires HTTP routes to application services.
package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"

	"go-multitenant-rbac/internal/config"
	"go-multitenant-rbac/internal/middleware"
	audithandler "go-multitenant-rbac/internal/modules/audit/handler"
	auditsvc "go-multitenant-rbac/internal/modules/audit/service"
	authhandler "go-multitenant-rbac/internal/modules/auth/handler"
	authsvc "go-multitenant-rbac/internal/modules/auth/service"
	permhandler "go-multitenant-rbac/internal/modules/permission/handler"
	permmodel "go-multitenant-rbac/internal/modules/permission/model"
	permsvc "go-multitenant-rbac/internal/modules/permission/service"
	rolehandler "go-multitenant-rbac/internal/modules/role/handler"
	rolesvc "go-multitenant-rbac/internal/modules/role/service"
	tenanthandler "go-multitenant-rbac/internal/modules/tenant/handler"
	tenantsvc "go-multitenant-rbac/internal/modules/tenant/service"
	userhandler "go-multitenant-rbac/internal/modules/user/handler"
	usersvc "go-multitenant-rbac/internal/modules/user/service"
	"go-multitenant-rbac/internal/pkg/jwt"
	"go-multitenant-rbac/internal/pkg/password"
	"go-multitenant-rbac/internal/platform/cache"
	"go-multitenant-rbac/internal/platform/health"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/swagger"
	"go-multitenant-rbac/internal/platform/uow"
)

type Deps struct {
	Config config.Config
	Log    zerolog.Logger
	Unit   uow.Transactor
	Cache  *cache.Redis
	DB     health.Pinger
}

func NewHandler(deps Deps) http.Handler {
	hasher := password.Hasher{Cost: deps.Config.Auth.BcryptCost}
	tokens := jwt.New(jwt.Config{
		Secret:       deps.Config.Auth.JWTSecret,
		Issuer:       deps.Config.Auth.Issuer,
		AccessTTL:    deps.Config.Auth.AccessTTL,
		RefreshTTL:   deps.Config.Auth.RefreshTTL,
		SelectionTTL: deps.Config.Auth.SelectionTTL,
	})

	authService := authsvc.New(deps.Unit, tokens, hasher, deps.Cache)
	tenantService := tenantsvc.New(deps.Unit, hasher)
	userService := usersvc.New(deps.Unit, hasher, deps.Cache)
	roleService := rolesvc.New(deps.Unit, deps.Cache)
	permissionService := permsvc.New(deps.Unit, deps.Cache)
	auditService := auditsvc.New(deps.Unit)

	authHTTP := authhandler.New(authService)
	tenantHTTP := tenanthandler.New(tenantService)
	userHTTP := userhandler.New(userService)
	roleHTTP := rolehandler.New(roleService)
	permissionHTTP := permhandler.New(permissionService)
	auditHTTP := audithandler.New(auditService)

	access := middleware.Authenticate(tokens, authService.CheckDenylist, jwt.TypeAccess, authService.ValidateAccess)
	platform := middleware.Authenticate(tokens, authService.CheckDenylist, jwt.TypePlatform, authService.ValidatePlatform)
	selection := middleware.Authenticate(tokens, authService.CheckDenylist, jwt.TypeSelect, authService.ValidateSelection)
	permit := func(code string) func(http.Handler) http.Handler {
		return middleware.RequirePermission(permissionService.Allows, code)
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID(deps.Log))
	router.Use(requestmeta.Middleware)
	router.Use(middleware.AccessLog)
	router.Use(middleware.Recover)

	healthHandler := health.NewHandler(
		health.Check{Name: "database", Ping: deps.DB},
		health.Check{Name: "redis", Ping: deps.Cache},
	)
	router.Get("/health", healthHandler.Liveness)
	router.Get("/ready", healthHandler.Readiness)
	swagger.Register(router)

	router.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authHTTP.Register)
		r.Post("/auth/login", authHTTP.Login)
		r.Post("/auth/refresh", authHTTP.Refresh)
		r.With(selection).Post("/auth/select-tenant", authHTTP.SelectTenant)
		r.With(access).Post("/auth/logout", authHTTP.Logout)

		r.Group(func(r chi.Router) {
			r.Use(platform)
			r.Post("/tenants", tenantHTTP.Create)
			r.Get("/tenants", tenantHTTP.List)
			r.Get("/tenants/{id}", tenantHTTP.Get)
			r.Put("/tenants/{id}", tenantHTTP.Update)
			r.Patch("/tenants/{id}/status", tenantHTTP.SetStatus)
			r.Post("/tenants/{id}/members", tenantHTTP.AddMember)
		})

		r.Group(func(r chi.Router) {
			r.Use(access)
			r.With(permit(permmodel.UserCreate)).Post("/users", userHTTP.Create)
			r.With(permit(permmodel.UserRead)).Get("/users", userHTTP.List)
			r.With(permit(permmodel.UserRead)).Get("/users/{id}", userHTTP.Get)
			r.With(permit(permmodel.UserUpdate)).Put("/users/{id}", userHTTP.Update)
			r.With(permit(permmodel.UserDelete)).Delete("/users/{id}", userHTTP.Delete)
			r.With(permit(permmodel.UserUpdate)).Post("/users/{id}/restore", userHTTP.Restore)

			r.With(permit(permmodel.RoleUpdate)).Post("/users/{id}/roles", roleHTTP.Assign)
			r.With(permit(permmodel.RoleRead)).Get("/users/{id}/roles", roleHTTP.ListForUser)
			r.With(permit(permmodel.RoleUpdate)).Delete("/users/{id}/roles/{roleId}", roleHTTP.Remove)

			r.With(permit(permmodel.RoleCreate)).Post("/roles", roleHTTP.Create)
			r.With(permit(permmodel.RoleRead)).Get("/roles", roleHTTP.List)
			r.With(permit(permmodel.RoleRead)).Get("/roles/{id}", roleHTTP.Get)
			r.With(permit(permmodel.RoleUpdate)).Put("/roles/{id}", roleHTTP.Update)
			r.With(permit(permmodel.RoleDelete)).Delete("/roles/{id}", roleHTTP.Delete)

			r.With(permit(permmodel.RoleRead)).Get("/permissions", permissionHTTP.List)
			r.With(permit(permmodel.RoleUpdate)).Post("/roles/{id}/permissions", permissionHTTP.Grant)
			r.With(permit(permmodel.RoleRead)).Get("/roles/{id}/permissions", permissionHTTP.ListForRole)
			r.With(permit(permmodel.RoleUpdate)).Delete("/roles/{id}/permissions/{permissionId}", permissionHTTP.Revoke)

			r.With(permit(permmodel.AuditRead)).Get("/audit-logs", auditHTTP.List)
		})
	})

	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpNotFound(w, r)
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpMethodNotAllowed(w, r)
	})
	return router
}
