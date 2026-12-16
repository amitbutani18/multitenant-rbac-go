-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, status)
VALUES (@name, @email, @password_hash, 'active')
RETURNING id, name, email, password_hash, status, is_platform_admin, created_at, updated_at, deleted_at;

-- name: GetUserByEmail :one
SELECT id, name, email, password_hash, status, is_platform_admin, created_at, updated_at, deleted_at
FROM users
WHERE lower(email) = lower(@email::text);

-- name: GetUserByID :one
SELECT id, name, email, password_hash, status, is_platform_admin, created_at, updated_at, deleted_at
FROM users
WHERE id = @id;

-- name: UpdateUser :one
UPDATE users
SET name = @name,
    status = @status
WHERE id = @id
  AND deleted_at IS NULL
RETURNING id, name, email, password_hash, status, is_platform_admin, created_at, updated_at, deleted_at;

-- name: GetMembership :one
SELECT tu.id, tu.tenant_id, tu.user_id, tu.status, tu.created_at, tu.updated_at, tu.deleted_at,
       u.name, u.email, u.status AS user_status, u.created_at AS user_created_at, u.updated_at AS user_updated_at, u.deleted_at AS user_deleted_at
FROM tenant_users tu
JOIN users u ON u.id = tu.user_id
WHERE tu.tenant_id = @tenant_id
  AND tu.user_id = @user_id;

-- name: GetMembershipByID :one
SELECT tu.id, tu.tenant_id, tu.user_id, tu.status, tu.created_at, tu.updated_at, tu.deleted_at,
       u.name, u.email, u.status AS user_status, u.created_at AS user_created_at, u.updated_at AS user_updated_at, u.deleted_at AS user_deleted_at
FROM tenant_users tu
JOIN users u ON u.id = tu.user_id
WHERE tu.tenant_id = @tenant_id
  AND tu.user_id = @user_id
  AND tu.deleted_at IS NULL
  AND u.deleted_at IS NULL;

-- name: CreateMembership :one
INSERT INTO tenant_users (tenant_id, user_id, status)
VALUES (@tenant_id, @user_id, 'active')
RETURNING id, tenant_id, user_id, status, created_at, updated_at, deleted_at;

-- name: RestoreMembership :one
UPDATE tenant_users
SET deleted_at = NULL,
    status = 'active'
WHERE tenant_id = @tenant_id
  AND user_id = @user_id
  AND deleted_at IS NOT NULL
RETURNING id, tenant_id, user_id, status, created_at, updated_at, deleted_at;

-- name: SoftDeleteMembership :one
UPDATE tenant_users
SET deleted_at = now()
WHERE tenant_id = @tenant_id
  AND user_id = @user_id
  AND deleted_at IS NULL
RETURNING id, tenant_id, user_id, status, created_at, updated_at, deleted_at;

-- name: ListMembers :many
SELECT u.id, u.name, u.email, u.status, u.created_at, u.updated_at, u.deleted_at,
       tu.id AS membership_id, tu.status AS membership_status
FROM users u
JOIN tenant_users tu ON tu.user_id = u.id
WHERE tu.tenant_id = @tenant_id
  AND tu.deleted_at IS NULL
  AND u.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR u.status = sqlc.narg('status'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR u.name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY
  CASE WHEN @sort_by::text = 'name' AND @sort_asc::bool THEN lower(u.name) END ASC,
  CASE WHEN @sort_by::text = 'name' AND NOT @sort_asc::bool THEN lower(u.name) END DESC,
  CASE WHEN @sort_by::text = 'email' AND @sort_asc::bool THEN lower(u.email) END ASC,
  CASE WHEN @sort_by::text = 'email' AND NOT @sort_asc::bool THEN lower(u.email) END DESC,
  CASE WHEN @sort_by::text = 'created_at' AND @sort_asc::bool THEN u.created_at END ASC,
  CASE WHEN @sort_by::text = 'created_at' AND NOT @sort_asc::bool THEN u.created_at END DESC,
  u.id ASC
LIMIT @row_limit OFFSET @row_offset;

-- name: CountMembers :one
SELECT count(*)
FROM users u
JOIN tenant_users tu ON tu.user_id = u.id
WHERE tu.tenant_id = @tenant_id
  AND tu.deleted_at IS NULL
  AND u.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR u.status = sqlc.narg('status'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR u.name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('search')::text || '%'
  );
