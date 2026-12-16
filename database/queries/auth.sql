-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (
    user_id, tenant_id, membership_id, family_id, token_hash, expires_at, user_agent, ip_address
) VALUES (
    @user_id, @tenant_id, @membership_id, @family_id, @token_hash, @expires_at, @user_agent, @ip_address
)
RETURNING id, user_id, tenant_id, membership_id, family_id, token_hash, expires_at, revoked_at, replaced_by, user_agent, ip_address, created_at;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, tenant_id, membership_id, family_id, token_hash, expires_at, revoked_at, replaced_by, user_agent, ip_address, created_at
FROM refresh_tokens
WHERE token_hash = @token_hash;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now(),
    replaced_by = sqlc.narg('replaced_by')
WHERE id = @id
  AND revoked_at IS NULL;

-- name: RevokeRefreshFamily :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE family_id = @family_id
  AND revoked_at IS NULL;

-- name: ListActiveMemberships :many
SELECT tu.id AS membership_id, tu.tenant_id, tu.user_id, tu.status AS membership_status,
       t.name AS tenant_name, t.code AS tenant_code, t.status AS tenant_status
FROM tenant_users tu
JOIN tenants t ON t.id = tu.tenant_id
WHERE tu.user_id = @user_id
  AND tu.deleted_at IS NULL
  AND tu.status = 'active'
  AND t.deleted_at IS NULL
  AND t.status = 'active'
ORDER BY t.name ASC;

-- name: GetAccessContext :one
SELECT tu.id AS membership_id,
       tu.status AS membership_status,
       tu.deleted_at AS membership_deleted_at,
       t.id AS tenant_id,
       t.status AS tenant_status,
       t.deleted_at AS tenant_deleted_at,
       u.id AS user_id,
       u.status AS user_status,
       u.deleted_at AS user_deleted_at,
       u.is_platform_admin
FROM tenant_users tu
JOIN tenants t ON t.id = tu.tenant_id
JOIN users u ON u.id = tu.user_id
WHERE tu.id = @membership_id
  AND tu.tenant_id = @tenant_id
  AND tu.user_id = @user_id;
