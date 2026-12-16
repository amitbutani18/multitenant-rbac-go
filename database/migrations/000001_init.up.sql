CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION reject_audit_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs are immutable';
END;
$$;

CREATE TABLE tenants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    code text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT tenants_name_not_blank CHECK (length(btrim(name)) > 0),
    CONSTRAINT tenants_code_not_blank CHECK (length(btrim(code)) > 0)
);

CREATE UNIQUE INDEX tenants_code_active_uidx ON tenants (lower(code)) WHERE deleted_at IS NULL;
CREATE INDEX tenants_status_idx ON tenants (status) WHERE deleted_at IS NULL;

CREATE TRIGGER tenants_set_updated_at
BEFORE UPDATE ON tenants
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    is_platform_admin boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT users_name_not_blank CHECK (length(btrim(name)) > 0),
    CONSTRAINT users_email_not_blank CHECK (length(btrim(email)) > 0)
);

-- Email is globally unique, including soft-deleted identities, so restore cannot collide.
CREATE UNIQUE INDEX users_email_uidx ON users (lower(email));
CREATE INDEX users_status_idx ON users (status) WHERE deleted_at IS NULL;

CREATE TRIGGER users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE tenant_users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    user_id uuid NOT NULL REFERENCES users (id),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT tenant_users_tenant_user_uidx UNIQUE (tenant_id, user_id),
    CONSTRAINT tenant_users_id_tenant_uidx UNIQUE (id, tenant_id)
);

CREATE INDEX tenant_users_user_idx ON tenant_users (user_id);
CREATE INDEX tenant_users_tenant_status_idx ON tenant_users (tenant_id, status) WHERE deleted_at IS NULL;

CREATE TRIGGER tenant_users_set_updated_at
BEFORE UPDATE ON tenant_users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT roles_name_not_blank CHECK (length(btrim(name)) > 0),
    CONSTRAINT roles_id_tenant_uidx UNIQUE (id, tenant_id)
);

CREATE UNIQUE INDEX roles_tenant_name_active_uidx ON roles (tenant_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX roles_tenant_idx ON roles (tenant_id) WHERE deleted_at IS NULL;

CREATE TRIGGER roles_set_updated_at
BEFORE UPDATE ON roles
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE permissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    resource text NOT NULL,
    action text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT permissions_resource_action_uidx UNIQUE (resource, action),
    CONSTRAINT permissions_resource_not_blank CHECK (length(btrim(resource)) > 0),
    CONSTRAINT permissions_action_not_blank CHECK (length(btrim(action)) > 0)
);

CREATE TABLE user_roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    membership_id uuid NOT NULL,
    role_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT user_roles_membership_role_uidx UNIQUE (membership_id, role_id),
    CONSTRAINT user_roles_membership_tenant_fk FOREIGN KEY (membership_id, tenant_id) REFERENCES tenant_users (id, tenant_id),
    CONSTRAINT user_roles_role_tenant_fk FOREIGN KEY (role_id, tenant_id) REFERENCES roles (id, tenant_id)
);

CREATE INDEX user_roles_tenant_membership_idx ON user_roles (tenant_id, membership_id);
CREATE INDEX user_roles_role_idx ON user_roles (tenant_id, role_id);

CREATE TABLE role_permissions (
    tenant_id uuid NOT NULL,
    role_id uuid NOT NULL,
    permission_id uuid NOT NULL REFERENCES permissions (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (role_id, permission_id),
    CONSTRAINT role_permissions_role_tenant_fk FOREIGN KEY (role_id, tenant_id) REFERENCES roles (id, tenant_id)
);

CREATE INDEX role_permissions_tenant_role_idx ON role_permissions (tenant_id, role_id);

CREATE TABLE refresh_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    membership_id uuid NOT NULL,
    family_id uuid NOT NULL,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    replaced_by uuid,
    user_agent text NOT NULL DEFAULT '',
    ip_address text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT refresh_tokens_membership_tenant_fk FOREIGN KEY (membership_id, tenant_id) REFERENCES tenant_users (id, tenant_id)
);

CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_tenant_idx ON refresh_tokens (user_id, tenant_id);

CREATE TABLE audit_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid,
    actor_user_id uuid,
    action text NOT NULL,
    target_type text NOT NULL,
    target_id uuid,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    ip_address text NOT NULL DEFAULT '',
    user_agent text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT audit_logs_action_not_blank CHECK (length(btrim(action)) > 0),
    CONSTRAINT audit_logs_target_type_not_blank CHECK (length(btrim(target_type)) > 0)
);

CREATE INDEX audit_logs_tenant_created_idx ON audit_logs (tenant_id, created_at DESC);
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_user_id, created_at DESC);

CREATE TRIGGER audit_logs_immutable
BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();

GRANT USAGE ON SCHEMA public TO rbac_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON
    tenants, users, tenant_users, roles, permissions, user_roles, role_permissions, refresh_tokens
    TO rbac_app;
GRANT SELECT, INSERT ON audit_logs TO rbac_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO rbac_app;
