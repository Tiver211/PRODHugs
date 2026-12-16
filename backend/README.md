# Backend

Go API server for PRODHugs.

## Tech Stack

- **Go 1.27** with [Echo v4](https://echo.labstack.com)
- **PostgreSQL** via [pgx/v5](https://github.com/jackc/pgx), [sqlc](https://sqlc.dev), [goose](https://github.com/pressly/goose) migrations
- **OpenAPI-first** code generation with [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
- **WebSocket** for real-time events (hug completions, inbox notifications, online presence)

## Architecture

```
transport/http  ->  service  ->  repository  ->  db/sqlc/storage
```

- **Domain models** in `internal/models/`
- **Sentinel errors** in `internal/errorz/` — mapped to HTTP status codes via `errors.Is()`
- **Transactions** via `repository.NewTransactor(db).RunInTx(ctx, fn)`
- **Auth context** set by middleware: `UserIDContextKey` (uuid.UUID), `UserRoleContextKey`

## Project Structure

```
api/openapi.yaml                # OpenAPI spec (source of truth for HTTP API)
cmd/main.go                     # Entry point
internal/
  app/app.go                    # Component initialization and wiring
  config/                       # Config structs, loaded from .env + OS env
  db/
    migrations/                 # Goose SQL migrations (embedded)
    sqlc/                       # sqlc config, queries, and generated storage code
  errorz/                       # Domain-level sentinel errors
  models/                       # Domain models
  repository/                   # Data access layer
  service/                      # Business logic
  transport/http/               # HTTP handlers, middleware, generated OpenAPI code
  ws/                           # WebSocket hub
```

## Commands

| Task | Command |
|------|---------|
| Build | `go build -o ./tmp/main ./cmd` |
| Run | `go run ./cmd` |
| Dev (hot-reload) | `air` |
| Dev (Docker) | `docker compose -f compose-dev.yml up` (from repo root or `backend/`) |
| Lint | `golangci-lint run` |

## Code Generation

**Generated files (do not hand-edit):**
- `internal/transport/http/{v1,v2}/api.gen.go`
- `internal/db/sqlc/storage/`

**Regenerate after changes:**

```sh
# Run the matching command from backend/. The wrapper pins the generator used in CI.
./oapi-codegen -config oapi-codegen.yml api/openapi.yaml
./oapi-codegen -config oapi-codegen-v2.yml api/openapi-v2.yaml

# After editing SQL queries or migrations
sqlc generate -f internal/db/sqlc/sqlc.yaml
```

## Database

### New Migration

```sh
goose -dir internal/db/migrations create -s {name} sql
```

Goose serializes migrations with a PostgreSQL session lock. Run migrations
before starting split roles. Keep schema changes compatible with the previous
release during rolling updates.

### New Query

1. Write SQL with sqlc annotations in `internal/db/sqlc/queries/`
2. Regenerate: `sqlc generate -f internal/db/sqlc/sqlc.yaml`
3. Use generated methods in the repository layer

## Environment

Required env vars (loaded from `.env`, then OS env):

| Variable | Description |
|----------|-------------|
| `POSTGRES_URL` | Full PostgreSQL connection string |
| `JWT_SECRET` | HS256 signing key for JWT tokens |

```sh
cp .env.example .env
```

## Process roles

| APP_MODE | Responsibilities |
| --- | --- |
| `all` (default) | Migrations, API, Telegram polling and periodic jobs in one process. Compose supplies Valkey. Without it, use a single instance. |
| `migrate` | Apply embedded migrations and exit. Only PostgreSQL configuration is required. |
| `api` | HTTP, WebSocket and outgoing notifications. Scale independently. |
| `worker` | Telegram long polling and periodic jobs. One dedicated PostgreSQL session holds the leadership lock. |

Set the same PostgreSQL, JWT, Telegram and Valkey configuration on every API
and worker. Set `VALKEY_ADDR=host:6379` and supply `VALKEY_PASSWORD` when
authentication is enabled. Use a dedicated standalone Valkey per environment.
Set `TRUSTED_PROXY_CIDR` only for a reverse proxy network that overwrites
`X-Real-IP`. By default Echo uses the direct peer address.

HTTP readiness at `/readyz` checks PostgreSQL and configured Valkey. Use
`/api/v1/ping` for liveness. All long-running modes expose `/metrics` on
the metrics port. Sum process metrics across replicas and use max for
`ws_unique_user_count`, which reports the cluster-wide count.

Valkey holds five-minute Telegram flows, rate limits, caches and expiring
presence. WebSocket connections remain local. Pub/Sub events are best effort.
A Valkey restart clears temporary state. Accounts and refresh tokens stay
in PostgreSQL. Reconnect WebSockets and refresh application state after a
disconnect. No sticky sessions are required.

To run the replica integration test, point `TEST_POSTGRES_URL` and
`TEST_VALKEY_ADDR` at disposable, isolated services (unauthenticated Valkey).
Run `go test -race -count=1 ./...` from this directory. The test applies
migrations and simulates Telegram confirmation without contacting Telegram.

## API

- **Swagger UI**: `/api/v1/swagger/`
- **OpenAPI spec**: `/api/v1/openapi.json`
- **WebSocket**: `/api/v1/ws` (authenticated, defined outside OpenAPI spec)

## Dev Tools

A Nix flake (`.envrc` / `flake.nix`) provides all dev tools: `sqlc`, `goose`, `air`, `golangci-lint`. Without Nix, install them manually.
