# Architecture

## Request path

```mermaid
flowchart LR
  Client --> Chi
  Chi --> Middleware
  Middleware --> Handler
  Handler --> Service
  Service --> UoW
  UoW --> PostgreSQL
  Service --> Redis
```

Chi routes live in `internal/platform/app`. Middleware attaches a request ID, captures IP and user agent, writes an access log, and recovers panics. Authenticated routes then parse a JWT, check the Redis denylist, and re-read tenant, membership, and user status from PostgreSQL.

Handlers decode JSON with `DisallowUnknownFields` and validate struct tags. They pass the tenant from the principal into the service. Services own transactions, authorization-adjacent rules, cache invalidation, and audit writes. Repositories are sqlc queries bound to the current transaction.

## Tenant isolation

One database and one schema. Tenant-owned rows carry `tenant_id`.

The application never trusts `X-Tenant-ID`, a query parameter, or a body field as the tenant. Access tokens include `tenant_id` and `membership_id`. Platform tokens have type `platform` and no tenant. Selection tokens have type `select` and can only call `POST /api/v1/auth/select-tenant`.

Each unit of work sets session variables inside the transaction:

- `app.access_mode` = `tenant`, `platform`, or `identity`
- `app.tenant_id` = the token tenant in tenant mode

`identity` is limited to login, refresh, email lookup, and selection validation. `platform` is tenant administration. The API pool uses `rbac_app` (`NOSUPERUSER NOBYPASSRLS`). Migrations and seed use the `rbac` superuser, which bypasses row-level security. `CREATE ROLE` runs in Go before migrate because it cannot run inside golang-migrate's transaction.

Composite foreign keys keep a role assignment inside one tenant: `user_roles` references `(membership_id, tenant_id)` and `(role_id, tenant_id)`. A cross-tenant role id fails the foreign key and is returned as 404. Missing rows in another tenant are also 404, so the API does not confirm that the other tenant's record exists.

Row-level security is defense in depth. A query that forgets `tenant_id` still has to satisfy the policy for the session variable. Login looks up email in identity mode because a tenant-scoped select cannot see users who are not members yet. Creating a user does the same: PostgreSQL checks `INSERT ... RETURNING` against the `SELECT` policy, so the new identity is written in identity mode and the membership is written in the tenant transaction.

## Users and membership

`users` is a global identity. `lower(email)` is unique, including soft-deleted rows, so a restore cannot collide with a new account.

`tenant_users` is the membership. Deleting a user through the tenant API sets `tenant_users.deleted_at` for that tenant. It does not set `users.deleted_at`, so another tenant keeps the person. Restoring clears that membership deletion flag. Adding an existing email does not change the password.

Name and status on a member update the global user row. That is a deliberate tradeoff: one identity has one name and one disabled flag. Disabling a user blocks every tenant.

A new tenant gets an `admin` role and every catalog permission. The platform can pass an `admin` object on create, or call `POST /api/v1/tenants/{id}/members`, which is the bootstrap path before any tenant token exists.

## RBAC

Permissions are a seeded catalog of `resource:action` codes. Runtime APIs grant and revoke them on roles. They do not insert new catalog rows.

| Permission | Routes |
| --- | --- |
| `user:create` | `POST /users` |
| `user:read` | `GET /users`, `GET /users/{id}` |
| `user:update` | `PUT /users/{id}`, `POST /users/{id}/restore` |
| `user:delete` | `DELETE /users/{id}` |
| `role:create` | `POST /roles` |
| `role:read` | Role reads, `GET /permissions`, role permission reads, user role reads |
| `role:update` | Role update, assign, remove, grant, revoke |
| `role:delete` | `DELETE /roles/{id}` |
| `audit:read` | `GET /audit-logs` |

`Allows` reads Redis key `perm:{tenantID}:{userID}`. A cache miss or cache read error falls through to PostgreSQL. After a role or grant change, the service invalidates members of that role. If invalidation fails after the database commit, the API returns 503 so the client does not keep using a stale allow.

## Tokens

Access, platform, and selection tokens are HS256 JWTs. Claims: `sub`, `jti`, `iss`, `iat`, `exp`, `typ`, and for access tokens `tenant_id` and `membership_id`. Issuer default is `go-multitenant-rbac`. Access TTL is 15 minutes. Selection TTL is 5 minutes.

Refresh tokens are 32 random bytes, returned as hex. The database stores SHA-256. Rotation keeps `family_id`, sets `revoked_at` and `replaced_by`, and issues a new secret. Presenting a revoked or replaced token revokes the family and commits that revoke before the 401. An expired refresh token is 401 and does not revoke the family.

Logout writes `revoked:jti:{jti}` first. If Redis is down, logout and later denylist checks return 503. A successful denylist write is followed by refresh-family revocation.

## Audit

`audit_logs` is append-only. `rbac_app` has `SELECT` and `INSERT` only. A trigger rejects `UPDATE` and `DELETE`. There is no update or delete API.

Login failure is written in a separate identity transaction so the failure record commits when the login transaction returns an error. Successful login often has a null `tenant_id` until the caller selects a tenant. Tenant-scoped mutations record the token tenant.

## Scaling notes

The API is stateless aside from Redis. Additional instances share PostgreSQL and Redis. Permission checks are a cached read. Refresh rotation and audit inserts are the write hot spots and stay on the primary.

List queries use an allowlisted sort column and `CASE` expressions. Limits cap at 100.

## Tradeoffs

- Shared schema is simpler to migrate and query than a database per tenant. A bug that drops the session variable is mitigated by forced RLS, not by a separate database.
- Global email makes one person straightforward across tenants and makes tenant-local duplicate emails impossible.
- Permissions stay out of the JWT so a grant takes effect on the next cache miss or invalidation, without waiting for access-token expiry.
- Cache invalidation failure is 503 after a successful write. The write is durable. The client should retry the read.
- Platform administration is a boolean on the user, rechecked in the database, rather than a tenant of its own.

## Later work

Per-tenant membership status updates (the column exists; the API suspends the whole tenant or disables the global user). Permission catalog administration. Refresh-token reuse alerting. Read replicas for list endpoints once session variables are set on every connection.
