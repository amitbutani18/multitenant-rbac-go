-- Row Level Security is defense in depth. Repositories still pass tenant_id explicitly.
-- access_mode=tenant sees the tenant in app.tenant_id.
-- access_mode=platform is platform administration.
-- access_mode=identity is login, refresh, and email lookup before a tenant is selected.
-- Superusers bypass these policies. The application connects as rbac_app.

ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenants FORCE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_users ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_users FORCE ROW LEVEL SECURITY;
ALTER TABLE roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE roles FORCE ROW LEVEL SECURITY;
ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_roles FORCE ROW LEVEL SECURITY;
ALTER TABLE role_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE role_permissions FORCE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs FORCE ROW LEVEL SECURITY;

CREATE POLICY tenants_select ON tenants
FOR SELECT USING (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY tenants_modify ON tenants
FOR ALL USING (
    current_setting('app.access_mode', true) = 'platform'
    OR id::text = current_setting('app.tenant_id', true)
) WITH CHECK (
    current_setting('app.access_mode', true) = 'platform'
    OR id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY users_select ON users
FOR SELECT USING (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR EXISTS (
        SELECT 1 FROM tenant_users tu
        WHERE tu.user_id = users.id
          AND tu.tenant_id::text = current_setting('app.tenant_id', true)
    )
);

CREATE POLICY users_insert ON users
FOR INSERT WITH CHECK (
    current_setting('app.access_mode', true) IN ('platform', 'identity', 'tenant')
);

CREATE POLICY users_update ON users
FOR UPDATE USING (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR EXISTS (
        SELECT 1 FROM tenant_users tu
        WHERE tu.user_id = users.id
          AND tu.tenant_id::text = current_setting('app.tenant_id', true)
    )
) WITH CHECK (
    current_setting('app.access_mode', true) IN ('platform', 'identity', 'tenant')
);

CREATE POLICY tenant_users_all ON tenant_users
FOR ALL USING (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR tenant_id::text = current_setting('app.tenant_id', true)
) WITH CHECK (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR tenant_id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY roles_all ON roles
FOR ALL USING (
    current_setting('app.access_mode', true) = 'platform'
    OR tenant_id::text = current_setting('app.tenant_id', true)
) WITH CHECK (
    current_setting('app.access_mode', true) = 'platform'
    OR tenant_id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY user_roles_all ON user_roles
FOR ALL USING (
    tenant_id::text = current_setting('app.tenant_id', true)
    OR current_setting('app.access_mode', true) IN ('platform', 'identity')
) WITH CHECK (
    tenant_id::text = current_setting('app.tenant_id', true)
    OR current_setting('app.access_mode', true) = 'platform'
);

CREATE POLICY role_permissions_all ON role_permissions
FOR ALL USING (
    tenant_id::text = current_setting('app.tenant_id', true)
    OR current_setting('app.access_mode', true) = 'platform'
) WITH CHECK (
    tenant_id::text = current_setting('app.tenant_id', true)
    OR current_setting('app.access_mode', true) = 'platform'
);

CREATE POLICY refresh_tokens_all ON refresh_tokens
FOR ALL USING (
    current_setting('app.access_mode', true) = 'identity'
    OR tenant_id::text = current_setting('app.tenant_id', true)
) WITH CHECK (
    current_setting('app.access_mode', true) = 'identity'
    OR tenant_id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY audit_logs_select ON audit_logs
FOR SELECT USING (
    tenant_id::text = current_setting('app.tenant_id', true)
);

CREATE POLICY audit_logs_insert ON audit_logs
FOR INSERT WITH CHECK (
    current_setting('app.access_mode', true) IN ('platform', 'identity')
    OR tenant_id::text = current_setting('app.tenant_id', true)
);
