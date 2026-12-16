# Multi-tenant user management

This app lets organizations (tenants) manage their own users, roles, and permissions. Everyone shares one database. A login token decides which organization a request belongs to.

## What you need

Install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and leave it running.

The commands below also use `make`. It is already installed on macOS.

## Start the app

From this folder, run:

```bash
make start-dev
```

That starts the database, Redis, loads the tables and demo accounts, and starts the API. Leave that terminal open.

When it is ready, these addresses should answer:

- http://localhost:8080/health
- http://localhost:8080/ready
- http://localhost:8080/swagger

`/ready` should say the database and Redis are up.

## Stop the app

Press `Ctrl+C` in the terminal where it is running, then:

```bash
make stop-dev
```

## Log in

These accounts exist after `make start-dev`. They are for local use only.

| Email | Password | What they can do |
| --- | --- | --- |
| `admin@platform.local` | `PlatformAdmin#123` | Create and manage organizations |
| `ada@acme.test` | `Password123!` | Full admin inside Acme |
| `ivy@acme.test` | `Password123!` | Can only view Acme users |
| `grace@globex.test` | `Password123!` | Full admin inside Globex |

A ready-made Postman collection is in `postman/go-multitenant-rbac.postman_collection.json`. Import it, set the address to `http://localhost:8080`, and run **Login Acme admin**, then **List users**.

Or from a terminal:

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ada@acme.test","password":"Password123!"}'
```

The reply includes `access_token`. Send it on later calls:

```bash
curl -s http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer PASTE_THE_ACCESS_TOKEN_HERE"
```

## Try it in Swagger

Open http://localhost:8080/swagger. Every useful value is inside `data`. Click **Authorize** and paste the token only. Swagger adds `Bearer`.

| Authorize box | Copy this from the login reply |
| --- | --- |
| accessBearer | `data.access_token` |
| platformBearer | `data.platform_token` |
| selectionBearer | `data.selection_token` |

`refresh_token` goes in the JSON body of refresh and logout, not in Authorize.

Ada's login fills **accessBearer**. The platform admin's login fills **platformBearer**. The ordered walkthrough (create a tenant, roles, a 403, a 404, refresh, and two organizations) is in [docs/testing.md](docs/testing.md).

## Other commands

These need [Go 1.26](https://go.dev/dl/) as well as Docker. Run them from this folder.

```bash
./do.sh clean-migration
```

Creates or updates the database tables. It does not add the demo accounts.

```bash
./do.sh seed-migration
```

Creates or updates the tables, then loads the demo accounts from the table above. Safe to run again.

```bash
./do.sh run-test
```

Runs the tests. Docker must be running.

`./do.sh` with no command prints this list.

## If a port is already in use

Copy `.env.example` to `.env` and change the host port that is busy:

```bash
POSTGRES_HOST_PORT=5432
REDIS_HOST_PORT=6380
HTTP_HOST_PORT=8080
```

Then run `make start-dev` again. The API address changes if you change `HTTP_HOST_PORT`.

## How a request works

```
HTTP handler → service → repository → PostgreSQL
                      ↘ Redis (permission cache)
```

The organization on a request comes from the login token. Sending `tenant_id` in the body is rejected. Details, the database diagram, and the full API list:

- [docs/testing.md](docs/testing.md)
- [docs/design/architecture.md](docs/design/architecture.md)
- [docs/erd/schema.md](docs/erd/schema.md)
- [docs/swagger/openapi.yaml](docs/swagger/openapi.yaml)

A person has one email for the whole system. Each organization has its own membership. Removing someone from Acme does not remove them from Globex. `POST /api/v1/users/{id}/restore` puts that membership back.

One organization on the account returns an access token. Several organizations return a short-lived selection token; call `POST /api/v1/auth/select-tenant` with it and the organization id. The platform admin token is separate and is the only one that can create organizations.

Missing or invalid tokens return 401. A suspended organization, or a missing permission, returns 403. A user or role from another organization returns 404.
