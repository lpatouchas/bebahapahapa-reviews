# Bebahapahapa Reviews — Technical Plan

> **Date:** 2026-05-06
> **Status:** Approved
> **Overview:** A production-quality Go REST API for a review platform, built with clean architecture, DDD, and TDD. Users sign up with username/email/password, post half-star reviews for any subject (optionally geo-tagged), and browse reviews by user. Includes PostgreSQL, Prometheus metrics, structured logging, 100% test coverage, OpenAPI docs, Docker, CI, and database/flow documentation.

---

## Product Recap

- **Private platform** — all endpoints require authentication
- **Username/password auth** — signup with username, email, password; login returns a JWT Bearer token
- **Reviews** — any subject (free-form category), 0–5 half-star rating, text comment, optional lat/lng location
- **Views** — all reviews (map + list), single-user reviews
- **Frontend** — React SPA, built separately later. This plan covers the REST API only.

---

## Architecture

### Clean Architecture Layers

```mermaid
graph LR
    subgraph infra ["infra/ (Infrastructure Layer)"]
        subgraph inbound ["Inbound Communication Handlers"]
            HTTPHandlers["HTTP Handlers"]
            Middleware["Middleware"]
        end
        subgraph providers ["Interface Providers"]
            PostgresRepo["Postgres Repositories"]
            MetricsCollectors["Prometheus Collectors"]
        end
    end
    subgraph app ["app/ (Application Layer)"]
        AuthSvc["AuthService"]
        UserSvc["UserService"]
        ReviewSvc["ReviewService"]
    end
    subgraph domain ["domain/ (Domain Layer)"]
        UserEntity["User Entity"]
        ReviewEntity["Review Entity"]
        ValueObjects["Value Objects"]
        RepoInterfaces["Repository Interfaces"]
    end

    HTTPHandlers --> AuthSvc
    HTTPHandlers --> UserSvc
    HTTPHandlers --> ReviewSvc
    Middleware --> AuthSvc
    AuthSvc --> RepoInterfaces
    UserSvc --> RepoInterfaces
    ReviewSvc --> RepoInterfaces
    PostgresRepo -.->|implements| RepoInterfaces
```

**Dependency rule** (per the article): dependencies point inward. Domain has zero external imports. App depends only on domain. Infra depends on app and domain — it implements domain interfaces (outbound providers like storage) and consumes app services (inbound handlers like HTTP). Each layer has a `services.go` for per-layer wiring to keep `main.go` clean.

### DDD Domain Model

**Aggregates:**
- **User** (aggregate root) — id, username, email, password_hash, display_name, created_at, updated_at
- **Review** (aggregate root) — id, user_id, subject_name, category, rating, comment, location (nullable), metadata (JSONB, reserved for future category-specific attributes), created_at, updated_at

**Value Objects:**
- **Rating** — decimal, constrained to 0.0–5.0 in 0.5 increments, validated on construction
- **Location** — latitude + longitude pair, validated ranges
- **Category** — non-empty trimmed string

### Layer Object Separation (No Cross-Layer Struct Sharing)

Each layer has its own structs. No layer imports structs from another — conversion happens at the boundary.

```mermaid
graph TD
    subgraph infraLayer ["infra/http/ (DTOs)"]
        CreateReviewReq["CreateReviewRequest"]
        ReviewResp["ReviewResponse"]
        UserResp["UserResponse"]
    end
    subgraph domainLayer ["domain/ (Entities + Value Objects)"]
        UserEntity["User"]
        ReviewEntity["Review"]
        RatingVO["Rating"]
        LocationVO["Location"]
    end
    subgraph storageLayer ["infra/storage/ (DB Models)"]
        UserRow["UserRow"]
        ReviewRow["ReviewRow"]
    end

    CreateReviewReq -->|"handler converts to"| ReviewEntity
    ReviewEntity -->|"handler converts to"| ReviewResp
    UserEntity -->|"handler converts to"| UserResp
    ReviewEntity -->|"repo converts to"| ReviewRow
    ReviewRow -->|"repo converts to"| ReviewEntity
    UserEntity -->|"repo converts to"| UserRow
    UserRow -->|"repo converts to"| UserEntity
```

**Three struct families, zero coupling between them:**

- **Domain entities** (`internal/domain/`) — pure business objects. No `json`, no `db` tags. Constructed via builders with validation. These are the only objects the app layer operates on.
- **Handler DTOs** (`internal/infra/http/dto/`) — request structs (with `json` + `validate` tags) and response structs (with `json` tags). Handlers convert domain entities to/from DTOs. These are never passed to services.
- **Repository models** (`internal/infra/storage/postgres/model/`) — row structs with `db` tags for pgx scanning. The repository's public methods only accept and return **domain entities**. Internally, repositories convert to/from row models. Row models never leave the repository package.

**Data flow (app layer only sees domain entities):**

```
infra/http handler → DTO → domain Entity → app service → domain Entity → infra/storage repo (converts to RowModel internally) → domain Entity back
```

**Builder pattern on domain entities only.** Review has many optional fields (location, place_name), so a `ReviewBuilder` ensures valid construction:

```go
review, err := review.NewBuilder().
    UserID(userID).
    Subject("Central Park").
    Category("Park").
    Rating(4.5).
    Comment("Beautiful in autumn").
    Location(40.7829, -73.9654).
    PlaceName("Central Park").
    Build()
```

`Build()` validates all invariants and returns an error if anything is invalid. User entity uses a simpler `NewUser(...)` constructor since all fields are required.

---

## Project Structure

Following the [Clean Architecture in Go](https://pkritiotis.io/clean-architecture-in-golang/) article: **group-by-layer at the top, group-by-feature within each layer**.

```
bebahapahapa-reviews/
  cmd/
    api/
      main.go                         # entry point: config, DI wiring, server start
  internal/
    domain/                            # DOMAIN LAYER - pure business, zero external deps
      errors.go                       # Shared domain errors (ErrNotFound, ErrForbidden, ValidationError)
      pagination.go                   # PageParams, PagedResult value objects
      user/
        entity.go                     # User aggregate root
        repository.go                 # UserRepository interface
        mock_repository.go            # Hand-written testify mock (lives next to interface)
      review/
        entity.go                     # Review aggregate root + value objects (Rating, Location, Category)
        repository.go                 # ReviewRepository interface
        mock_repository.go            # Hand-written testify mock
    app/                               # APPLICATION LAYER - business logic / use cases, depends only on domain
      auth/
        service.go                    # AuthService interface + implementation (signup, login, JWT signing)
        service_test.go
        mock_service.go               # Mock for handler tests
      user/
        service.go                    # UserService interface + implementation (get user, list users)
        service_test.go
        mock_service.go
      review/
        service.go                    # ReviewService interface + implementation (CRUD, ownership check)
        service_test.go
        mock_service.go
      services.go                     # App-layer wiring: groups all service constructors
    infra/                             # INFRASTRUCTURE LAYER - inbound handlers + outbound providers
      http/                           # Inbound communication handlers
        server.go                     # Chi router setup, mount all routes, middleware chain
        middleware/
          auth.go                     # JWT validation middleware
          auth_test.go
          logging.go                  # Request logging + request ID injection
          metrics.go                  # Prometheus HTTP metrics middleware
          ratelimit.go                # Rate limiting middleware
          ratelimit_test.go
          timeout.go                  # Request context deadline middleware
          timeout_test.go
        dto/
          review_request.go           # CreateReviewRequest, UpdateReviewRequest (json + validate tags)
          review_response.go          # ReviewResponse (json tags)
          user_response.go            # UserResponse (json tags)
          auth_request.go             # SignupRequest, LoginRequest (json + validate tags)
          auth_response.go            # LoginResponse, token DTOs
          error_response.go           # ErrorResponse, FieldError
          pagination.go               # PaginatedResponse wrapper
        auth/
          handler.go                  # POST /auth/signup, POST /auth/login, POST /auth/logout
          handler_test.go
        user/
          handler.go                  # GET /api/v1/users, GET /api/v1/users/:id
          handler_test.go
        review/
          handler.go                  # GET/POST/PUT/DELETE /api/v1/reviews, GET /api/v1/users/:id/reviews
          handler_test.go
        health/
          handler.go                  # GET /healthz, GET /readyz
          handler_test.go
        response.go                   # respondJSON(), respondError() shared helpers
      storage/                        # Interface providers (outbound)
        postgres/
          model/
            user_row.go               # UserRow struct (db tags for pgx scanning)
            review_row.go             # ReviewRow struct (db tags for pgx scanning)
          user_repository.go          # PostgreSQL UserRepository implementation
          user_repository_test.go     # Integration tests (testcontainers)
          review_repository.go        # PostgreSQL ReviewRepository implementation
          review_repository_test.go
          connection.go               # Connection pool setup
          metrics_user_repository.go  # Decorator: wraps UserRepository with query metrics
          metrics_user_repository_test.go
          metrics_review_repository.go # Decorator: wraps ReviewRepository with query metrics
          metrics_review_repository_test.go
          pool_metrics.go             # Background collector for pgx connection pool stats
          pool_metrics_test.go
      metrics/
        registry.go                   # Central Prometheus registry, registers all collectors
        registry_test.go
      services.go                     # Infra-layer wiring: groups all infra constructors
    config/
      config.go                       # Structured config from env vars with validation
      config_test.go
    pkg/
      logger/
        logger.go                     # Logger init (format, level), context-aware slog.Handler
        logger_test.go
  migrations/
    000001_create_users.up.sql
    000001_create_users.down.sql
    000002_create_reviews.up.sql
    000002_create_reviews.down.sql
  docs/
    docs.go                           # auto-generated by swag init (embedded OpenAPI spec)
    swagger.json                      # auto-generated OpenAPI 3.0 JSON
    swagger.yaml                      # auto-generated OpenAPI 3.0 YAML
    database_model.md                 # ER diagram + table descriptions in mermaid
    user_flows.md                     # Sequence diagrams (auth, create review, browse)
    plans/                            # Project plans (format: yyyy-mm-dd_<name>.md)
      2026-05-06_kickstarting.md      # Initial product & technical plan
  docker-compose.yml                  # PostgreSQL, Prometheus, app
  Dockerfile                          # multi-stage build
  prometheus.yml                      # Prometheus scrape config
  .github/
    workflows/
      ci.yml                          # lint, test, coverage gate (100%)
  Makefile                            # run, test, lint, migrate, swag init, docker-compose up/down
  .golangci.yml                       # golangci-lint config (used in CI and locally)
  .gitignore                          # Go binaries, .env, vendor/, IDE files
  go.mod
  go.sum
  .env.example
  README.md
```

### Go Module

- **Module path:** `github.com/lpatouchas/bebahapahapa-reviews`
- **Go version:** 1.23

### Key Go Dependencies

- **Router:** `github.com/go-chi/chi/v5`
- **CORS:** `github.com/go-chi/cors`
- **Database:** `github.com/jackc/pgx/v5` (PostgreSQL driver)
- **Migrations:** `github.com/golang-migrate/migrate/v4`
- **Password hashing:** `golang.org/x/crypto/bcrypt`
- **Logging:** `log/slog` (stdlib structured logging, Go 1.21+)
- **Metrics:** `github.com/prometheus/client_golang`
- **Validation:** `github.com/go-playground/validator/v10`
- **Testing:** `github.com/stretchr/testify`, `github.com/testcontainers/testcontainers-go` (integration tests)
- **Rate limiting:** `golang.org/x/time/rate`
- **JWT:** `github.com/golang-jwt/jwt/v5`
- **HTML sanitization:** `github.com/microcosm-cc/bluemonday` (strips HTML tags from user input)
- **Swagger/OpenAPI:** `github.com/swaggo/swag` (generates spec from annotations), `github.com/swaggo/http-swagger/v2` (serves Swagger UI)

---

## Database Schema

```mermaid
erDiagram
    users {
        uuid id PK
        varchar username UK
        varchar email UK
        varchar password_hash
        varchar display_name
        timestamp created_at
        timestamp updated_at
    }
    reviews {
        uuid id PK
        uuid user_id FK
        varchar subject_name
        varchar category
        decimal rating
        text comment
        decimal latitude
        decimal longitude
        varchar place_name
        jsonb metadata
        timestamp created_at
        timestamp updated_at
    }
    users ||--o{ reviews : "has many"
```

Indexes: `reviews(user_id)`, `reviews(category)`, spatial index on `(latitude, longitude)` where both are not null.

---

## API Design

### Versioning

URL path versioning: all application endpoints live under `/api/v1/`. When breaking changes are needed, a `/api/v2/` group is added alongside v1. The Chi router mounts each version as a separate route group.

### Endpoints

| Method | Path | Query Params | Description | Auth |
|--------|------|-------------|-------------|------|
| POST | `/auth/signup` | | Register with username, email, password | No |
| POST | `/auth/login` | | Login with email + password, returns JWT | No |
| POST | `/auth/logout` | | Invalidate token (client discards it) | Yes |
| GET | `/api/v1/users` | `page`, `per_page` | List all users (paginated) | Yes |
| GET | `/api/v1/users/:id` | | Get user profile | Yes |
| GET | `/api/v1/reviews` | `page`, `per_page`, `category` | List all reviews (paginated, filterable) | Yes |
| POST | `/api/v1/reviews` | | Create a review | Yes |
| GET | `/api/v1/reviews/:id` | | Get a single review | Yes |
| PUT | `/api/v1/reviews/:id` | | Update a review (owner only) | Yes |
| DELETE | `/api/v1/reviews/:id` | | Delete a review (owner only) | Yes |
| GET | `/api/v1/users/:id/reviews` | `page`, `per_page` | List reviews by user (paginated) | Yes |
| GET | `/healthz` | | Liveness probe | No |
| GET | `/readyz` | | Readiness probe (checks DB) | No |
| GET | `/metrics` | | Prometheus metrics | No |
| GET | `/swagger/*` | | Swagger UI + OpenAPI spec | No |

### Authentication: Signup/Login + JWT Bearer Token

**Password handling:**
- Hashed with `bcrypt` (cost factor 10) in the app layer before storage
- `password_hash` stored as `VARCHAR(72)` — bcrypt includes the salt in the hash, no separate salt column
- Raw passwords never leave the app layer, never logged, never returned in responses

**Signup flow:** `POST /auth/signup` with `{ username, email, password, display_name }`. Service validates uniqueness (username + email), hashes password, creates user. Returns the created user (without password_hash).

```json
POST /auth/signup response (201 Created):
{ "id": "...", "username": "john", "email": "john@example.com", "display_name": "John Doe" }
```

**Login flow:** `POST /auth/login` with `{ email, password }`. Service looks up user by email, compares password with bcrypt. On success, returns JWT.

```json
POST /auth/login response (200 OK):
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": "2026-05-07T08:30:00Z",
  "user": { "id": "...", "username": "john", "display_name": "John Doe" }
}
```

**JWT details:**
- **Signing:** HS256 with a server-side secret from config
- **Transport:** `Authorization: Bearer <token>` header on every authenticated request
- **Contents:** `{ sub: user_uuid, email: "...", exp: ..., iat: ... }`
- **Expiration:** configurable via `JWT_EXPIRATION_HOURS` env var (default 24 hours). The `exp` claim is checked by the auth middleware on every request — expired tokens are rejected with `401 Unauthorized`
- **No refresh tokens** for now — on expiry, the frontend clears the stored token and redirects to the login page. User re-enters credentials

**Failed login:** returns `401 Unauthorized` with a generic message ("invalid email or password") — never reveals whether the email exists or the password was wrong.

### CORS (Cross-Origin Resource Sharing)

Required because the React SPA runs on a different origin than the API. Uses `github.com/go-chi/cors` middleware:

- `AllowedOrigins`: configurable list (e.g. `http://localhost:3000` in dev, `https://app.bebahapahapa.com` in prod)
- `AllowedMethods`: GET, POST, PUT, DELETE, OPTIONS
- `AllowedHeaders`: Authorization, Content-Type, X-Request-ID
- `AllowCredentials`: false (not needed with Bearer tokens)
- `MaxAge`: 86400 (cache preflight for 24h)

### Response Shapes (different per status code, like Spring Boot / GitHub / Stripe)

**2xx success — single item:** returns the resource directly.

```json
// 200 OK / 201 Created
{ "id": "...", "subject_name": "Central Park", "rating": 4.5, "category": "Park" }
```

**2xx success — paginated list:** returns items array with pagination fields at the top level.

```json
// 200 OK
{
  "items": [ { "id": "...", "subject_name": "Central Park" }, ... ],
  "total": 150,
  "page": 1,
  "per_page": 20,
  "total_pages": 8
}
```

**4xx/5xx error:** returns an error object. `code` is a string constant the frontend can switch on. `details` appears only for validation errors with per-field info.

```json
// 400 Bad Request (validation)
{
  "code": "VALIDATION_ERROR",
  "message": "Request validation failed",
  "details": [
    { "field": "rating", "message": "must be between 0 and 5" }
  ]
}

// 422 Unprocessable Entity (business rule)
{ "code": "INVALID_ENTITY", "message": "Rating must be in 0.5 increments" }

// 401 Unauthorized
{ "code": "UNAUTHORIZED", "message": "Missing or invalid token" }

// 404 Not Found
{ "code": "NOT_FOUND", "message": "Review not found" }

// 500 Internal Server Error
{ "code": "INTERNAL_ERROR", "message": "An unexpected error occurred" }
```

In Go, this is implemented with two helper functions used by all handlers:

```go
func respondJSON(w http.ResponseWriter, status int, payload any)
func respondError(w http.ResponseWriter, status int, code string, message string, details ...FieldError)
```

The frontend checks `response.ok` to decide the shape, and uses the `code` field for programmatic error handling.

### Standard HTTP Headers (set via middleware)

**On every response:**
- `Content-Type: application/json`
- `X-Request-ID: <uuid>` — unique per request, included in all logs for traceability. If the client sends an `X-Request-ID` header, the server echoes it; otherwise generates one.

**Security headers (production):**
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Strict-Transport-Security: max-age=31536000; includeSubDomains` (HTTPS only)

### Pagination (offset-based)

All list endpoints accept `page` (default 1) and `per_page` (default 20, max 100). Response includes pagination fields at the top level. Repositories accept a `PageParams` value object and return a `PagedResult[T]` with items + total count.

---

## Observability: Metrics

Four categories of metrics, each instrumented at the appropriate layer:

### HTTP Metrics (middleware — outermost layer, captures full request lifecycle)

- `http_requests_total` (Counter) — labels: `method`, `path`, `status_code` — derives RPS and error rate
- `http_request_duration_seconds` (Histogram, default buckets) — labels: `method`, `path` — derives p50/p90/p99 latency
- `http_requests_in_flight` (Gauge) — current concurrent requests
- `http_request_size_bytes` (Histogram) — labels: `method`, `path`
- `http_response_size_bytes` (Histogram) — labels: `method`, `path`

Implemented in `internal/infra/http/middleware/metrics.go`.

### Database Query Metrics (repository decorator pattern)

Each repository interface gets a metrics decorator that wraps the real Postgres implementation. The decorator measures every method call without polluting the SQL logic:

```
main.go wiring: postgresRepo → metricsDecorator(postgresRepo) → injected into service
```

- `db_query_duration_seconds` (Histogram, default buckets) — labels: `method`, `entity` (e.g. `FindAll`, `review`)
- `db_query_errors_total` (Counter) — labels: `method`, `entity`

Implemented in `internal/infra/storage/postgres/metrics_*_repository.go`.

### Connection Pool Metrics (background collector, reads pgx pool stats)

- `db_pool_connections_total` (Gauge) — labels: `state` (idle, in_use, total)
- `db_pool_acquire_count_total` (Counter) — cumulative connection acquisitions
- `db_pool_acquire_duration_seconds` (Histogram) — time spent waiting for a connection

Implemented in `internal/infra/storage/postgres/pool_metrics.go`. Runs as a background goroutine collecting stats every 15 seconds.

### System/Runtime Metrics (built-in, zero custom code)

Provided automatically by `prometheus.NewGoCollector()` and `prometheus.NewProcessCollector()`:

- `go_goroutines`, `go_memstats_alloc_bytes`, `go_gc_duration_seconds` — Go runtime
- `process_cpu_seconds_total`, `process_resident_memory_bytes`, `process_open_fds` — OS process

### Key Prometheus Queries (for dashboarding)

- **RPS:** `rate(http_requests_total[1m])`
- **Error rate:** `rate(http_requests_total{status_code=~"5.."}[1m]) / rate(http_requests_total[1m])`
- **p99 latency:** `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))`
- **Slow queries:** `histogram_quantile(0.99, rate(db_query_duration_seconds_bucket[5m]))`
- **Pool saturation:** `db_pool_connections_total{state="in_use"} / db_pool_connections_total{state="total"}`

---

## Logging Strategy

Uses Go's standard `log/slog` (structured logging, stdlib). Equivalent to SLF4J + Logback in Java.

**Format:** JSON in production (for log aggregation), human-readable text in development. Configured via `LOG_FORMAT` env var (`json` or `text`).

**Log levels:** `LOG_LEVEL` env var — `debug`, `info`, `warn`, `error`.

- **INFO** — normal operations: HTTP requests, entities created/updated/deleted, auth events, startup/shutdown
- **WARN** — recoverable issues: validation failures, failed logins, slow requests (>1s), ownership denied
- **ERROR** — unexpected failures: DB connection errors, unhandled errors (trigger 500 responses)
- **DEBUG** — detailed diagnostics, disabled in production

**Request ID propagation:** The logging middleware generates or extracts `X-Request-ID`, stores it in `context.Context`. Every layer uses `slog.InfoContext(ctx, ...)` which automatically includes `request_id` and `user_id` from context via a custom `slog.Handler` wrapper. This is equivalent to Java's MDC (Mapped Diagnostic Context).

**Per-layer logging rules:**

- **Middleware:** every request (method, path, status, duration, request_id). Slow requests (>1s) logged at WARN.
- **Handler:** validation failures at WARN.
- **Service:** business operations at INFO (created, updated, deleted), auth events at INFO/WARN, ownership violations at WARN.
- **Repository:** only unexpected DB errors at ERROR. Normal operations produce no logs (metrics cover performance).
- **Startup/shutdown:** config loaded, server listening, migrations applied, graceful shutdown stages at INFO.

**Never logged:** passwords, JWT tokens, full request bodies, stack traces on expected errors.

**Implementation files:**

- `internal/infra/http/middleware/logging.go` — request logging middleware + request ID injection
- `internal/pkg/logger/logger.go` — logger initialization (format, level), custom slog.Handler that extracts request_id/user_id from context

---

## Error Handling Strategy

Errors flow upward through layers using Go's standard `error` interface + custom domain error types. The infra HTTP handler is the only place where errors are translated into HTTP status codes.

### Domain Errors (`internal/domain/errors.go`)

```go
var (
    ErrNotFound      = errors.New("not found")
    ErrAlreadyExists = errors.New("already exists")
    ErrForbidden     = errors.New("forbidden")
)

// ValidationError carries a reason for 422 responses.
type ValidationError struct {
    Message string
}
```

### Error Flow

```
Repository returns: ErrNotFound, raw DB errors (wrapped)
       ↓
Service returns: domain errors, or wraps infra errors with context
       ↓
Handler maps: domain error → HTTP status code + error response JSON
```

### Handler Mapping (centralized helper)

```go
func mapServiceError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        respondError(w, 404, "NOT_FOUND", "Resource not found")
    case errors.Is(err, domain.ErrForbidden):
        respondError(w, 403, "FORBIDDEN", "You do not have permission")
    case errors.Is(err, domain.ErrAlreadyExists):
        respondError(w, 409, "CONFLICT", "Resource already exists")
    case errors.As(err, &domain.ValidationError{}):
        respondError(w, 422, "INVALID_ENTITY", err.Error())
    default:
        slog.Error("unexpected error", "error", err)
        respondError(w, 500, "INTERNAL_ERROR", "An unexpected error occurred")
    }
}
```

The 500 case logs the real error but never exposes it to the client. All other cases return structured, predictable responses.

### Ownership Authorization

`PUT /api/v1/reviews/:id` and `DELETE /api/v1/reviews/:id` check that the authenticated user's ID matches the review's `user_id`. If not, the service returns `ErrForbidden`. This is an app-layer concern, not middleware.

---

## Request Timeouts

Middleware sets a context deadline on every request (configurable, default 30 seconds). If a database query or external call exceeds the deadline, the context is cancelled and the handler returns `504 Gateway Timeout`. Implemented in `internal/infra/http/middleware/timeout.go`.

---

## Input Sanitization

All user-submitted text fields (subject_name, category, comment) are stripped of HTML tags on the server before being stored. This is defense-in-depth — the React frontend also escapes on render. Sanitization happens in the app layer before persisting via a `sanitize.StripTags()` utility using `github.com/microcosm-cc/bluemonday` (a well-tested HTML sanitizer for Go).

---

## Validation Strategy (Two Layers)

**Infra HTTP layer (structural):** `go-playground/validator` struct tags on DTOs — catches missing fields, type mismatches, out-of-range values. Returns `400 Bad Request` with per-field error messages.

**Domain layer (business rules):** Value object constructors (`NewRating`, `NewLocation`, `NewCategory`) and `ReviewBuilder.Build()` enforce invariants that struct tags cannot express (0.5 increment rule, lat/lng must come as a pair, trimmed-string-not-empty). Returns `422 Unprocessable Entity` with a reason.

Both layers are tested independently: DTO validation in handler tests, domain validation in domain unit tests.

---

## Interfaces, Mocking & Testing Strategy

### Domain Interfaces (defined by the consumer, implemented by infrastructure)

```go
// internal/domain/user/repository.go
type Repository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    FindAll(ctx context.Context, params PageParams) (*PagedResult, error)
    ExistsByUsername(ctx context.Context, username string) (bool, error)
    ExistsByEmail(ctx context.Context, email string) (bool, error)
}
```

```go
// internal/domain/review/repository.go
type Repository interface {
    Create(ctx context.Context, review *Review) error
    FindByID(ctx context.Context, id uuid.UUID) (*Review, error)
    FindAll(ctx context.Context, params PageParams) (*PagedResult, error)
    FindByUserID(ctx context.Context, userID uuid.UUID, params PageParams) (*PagedResult, error)
    Update(ctx context.Context, review *Review) error
    Delete(ctx context.Context, id uuid.UUID) error
}
```

### App Service Interfaces (consumed by infra HTTP handlers)

```go
// internal/app/review/service.go
type ReviewService interface {
    CreateReview(ctx context.Context, review *review.Review) (*review.Review, error)
    GetReview(ctx context.Context, id uuid.UUID) (*review.Review, error)
    GetAllReviews(ctx context.Context, params PageParams) (*PagedResult, error)
    GetReviewsByUser(ctx context.Context, userID uuid.UUID, params PageParams) (*PagedResult, error)
    UpdateReview(ctx context.Context, userID uuid.UUID, review *review.Review) (*review.Review, error)
    DeleteReview(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) error
}
```

```go
// internal/app/auth/service.go
type AuthService interface {
    Signup(ctx context.Context, username, email, password, displayName string) (*user.User, error)
    Login(ctx context.Context, email, password string) (token string, expiresAt time.Time, u *user.User, err error)
}
```

`UpdateReview` and `DeleteReview` accept `userID` (from the JWT) and check ownership before proceeding — returns `ErrForbidden` if the user doesn't own the review.
`Signup` checks username/email uniqueness, hashes the password with bcrypt, and creates the user. `Login` verifies credentials and returns a signed JWT.

### Hand-Written Testify Mocks

Each layer mocks the interface of the layer below it using `github.com/stretchr/testify/mock`:

- **App service tests** mock `domain/review.Repository` and `domain/user.Repository`
- **Infra handler tests** mock app service interfaces (`ReviewService`, `UserService`, `AuthService`)

Mock files live next to the interface they mock, following the article's pattern:

- **Domain mocks** (e.g. `internal/domain/review/mock_repository.go`) — used by app-layer service tests
- **App service mocks** (e.g. `internal/app/review/mock_service.go`) — used by infra-layer handler tests

### TDD Approach (Red-Green-Refactor)

1. **Domain layer** — unit test value object validation (Rating rejects 5.3, Location rejects lat=200), entity construction via builders
2. **App layer** — unit test with hand-written testify mocks of repository interfaces, test business rules
3. **Infra HTTP layer** — HTTP tests using `httptest.NewRecorder()` with hand-written testify mocks of app service interfaces, test request validation, status codes, response shapes
4. **Infra storage layer** — integration tests using `testcontainers-go` to spin up a real PostgreSQL container, test actual SQL queries
5. **Coverage gate** — CI fails if coverage drops below 100%

---

## User Flow Diagrams (to be generated in `docs/user_flows.md`)

Key flows to document:

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Go API
    participant DB as PostgreSQL

    Note over U,DB: Signup Flow
    U->>FE: Fill signup form
    FE->>API: POST /auth/signup {username, email, password, display_name}
    API->>API: Validate input (DTO validation)
    API->>DB: Check username/email uniqueness
    API->>API: bcrypt.Hash(password)
    API->>DB: INSERT user (with password_hash)
    API-->>FE: 201 Created + user JSON (no password_hash)

    Note over U,DB: Login Flow
    U->>FE: Enter email + password
    FE->>API: POST /auth/login {email, password}
    API->>DB: SELECT user by email
    API->>API: bcrypt.Compare(password, hash)
    alt password matches
        API->>API: Sign JWT (HS256)
        API-->>FE: 200 OK + {access_token, expires_at, user}
    else password wrong or user not found
        API-->>FE: 401 Unauthorized "invalid email or password"
    end
```

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Go API
    participant DB as PostgreSQL

    U->>FE: Fill review form, submit
    FE->>API: POST /api/v1/reviews (JWT in header)
    API->>API: Validate JWT, extract user_id
    API->>API: Validate review (rating, category, location)
    API->>DB: INSERT review
    DB-->>API: review row
    API-->>FE: 201 Created + review JSON
```

---

## Implementation Order

Build bottom-up, test-first, one layer at a time. Each step produces a tested, working increment.

1. Scaffold project: go.mod, directory structure, config loading with validation, Dockerfile, docker-compose.yml (Postgres + Prometheus), .env.example, README, CI workflow
2. Define domain layer: User and Review entities, value objects (Rating, Location, Category) with validation, repository interfaces. 100% unit tested.
3. Write PostgreSQL migrations (users, reviews tables + indexes), set up golang-migrate, connection pool with pgx. Document schema in docs/database_model.md
4. Implement Postgres repositories (UserRepository, ReviewRepository). Integration-tested with testcontainers-go.
5. Implement services (AuthService, UserService, ReviewService) with business logic. Unit tested with mocked repos.
6. Implement HTTP handlers + Chi router: auth endpoints, user endpoints, review endpoints, health/ready. Unit tested with httptest + mocked services.
7. Implement middleware: JWT auth, structured request logging (slog), Prometheus HTTP metrics, rate limiting. Tested.
8. Add swaggo annotations to all handlers, run swag init to generate OpenAPI spec, mount Swagger UI at /swagger/*, write user flow sequence diagrams in docs/user_flows.md
9. Wire everything in main.go with DI, graceful shutdown, run full end-to-end smoke test via docker-compose
