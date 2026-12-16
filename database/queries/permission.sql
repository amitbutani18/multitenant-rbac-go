-- name: ListPermissions :many
SELECT id, resource, action, description, created_at
FROM permissions
WHERE (
    sqlc.narg('search')::text IS NULL
    OR resource ILIKE '%' || sqlc.narg('search')::text || '%'
    OR action ILIKE '%' || sqlc.narg('search')::text || '%'
)
ORDER BY resource ASC, action ASC
LIMIT @row_limit OFFSET @row_offset;

-- name: CountPermissions :one
SELECT count(*)
FROM permissions
WHERE (
    sqlc.narg('search')::text IS NULL
    OR resource ILIKE '%' || sqlc.narg('search')::text || '%'
    OR action ILIKE '%' || sqlc.narg('search')::text || '%'
);

-- name: GetPermission :one
SELECT id, resource, action, description, created_at
FROM permissions
WHERE id = @id;

-- name: GrantRolePermission :exec
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
VALUES (@tenant_id, @role_id, @permission_id)
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- name: RevokeRolePermission :execrows
DELETE FROM role_permissions
WHERE tenant_id = @tenant_id
  AND role_id = @role_id
  AND permission_id = @permission_id;

-- name: ListRolePermissions :many
SELECT p.id, p.resource, p.action, p.description, p.created_at
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = @role_id
  AND rp.tenant_id = @tenant_id
ORDER BY p.resource ASC, p.action ASC;

-- name: ListEffectivePermissionCodes :many
SELECT DISTINCT p.resource, p.action
FROM tenant_users tu
JOIN user_roles ur ON ur.membership_id = tu.id AND ur.tenant_id = tu.tenant_id
JOIN roles r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id AND r.deleted_at IS NULL
JOIN role_permissions rp ON rp.role_id = r.id AND rp.tenant_id = r.tenant_id
JOIN permissions p ON p.id = rp.permission_id
JOIN users u ON u.id = tu.user_id AND u.deleted_at IS NULL AND u.status = 'active'
JOIN tenants t ON t.id = tu.tenant_id AND t.deleted_at IS NULL AND t.status = 'active'
WHERE tu.tenant_id = @tenant_id
  AND tu.user_id = @user_id
  AND tu.deleted_at IS NULL
  AND tu.status = 'active'
ORDER BY p.resource ASC, p.action ASC;
