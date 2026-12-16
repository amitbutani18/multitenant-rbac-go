-- Idempotent demo data. Passwords are local-development credentials.
-- Platform admin: admin@platform.local / PlatformAdmin#123
-- Acme admin:     ada@acme.test        / Password123!
-- Acme viewer:    ivy@acme.test        / Password123!
-- Globex admin:   grace@globex.test    / Password123!

INSERT INTO permissions (id, resource, action, description)
VALUES
    ('10000000-0000-4000-8000-000000000001', 'user', 'create', 'Create users in the active tenant'),
    ('10000000-0000-4000-8000-000000000002', 'user', 'read', 'Read users in the active tenant'),
    ('10000000-0000-4000-8000-000000000003', 'user', 'update', 'Update users in the active tenant'),
    ('10000000-0000-4000-8000-000000000004', 'user', 'delete', 'Soft-delete users in the active tenant'),
    ('10000000-0000-4000-8000-000000000005', 'role', 'create', 'Create tenant roles'),
    ('10000000-0000-4000-8000-000000000006', 'role', 'read', 'Read tenant roles and the permission catalog'),
    ('10000000-0000-4000-8000-000000000007', 'role', 'update', 'Update roles, assignments, and role permissions'),
    ('10000000-0000-4000-8000-000000000008', 'role', 'delete', 'Delete tenant roles'),
    ('10000000-0000-4000-8000-000000000009', 'audit', 'read', 'Read tenant audit logs')
ON CONFLICT (resource, action) DO NOTHING;

INSERT INTO users (id, name, email, password_hash, status, is_platform_admin)
SELECT
    '11111111-1111-4111-8111-111111111111',
    'Platform Admin',
    'admin@platform.local',
    crypt('PlatformAdmin#123', gen_salt('bf', 12)),
    'active',
    true
WHERE NOT EXISTS (SELECT 1 FROM users WHERE lower(email) = 'admin@platform.local');

INSERT INTO tenants (id, name, code, status)
SELECT '22222222-2222-4222-8222-222222222222', 'Acme', 'acme', 'active'
WHERE NOT EXISTS (SELECT 1 FROM tenants WHERE lower(code) = 'acme' AND deleted_at IS NULL);

INSERT INTO tenants (id, name, code, status)
SELECT '33333333-3333-4333-8333-333333333333', 'Globex', 'globex', 'active'
WHERE NOT EXISTS (SELECT 1 FROM tenants WHERE lower(code) = 'globex' AND deleted_at IS NULL);

INSERT INTO users (id, name, email, password_hash, status, is_platform_admin)
SELECT '44444444-4444-4444-8444-444444444444', 'Ada Lovelace', 'ada@acme.test', crypt('Password123!', gen_salt('bf', 12)), 'active', false
WHERE NOT EXISTS (SELECT 1 FROM users WHERE lower(email) = 'ada@acme.test');

INSERT INTO users (id, name, email, password_hash, status, is_platform_admin)
SELECT '55555555-5555-4555-8555-555555555555', 'Grace Hopper', 'grace@globex.test', crypt('Password123!', gen_salt('bf', 12)), 'active', false
WHERE NOT EXISTS (SELECT 1 FROM users WHERE lower(email) = 'grace@globex.test');

INSERT INTO users (id, name, email, password_hash, status, is_platform_admin)
SELECT '66666666-6666-4666-8666-666666666666', 'Ivy Reader', 'ivy@acme.test', crypt('Password123!', gen_salt('bf', 12)), 'active', false
WHERE NOT EXISTS (SELECT 1 FROM users WHERE lower(email) = 'ivy@acme.test');

INSERT INTO tenant_users (id, tenant_id, user_id, status)
SELECT '77777777-7777-4777-8777-777777777777', t.id, u.id, 'active'
FROM tenants t
JOIN users u ON lower(u.email) = 'ada@acme.test'
WHERE lower(t.code) = 'acme' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM tenant_users tu WHERE tu.tenant_id = t.id AND tu.user_id = u.id
  );

INSERT INTO tenant_users (id, tenant_id, user_id, status)
SELECT '88888888-8888-4888-8888-888888888888', t.id, u.id, 'active'
FROM tenants t
JOIN users u ON lower(u.email) = 'grace@globex.test'
WHERE lower(t.code) = 'globex' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM tenant_users tu WHERE tu.tenant_id = t.id AND tu.user_id = u.id
  );

INSERT INTO tenant_users (id, tenant_id, user_id, status)
SELECT '99999999-9999-4999-8999-999999999999', t.id, u.id, 'active'
FROM tenants t
JOIN users u ON lower(u.email) = 'ivy@acme.test'
WHERE lower(t.code) = 'acme' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM tenant_users tu WHERE tu.tenant_id = t.id AND tu.user_id = u.id
  );

INSERT INTO roles (id, tenant_id, name, description)
SELECT 'aaaaaaa1-aaaa-4aaa-8aaa-aaaaaaaaaaa1', t.id, 'admin', 'Full tenant administration'
FROM tenants t
WHERE lower(t.code) = 'acme' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM roles r WHERE r.tenant_id = t.id AND lower(r.name) = 'admin' AND r.deleted_at IS NULL
  );

INSERT INTO roles (id, tenant_id, name, description)
SELECT 'aaaaaaa2-aaaa-4aaa-8aaa-aaaaaaaaaaa2', t.id, 'admin', 'Full tenant administration'
FROM tenants t
WHERE lower(t.code) = 'globex' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM roles r WHERE r.tenant_id = t.id AND lower(r.name) = 'admin' AND r.deleted_at IS NULL
  );

INSERT INTO roles (id, tenant_id, name, description)
SELECT 'aaaaaaa3-aaaa-4aaa-8aaa-aaaaaaaaaaa3', t.id, 'viewer', 'Read users'
FROM tenants t
WHERE lower(t.code) = 'acme' AND t.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM roles r WHERE r.tenant_id = t.id AND lower(r.name) = 'viewer' AND r.deleted_at IS NULL
  );

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON true
WHERE lower(r.name) = 'admin' AND r.deleted_at IS NULL
ON CONFLICT (role_id, permission_id) DO NOTHING;

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.resource = 'user' AND p.action = 'read'
WHERE lower(r.name) = 'viewer' AND r.deleted_at IS NULL
ON CONFLICT (role_id, permission_id) DO NOTHING;

INSERT INTO user_roles (tenant_id, membership_id, role_id)
SELECT tu.tenant_id, tu.id, r.id
FROM tenant_users tu
JOIN users u ON u.id = tu.user_id
JOIN roles r ON r.tenant_id = tu.tenant_id AND lower(r.name) = 'admin' AND r.deleted_at IS NULL
WHERE lower(u.email) IN ('ada@acme.test', 'grace@globex.test')
ON CONFLICT (membership_id, role_id) DO NOTHING;

INSERT INTO user_roles (tenant_id, membership_id, role_id)
SELECT tu.tenant_id, tu.id, r.id
FROM tenant_users tu
JOIN users u ON u.id = tu.user_id AND lower(u.email) = 'ivy@acme.test'
JOIN roles r ON r.tenant_id = tu.tenant_id AND lower(r.name) = 'viewer' AND r.deleted_at IS NULL
ON CONFLICT (membership_id, role_id) DO NOTHING;
