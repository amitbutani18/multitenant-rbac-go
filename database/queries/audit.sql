-- name: InsertAuditLog :exec
INSERT INTO audit_logs (
    tenant_id, actor_user_id, action, target_type, target_id, metadata, ip_address, user_agent
) VALUES (
    sqlc.narg('tenant_id'), sqlc.narg('actor_user_id'), @action, @target_type, sqlc.narg('target_id'),
    @metadata, @ip_address, @user_agent
);

-- name: ListAuditLogs :many
SELECT id, tenant_id, actor_user_id, action, target_type, target_id, metadata, ip_address, user_agent, created_at
FROM audit_logs
WHERE tenant_id = @tenant_id
  AND (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action'))
  AND (sqlc.narg('target_type')::text IS NULL OR target_type = sqlc.narg('target_type'))
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: CountAuditLogs :one
SELECT count(*)
FROM audit_logs
WHERE tenant_id = @tenant_id
  AND (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action'))
  AND (sqlc.narg('target_type')::text IS NULL OR target_type = sqlc.narg('target_type'));
