-- name: CreateTenant :one
INSERT INTO tenants (name, code, status)
VALUES (@name, @code, 'active')
RETURNING id, name, code, status, created_at, updated_at, deleted_at;

-- name: UpdateTenant :one
UPDATE tenants
SET name = @name,
    code = @code
WHERE id = @id
  AND deleted_at IS NULL
RETURNING id, name, code, status, created_at, updated_at, deleted_at;

-- name: GetTenant :one
SELECT id, name, code, status, created_at, updated_at, deleted_at
FROM tenants
WHERE id = @id
  AND deleted_at IS NULL;

-- name: SetTenantStatus :one
UPDATE tenants
SET status = @status
WHERE id = @id
  AND deleted_at IS NULL
RETURNING id, name, code, status, created_at, updated_at, deleted_at;

-- name: ListTenants :many
SELECT id, name, code, status, created_at, updated_at, deleted_at
FROM tenants
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR code ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY
  CASE WHEN @sort_by::text = 'name' AND @sort_asc::bool THEN lower(name) END ASC,
  CASE WHEN @sort_by::text = 'name' AND NOT @sort_asc::bool THEN lower(name) END DESC,
  CASE WHEN @sort_by::text = 'code' AND @sort_asc::bool THEN lower(code) END ASC,
  CASE WHEN @sort_by::text = 'code' AND NOT @sort_asc::bool THEN lower(code) END DESC,
  CASE WHEN @sort_by::text = 'created_at' AND @sort_asc::bool THEN created_at END ASC,
  CASE WHEN @sort_by::text = 'created_at' AND NOT @sort_asc::bool THEN created_at END DESC,
  id ASC
LIMIT @row_limit OFFSET @row_offset;

-- name: CountTenants :one
SELECT count(*)
FROM tenants
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR code ILIKE '%' || sqlc.narg('search')::text || '%'
  );
