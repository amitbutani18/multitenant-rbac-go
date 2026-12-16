-- name: CreateRole :one
INSERT INTO roles (tenant_id, name, description)
VALUES (@tenant_id, @name, @description)
RETURNING id, tenant_id, name, description, created_at, updated_at, deleted_at;

-- name: UpdateRole :one
UPDATE roles
SET name = @name,
    description = @description
WHERE id = @id
  AND tenant_id = @tenant_id
  AND deleted_at IS NULL
RETURNING id, tenant_id, name, description, created_at, updated_at, deleted_at;

-- name: SoftDeleteRole :execrows
UPDATE roles
SET deleted_at = now()
WHERE id = @id
  AND tenant_id = @tenant_id
  AND deleted_at IS NULL;

-- name: GetRole :one
SELECT id, tenant_id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE id = @id
  AND tenant_id = @tenant_id
  AND deleted_at IS NULL;

-- name: ListRoles :many
SELECT id, tenant_id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE tenant_id = @tenant_id
  AND deleted_at IS NULL
  AND (
    sqlc.narg('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY
  CASE WHEN @sort_by::text = 'name' AND @sort_asc::bool THEN lower(name) END ASC,
  CASE WHEN @sort_by::text = 'name' AND NOT @sort_asc::bool THEN lower(name) END DESC,
  CASE WHEN @sort_by::text = 'created_at' AND @sort_asc::bool THEN created_at END ASC,
  CASE WHEN @sort_by::text = 'created_at' AND NOT @sort_asc::bool THEN created_at END DESC,
  id ASC
LIMIT @row_limit OFFSET @row_offset;

-- name: CountRoles :one
SELECT count(*)
FROM roles
WHERE tenant_id = @tenant_id
  AND deleted_at IS NULL
  AND (
    sqlc.narg('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('search')::text || '%'
  );

-- name: AssignUserRole :exec
INSERT INTO user_roles (tenant_id, membership_id, role_id)
VALUES (@tenant_id, @membership_id, @role_id)
ON CONFLICT (membership_id, role_id) DO NOTHING;

-- name: RemoveUserRole :execrows
DELETE FROM user_roles
WHERE tenant_id = @tenant_id
  AND membership_id = @membership_id
  AND role_id = @role_id;

-- name: ListRolesForMembership :many
SELECT r.id, r.tenant_id, r.name, r.description, r.created_at, r.updated_at, r.deleted_at
FROM roles r
JOIN user_roles ur ON ur.role_id = r.id AND ur.tenant_id = r.tenant_id
WHERE ur.membership_id = @membership_id
  AND ur.tenant_id = @tenant_id
  AND r.deleted_at IS NULL
ORDER BY lower(r.name) ASC;

-- name: ListUserIDsByRole :many
SELECT tu.user_id
FROM user_roles ur
JOIN tenant_users tu ON tu.id = ur.membership_id AND tu.tenant_id = ur.tenant_id
WHERE ur.role_id = @role_id
  AND ur.tenant_id = @tenant_id;
