# Schema

Shared PostgreSQL schema. Tenant-owned rows carry `tenant_id`. `rbac_app` is subject to row-level security. The schema owner `rbac` applies migrations and seed.

```mermaid
erDiagram
  tenants ||--o{ tenant_users : has
  users ||--o{ tenant_users : joins
  tenants ||--o{ roles : owns
  tenant_users ||--o{ user_roles : assigned
  roles ||--o{ user_roles : granted
  roles ||--o{ role_permissions : includes
  permissions ||--o{ role_permissions : catalog
  users ||--o{ refresh_tokens : rotates
  tenant_users ||--o{ refresh_tokens : scopes
  tenants ||--o{ refresh_tokens : scopes
  tenants ||--o{ audit_logs : records
  users ||--o{ audit_logs : acts

  tenants {
    uuid id PK
    text name
    text code
    text status
    timestamptz created_at
    timestamptz updated_at
    timestamptz deleted_at
  }

  users {
    uuid id PK
    text name
    text email
    text password_hash
    text status
    boolean is_platform_admin
    timestamptz created_at
    timestamptz updated_at
    timestamptz deleted_at
  }

  tenant_users {
    uuid id PK
    uuid tenant_id FK
    uuid user_id FK
    text status
    timestamptz created_at
    timestamptz updated_at
    timestamptz deleted_at
  }

  roles {
    uuid id PK
    uuid tenant_id FK
    text name
    text description
    timestamptz created_at
    timestamptz updated_at
    timestamptz deleted_at
  }

  permissions {
    uuid id PK
    text resource
    text action
    text description
    timestamptz created_at
  }

  user_roles {
    uuid id PK
    uuid tenant_id
    uuid membership_id FK
    uuid role_id FK
    timestamptz created_at
  }

  role_permissions {
    uuid tenant_id
    uuid role_id PK
    uuid permission_id PK
    timestamptz created_at
  }

  refresh_tokens {
    uuid id PK
    uuid user_id FK
    uuid tenant_id FK
    uuid membership_id FK
    uuid family_id
    text token_hash
    timestamptz expires_at
    timestamptz revoked_at
    uuid replaced_by
    text user_agent
    text ip_address
    timestamptz created_at
  }

  audit_logs {
    uuid id PK
    uuid tenant_id
    uuid actor_user_id
    text action
    text target_type
    uuid target_id
    jsonb metadata
    text ip_address
    text user_agent
    timestamptz created_at
  }
```

Constraints that enforce isolation:

- `users.lower(email)` is unique, including soft-deleted identities.
- `tenants.lower(code)` is unique among rows where `deleted_at` is null.
- `tenant_users` is unique on `(tenant_id, user_id)` and on `(id, tenant_id)`.
- `roles` is unique on `(id, tenant_id)` and on `(tenant_id, lower(name))` among live rows.
- `user_roles` foreign keys `(membership_id, tenant_id)` and `(role_id, tenant_id)`.
- `role_permissions` foreign key `(role_id, tenant_id)`.
- `audit_logs` rejects update and delete through a trigger. `rbac_app` has select and insert only.
