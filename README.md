# Bebahapahapa Reviews API
This repository is a project for AI agent exploration only; it is not intended as a maintained or production product.

Production-style Go REST API for a private review platform: username/password auth (JWT), half-star ratings, free-form categories, optional geo-tagging, CRUD reviews, and paginated list endpoints.

## Requirements

- Go 1.23+
- PostgreSQL 16+ (local or Docker)
- Optional: Docker Compose for Postgres + Prometheus (API runs on the host via `make run`)

## Configuration

Copy `.env.example` to `.env` and adjust values. Important variables:

- `DATABASE_URL` — PostgreSQL DSN (required)
- `JWT_SECRET` — at least 32 characters (required)
- `MIGRATIONS_PATH` — default `file://migrations` (relative to process working directory)
- `INTEGRATION_DATABASE_URL` — set when running integration tests locally (same shape as `DATABASE_URL`)

**Migration `000005` (Phase 1 cleanup)** drops legacy review columns (`subject_name`, `category`, lat/lng, `place_name`) and requires **`reviews.subject_id`**. The API accepts **subject-only** create/update bodies (see [`docs/user_flows.md`](./docs/user_flows.md)). Rolling back that merge needs a **PostgreSQL snapshot** taken before the upgrade; the migration `down` file is best-effort only.

Reviews can target **place** subjects (Google Maps place id + coordinates) or **media** subjects (`type: media`, optional `external_ref` with provider **`uri`** and a pasted URL — canonicalized server-side). The SPA **SubjectPicker** exposes Place and Media tabs on create/edit.

## Development mode (run locally)

Full stack on your machine: Compose provides PostgreSQL (and Prometheus); the Go API and Vite dev server run on the host.

1. **`make docker-up`** — start Postgres + Prometheus (`docker compose up -d --build`). Wait until Postgres is healthy (first pull/build may take a minute).
2. **`make run`** — start the Go API (listens on `:8080` by default). The process applies DB migrations on startup.
3. **`make web-dev`** — start the React SPA dev server. On first-time setup run **`make web-install`** once beforehand.
4. Open **http://localhost:5173/** — the SPA proxies `/auth` and `/api` to the API (see `web/README.md`).

Use **`make docker-down`** when you are done to stop Compose services. For Compose logs in the foreground instead of detached mode, use **`make docker-up-fg`** (runs in that terminal until you stop it).

PostgreSQL data is stored in the Compose named volume `postgres_data`, so it survives `docker compose down` / `make docker-down`. To wipe the database intentionally, run **`docker compose down -v`** (removes volumes).

Copy `.env.example` to `.env` if you want to override defaults. The Makefile already exports a dev `DATABASE_URL` matching Compose (`localhost:5433`) and a placeholder `JWT_SECRET`; set a real secret in `.env` for anything beyond local experimentation.

## Prometheus (metrics UI)

Local Compose runs Prometheus with **no authentication**: open **http://localhost:9090** after `make docker-up`. Use **Graph** or **Explore** for PromQL; under **Status → Targets**, confirm the `bebahapahapa-api` job is **UP** (Prometheus scrapes the API on the host via `host.docker.internal:8080`, so **`make run`** must be running).

This setup is separate from API JWT auth: **`GET /metrics`** on the API (**http://localhost:8080/metrics**) is also **unauthenticated**. Do not expose Prometheus or `/metrics` publicly without edge protection (ingress, separate listener, or similar).

## Run API only

If PostgreSQL is already running (Compose or otherwise), you only need env vars and the API:

```bash
export DATABASE_URL='postgres://bebahapahapa:bebahapahapa@localhost:5433/bebahapahapa?sslmode=disable'
export JWT_SECRET='01234567890123456789012345678901'
make run
```

## Smoke test script

A helper script `./smokeTest` performs:

- `POST /auth/signup`
- `POST /auth/login`
- `GET /api/v1/users/{id}/reviews` (verification)

Run it:

```bash
./smokeTest
```

Or via Make:

```bash
make smoke-test
```

Optionally target a different API base URL:

```bash
BASE_URL=http://localhost:8080 ./smokeTest
```

## Curl Auth Workflow

Use these commands to login and reuse the JWT for authenticated `/api/v1/*` calls.

```bash
export BASE_URL=http://localhost:8080

# Optional: signup once
curl -sS -X POST "$BASE_URL/auth/signup" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "demo_user",
    "email": "demo_user@example.com",
    "password": "StrongPass123!",
    "display_name": "Demo User"
  }'

# Login and capture token + user id
LOGIN_RESPONSE=$(curl -sS -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo_user@example.com",
    "password": "StrongPass123!"
  }')

TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token')
USER_ID=$(echo "$LOGIN_RESPONSE" | jq -r '.user.id')
```

Then call protected endpoints with `Authorization: Bearer $TOKEN`:

```bash
# List reviews
curl -sS "$BASE_URL/api/v1/reviews?page=1&per_page=10" \
  -H "Authorization: Bearer $TOKEN"

# Create review (subject is required)
curl -sS -X POST "$BASE_URL/api/v1/reviews" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "rating": 4.5,
    "comment": "Great espresso.",
    "subject": {
      "type": "place",
      "display_name": "Bebahapahapa Cafe",
      "category": "Cafe"
    }
  }'

# List current user's reviews
curl -sS "$BASE_URL/api/v1/users/$USER_ID/reviews?page=1&per_page=10" \
  -H "Authorization: Bearer $TOKEN"
```

## Tests

```bash
# Unit + integration (integration requires INTEGRATION_DATABASE_URL)
export INTEGRATION_DATABASE_URL="$DATABASE_URL"
go test ./... -coverprofile=coverage.out -covermode=atomic
```

CI provides `INTEGRATION_DATABASE_URL` against a service container.

## Makefile targets

- **`make docker-up`** — Compose up **detached** (`postgres`, `prometheus`) for local development
- **`make docker-up-fg`** — same stack **foreground** (logs in terminal; stop with Ctrl+C)
- **`make docker-down`** — stop Compose services
- **`make run`** — start API (`go run ./cmd/api`)
- **`make migrate-up`** / **`make migrate-down`** — DB migrations via `migrate` CLI (API also migrates on startup)
- **`make test`** — tests + coverage profile
- **`make smoke-test`** — run `./smokeTest` against a running API
- **`make swag`** — regenerate OpenAPI (`docs/`) from `cmd/api/main.go` annotations
- **`make web-install`** / **`make web-dev`** / **`make web-build`** / **`make web-test`** / **`make web-lint`** — frontend (`./web`)

## Web frontend

A Vite + React + TypeScript SPA lives under [`web/`](./web). It talks to this API via a Vite dev proxy (no CORS in local dev) and stores the JWT in `localStorage`. See [`web/README.md`](./web/README.md) for details. Local flow is summarized under [Development mode](#development-mode-run-locally).

In production, set `VITE_API_BASE_URL` to the API origin at build time and add the SPA origin to `CORS_ALLOWED_ORIGINS`.

For the SPA, copy **`web/.env.example`** to **`web/.env.local`** (ignored by git) and set your proxy target and optional Maps keys. Keys must stay **HTTP-referrer–restricted** in Google Cloud. See [`web/README.md`](./web/README.md#maps--places) for APIs and pricing.

## Architecture

Clean Architecture: `internal/domain` → `internal/app` → `internal/infra` (see `AGENTS.md`).

## API docs

With the server running, OpenAPI UI is served at http://localhost:8080/swagger/index.html.

### Swagger: bearer token

Protected routes use `Authorization: Bearer <jwt>`. The token comes from **`POST /auth/login`** (after **`POST /auth/signup`** if you do not have an account yet). The JSON response field is `access_token`.

1. Call **Signup** and **Login** from Swagger (or use the [Curl Auth Workflow](#curl-auth-workflow) to obtain `access_token`).
2. Click **Authorize**, open **BearerAuth**.
3. In **Value**, enter the **full** header credential: the word `Bearer`, a single space, then the JWT — for example `Bearer eyJhbGciOiJIUzI1NiIs...` (paste your real token after `Bearer `).

Swagger sends exactly what you type as the `Authorization` header. The API does **not** accept the raw JWT alone; it must include the `Bearer ` prefix, same as curl (`-H "Authorization: Bearer $TOKEN"`).
