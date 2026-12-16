# Trying the API

Start the app with `make start-dev`, then open http://localhost:8080/swagger.

Replies are wrapped. Copy values from `data`, for example `data.access_token` or `data.id`.

Click **Authorize** and paste the raw token. Swagger adds `Bearer`.

| Authorize box | Field to paste |
| --- | --- |
| accessBearer | `data.access_token` |
| platformBearer | `data.platform_token` |
| selectionBearer | `data.selection_token` |

`refresh_token` is not a header. Put it in the JSON body of refresh and logout.

Accounts after `make start-dev`:

| Email | Password | Use it for |
| --- | --- | --- |
| `admin@platform.local` | `PlatformAdmin#123` | Creating organizations |
| `ada@acme.test` | `Password123!` | Full access inside Acme |
| `ivy@acme.test` | `Password123!` | Read-only inside Acme |
| `grace@globex.test` | `Password123!` | Full access inside Globex |

## 1. Health

No token.

1. `GET /health`
2. `GET /ready` — `data.database` and `data.redis` are both `up`

## 2. Create an organization

`POST /api/v1/auth/login`

```json
{"email":"admin@platform.local","password":"PlatformAdmin#123"}
```

Copy `data.platform_token` into **platformBearer**. This account has no access token, so user and role calls return 401 until you log in as Ada.

1. `GET /api/v1/tenants` lists Acme and Globex. Keep each `id` if you want it later.
2. `POST /api/v1/tenants`

```json
{
  "name": "Northwind",
  "code": "northwind",
  "admin": {
    "name": "Nina North",
    "email": "nina@northwind.test",
    "password": "Password123!"
  }
}
```

Copy `data.id`. Nina can log in to that organization the same way Ada logs in to Acme.

## 3. Users, roles, and permissions

`POST /api/v1/auth/login`

```json
{"email":"ada@acme.test","password":"Password123!"}
```

Ada is in one organization, so the reply has `data.access_token` and `data.refresh_token`. Put the access token in **accessBearer**. Save the refresh token for later.

1. `GET /api/v1/users` returns Ada and Ivy. Copy a user `id`.
2. `GET /api/v1/permissions?limit=100`. Copy the `id` of the row whose `code` is `user:read`.
3. `POST /api/v1/roles`

```json
{"name":"analyst","description":"Reads users"}
```

Copy `data.id`. That is the role id.

4. `POST /api/v1/roles/{id}/permissions` with the role id in the path:

```json
{"permission_ids":["PASTE_PERMISSION_ID"]}
```

5. `POST /api/v1/users`

```json
{"name":"Cara Cole","email":"cara@acme.test","password":"Password123!"}
```

Copy `data.id`. Leave `tenant_id` out of the body. The organization comes from Ada's token, and unknown fields are rejected.

6. `POST /api/v1/users/{id}/roles` with Cara's id in the path:

```json
{"role_ids":["PASTE_ROLE_ID"]}
```

7. `GET /api/v1/users/{id}/roles` shows the role.
8. `GET /api/v1/audit-logs` includes `user.create` and `role.assign`.

## 4. A read-only user

`POST /api/v1/auth/login` as `ivy@acme.test` / `Password123!`. Replace **accessBearer** with Ivy's `data.access_token`.

- `GET /api/v1/users` returns 200.
- `POST /api/v1/users` returns 403. Ivy only has `user:read`.

## 5. Delete and restore

Log in as Ada again and put her access token back in **accessBearer**.

1. `DELETE /api/v1/users/{id}` with Cara's id. This removes her from Acme only.
2. `GET /api/v1/users/{id}` returns 404.
3. `POST /api/v1/users/{id}/restore` puts the membership back.
4. `GET /api/v1/users/{id}` returns 200.

## 6. Another organization

`POST /api/v1/auth/login` as `grace@globex.test` / `Password123!`. Replace **accessBearer** with Grace's token.

`GET /api/v1/users/{id}` with Ada's or Cara's id returns 404. Grace's `GET /api/v1/users` lists Globex only.

## 7. Refresh and logout

Log in as Ada again. Save `data.access_token` and `data.refresh_token`.

1. `POST /api/v1/auth/refresh` with no Authorize header:

```json
{"refresh_token":"THE_REFRESH_TOKEN"}
```

Replace both saved tokens with the new `data.access_token` and `data.refresh_token`. The old refresh token is dead.

2. Call refresh again with the old refresh token. The response is 401, and the new refresh token is dead too, because reuse revokes the whole chain. Log in again for a fresh pair.
3. Put the new access token in **accessBearer**. `POST /api/v1/auth/logout` with the current refresh token in the body. Later calls with that access token return 401.

## 8. Two organizations

Ada starts in Acme only, so her login returns an access token. Add her to Globex before this step.

1. Log in as `admin@platform.local` and put `data.platform_token` in **platformBearer**.
2. `GET /api/v1/tenants` and copy Globex's `id`.
3. `POST /api/v1/tenants/{id}/members` with that id:

```json
{"name":"Ada Lovelace","email":"ada@acme.test","password":"Password123!"}
```

The password is ignored. The email already exists, so this only adds a Globex membership.

4. `POST /api/v1/auth/login` as Ada again. There is no `access_token`. Copy `data.selection_token` into **selectionBearer**. Copy a `tenant_id` from `data.memberships`.
5. `POST /api/v1/auth/select-tenant`

```json
{"tenant_id":"PASTE_TENANT_ID"}
```

6. Put `data.access_token` into **accessBearer**. `GET /api/v1/users` lists the organization you picked.

`POST /api/v1/auth/register` creates a person with no organization. Login then returns 403 until a platform admin adds them with `POST /api/v1/tenants/{id}/members`.
