# Bebahapahapa Reviews — Agent Instructions

## Project Overview

A production-quality Go REST API for a review platform. Users sign up with username/email/password, post half-star reviews (0-5 in 0.5 increments) for any subject (optionally geo-tagged), and browse reviews by user. The React SPA is planned under `web/`; see [React Web Frontend](docs/plans/2026-05-06_react-web-frontend.md).

## Architecture

This project follows **Clean Architecture** as described in [pkritiotis.io/clean-architecture-in-golang](https://pkritiotis.io/clean-architecture-in-golang/): group-by-layer at the top, group-by-feature within each layer.

### Three Layers (dependency rule: inward only)

```
domain/ (innermost) ← app/ ← infra/ (outermost)
```

- **`internal/domain/`** — Pure business logic. Zero external imports. Contains entities, value objects, repository interfaces, and domain errors. No `json` or `db` struct tags.
- **`internal/app/`** — Application services (use cases). Depends only on domain. Accepts **app-defined commands / inputs** from callers, constructs domain entities internally, calls repositories. Contains business logic, ownership checks, password hashing, input sanitization, JWT signing. Grouped by feature: `auth/`, `user/`, `review/`.
- **`internal/infra/`** — Infrastructure. Depends on app and domain. Contains:
  - `http/` — Inbound handlers (Chi router, middleware, DTOs with `json`/`validate` tags)
  - `storage/postgres/` — Outbound providers (repository implementations, row models with `db` tags)
  - `metrics/` — Prometheus registry

### Key Architectural Rules

1. **No cross-layer struct sharing.** Each layer has its own structs. Conversion happens at the boundary.
   - Domain entities: no tags, constructed via builders
   - Handler DTOs (`infra/http/dto/`): `json` + `validate` tags (HTTP transport only)
   - Application use-case inputs (`internal/app/<feature>/`, e.g. command structs): transport-agnostic; **defined in app** so `app` never imports `infra/http/dto`
   - Repository models (`infra/storage/postgres/model/`): `db` tags for pgx
2. **Handlers do not pass domain entities into application services (inbound writes).** Decode requests to **handler DTOs** only. Map `dto` → **app-layer command / input structs** (same feature package as the service), then call the service. **Application services** load aggregates from repositories as needed, validate, sanitize, and **build domain entities** via builders and value objects. Repositories still expose **domain** types only; handlers **never** construct `internal/domain/...` values for write use cases—**infra maps DTO → app input → service owns domain**. For **responses**, handlers may map domain results to response DTOs. The app layer **must not import** `infra/http/dto` or storage row models (inward dependency rule). *Exception / legacy: review create/update still builds `*review.Review` in `infra/http` and passes it to the service—Known issue #4; new code must follow the command pattern.*
3. **Repository public API returns domain entities.** Row model conversion is internal to the repository.
4. **Builder pattern on domain entities only** (especially `Review` which has optional fields).
5. **Per-layer wiring** via `services.go` in `app/` and `infra/` — keeps `main.go` clean.
6. **Mocks live next to the interface they mock**, not next to tests (e.g. `domain/review/mock_repository.go`).
7. **Keep HTTP handlers thin.** Decode and validate transport DTOs, extract auth and route/query params, **map DTO → app-layer command**, invoke the application service, map errors and marshal responses. **Do not** construct domain entities or encode use-case merge rules in handlers—those stay in `internal/app` (see rule 2). Small **DTO→command** mappers in `infra/http` are fine; they must not return `internal/domain` types for writes.
8. **Keep SQL out of repository methods.** Do not inline query strings inside repository methods; store SQL in dedicated `*_queries.go` files in the same package and reference constants from repository code.
9. **Instrument cross-cutting concerns with decorators, not inline calls.** For Prometheus (or similar), wrap the type that implements the interface: an outer struct holds `inner` (the real implementation), implements the same interface by delegating to `inner`, and records duration/errors around each method. Never import observability clients in `internal/domain/` or `internal/app/`; wrappers live in `internal/infra/` and are wired in `infra/services.go` (see Metrics below).

### Validation — Two Layers

- **Infra HTTP** (`go-playground/validator` struct tags on DTOs): catches missing fields, type/range errors → `400 Bad Request`
- **Domain** (value object constructors, `ReviewBuilder.Build()`): enforces business invariants (0.5 increment, lat/lng pairing) → `422 Unprocessable Entity`

### Error Handling

- Domain errors (`ErrNotFound`, `ErrForbidden`, `ErrAlreadyExists`, `ValidationError`) defined in `internal/domain/errors.go`
- Errors flow upward unchanged through layers
- Only `infra/http` maps domain errors to HTTP status codes via `mapServiceError()`
- 500 errors: log the real error, return generic message to client

### Authentication

- Username/password signup, bcrypt hashing (cost 10) in app layer
- JWT (HS256) via `Authorization: Bearer <token>` header
- Auth middleware on all `/api/v1/*` routes
- Failed login returns generic "invalid email or password" — never leaks email existence

### Response Shapes

- **2xx single:** return resource directly as JSON
- **2xx list:** `{ items: [...], total, page, per_page, total_pages }`
- **4xx/5xx:** `{ code: "ERROR_CODE", message: "...", details?: [...] }`

### Logging

- `log/slog` structured logging. JSON in production, text in dev.
- Request ID propagated via `context.Context` (like Java MDC)
- Never log passwords, JWT tokens, or full request bodies

### Metrics

- **HTTP:** `infra/http/middleware` — request count, duration, in-flight, sizes (registered on the app registry).
- **Database repositories:** **decorator pattern** in `internal/infra/storage/postgres/` — types like `MetricsUserRepository` / `MetricsReviewRepository` implement the same `domain/*/Repository` interface as the Postgres repos, delegate every call to an `inner` repository, and observe `db_query_duration_seconds` and `db_query_errors_total` (labels `method`, `entity`). Constructors: `NewDBQueryMetrics`, `NewMetrics*Repository`. Composition in `infra/services.go`: `NewMetrics*(New*Repository(pool), dbm)`.
- **Application services (use cases):** use the **same decorator pattern** when you need per-use-case metrics (latency, errors, or custom counters). Add `Metrics*Service` types under `internal/infra/` (e.g. next to HTTP or storage wiring) that implement `app/<feature>.Service`, wrap the concrete service from `app.NewServices`, and register dedicated metric vectors on the Prometheus registry. Do not add Prometheus or timing code inside `internal/app/*` service implementations.
- **Pool:** background collector in `postgres/pool_metrics.go` for pgx pool stats.
- **System:** Go runtime + process collectors via `infra/metrics.NewRegistry()` (automatic).

## Tech Stack

- **Module:** `github.com/lpatouchas/bebahapahapa-reviews`
- **Language:** Go 1.23
- **Router:** chi/v5
- **Database:** PostgreSQL via pgx/v5
- **Migrations:** golang-migrate
- **Testing:** testify + testcontainers-go
- **Metrics:** prometheus/client_golang
- **API docs:** swaggo/swag + http-swagger

## Testing Requirements

- **100% test coverage** — CI fails below this threshold
- **TDD (Red-Green-Refactor)** for all new features
- **All tests must be table-driven** (use test case structs/slices with subtests).
- **Hand-written testify mocks** (no code generation tools)
- Domain: unit test value objects and builders
- App: unit test with mocked repository interfaces
- Infra HTTP: httptest with mocked service interfaces
- Infra storage: integration tests with testcontainers-go (real PostgreSQL)

## Code Style

- Idiomatic Go: follow standard Go conventions (effective Go, Go proverbs)
- Comments only on methods with non-obvious business logic — do not narrate what code does
- No `json`, `db`, or framework tags on domain entities
- Always use `context.Context` as first parameter in interface methods

## Known issues

1. **`make swag` depends on a `swag` binary on `PATH`.** If the tool is not installed, the target fails. Regeneration can still be done with `go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs` until the Makefile is adjusted.
2. **`/swagger/*` and `/metrics` are mounted without authentication** on the same router as the API. For internet-facing deployments, assume public OpenAPI UI and Prometheus scrape exposure unless gated at the edge (ingress, separate listener, or env-controlled registration).
3. **Swagger pagination models can drift from runtime responses.** Paginated list shapes are documented via dedicated structs in `infra/http/dto/` for swag; the handlers still emit `dto.PaginatedResponse[T]`. If pagination fields change, update both or the spec will be wrong.
4. **Review write path, handler inputs, and read-side packaging (deferred cleanup).**
   - **Writes / handler boundary:** HTTP builds a domain `*review.Review` (factory) and the app service re-merges / re-sanitizes on create/update. That violates **Key Architectural Rule 2** (inbound writes must use DTO → app command, not domain from handlers). The handler should also **not** drive the use case with **parallel** arguments (`*review.Review` plus separate `SubjectInput`). Prefer **one** HTTP request DTO (body embeds subject when needed) mapped to **one** app-layer command (e.g. `CreateReviewCommand` / `UpdateReviewCommand`) that carries both the review fields and the subject payload; the **application service** builds domain `Review` / calls `Subject` as needed. Today the factory cannot know persisted metadata until after `FindByID`, which forces compensating logic in `app/review`.
   - **Reads / `ViewService`:** *Design choice, not a hard violation of “Review as aggregate root.”* The root mainly bounds **write** consistency. A separate **`app/review.ViewService`** (`view.go`) is optional **CQRS-lite** read packaging (reviews + `FindByIDs` + counts). **Alternative:** merge hydrated **Get/List** into **`review.Service`** if we want fewer exported types—either way the joined read model is still “a review plus joined subject,” not a second aggregate.
   - **`reviewFromSubject`:** remains a **TODO** to fold into an app-layer factory with this cleanup (see `app/review` service comment).
   - **Planned fix (writes + commands):** explicit command-style inputs at the HTTP → app boundary; domain construction only inside `internal/app`; align with the “no cross-layer struct sharing” rule in spirit.

## Plans

Project plans are stored in `docs/plans/` with the naming format `yyyy-mm-dd_<descriptive-name>.md`.

When creating a new plan:
1. Save it to `docs/plans/` following the naming convention
2. Include date, status, and overview at the top
3. Document key decisions and their rationale
4. Add a reference to the list below
5. **Run a plan review pass before declaring it ready.** Once a plan looks complete, deliberately re-read it as a critic and surface issues before any code is written. At minimum, check for:
   - Missing edge cases (empty/null inputs, error/loading states, offline, auth failure, rate limits, quota).
   - Integration gotchas with third-party SDKs/APIs (deprecated APIs, version-specific behavior, billing/cost surface, required Cloud Console setup, custom-element TS typing).
   - Hidden cross-cutting concerns (theming/dark mode, accessibility, i18n, CSP, observability, telemetry).
   - Architectural consistency with this file (clean-architecture layers, decorator pattern for cross-cutting concerns, two-layer validation, SQL kept out of repo methods, etc.).
   - Test plan completeness (happy path, error path, fallback when an optional dep is missing, mock strategy for external SDKs).
   - Backwards compatibility / data migration implications, and whether a deferred item (e.g. a missing column) will be expensive to add later.
   - Documentation impact: `README.md`, `.env.example`, `web/README.md`, Swagger annotations, and any Makefile target the change touches.

   Update the plan file in place with whatever the review pass uncovered. Only after that pass is the plan ready to execute.

- 2026-05-08: [Subject domain — Phase 2 media addendum](docs/plans/2026-05-08_subject-domain-media.md) — SPA Media tab + docs closeout (extends place-review-grouping Phase 2)

- 2026-05-06: [Kickstarting](docs/plans/2026-05-06_kickstarting.md) — Initial product & technical plan, architecture decisions, API design
- 2026-05-06: [React Web Frontend](docs/plans/2026-05-06_react-web-frontend.md) — `web/` Vite + React + TS, Tailwind/shadcn, MVP scope, env file layout
- 2026-05-07: [Google Maps Location Picker](docs/plans/2026-05-07_google-maps-location-picker.md) — Replace manual lat/lng inputs in the review form with a Google Maps picker (Places autocomplete + draggable pin); auto-fills `place_name`, `subject_name`, `category`; no backend changes
- 2026-05-08: [Place / review grouping (subjects)](docs/plans/2026-05-08_place-review-grouping.md) — `subjects` entity, `reviews.subject_id`, subject-only HTTP/SPA after sub-phase **1.13**; Phase 2 adds `media` subjects ([addendum](docs/plans/2026-05-08_subject-domain-media.md))

## Branching

Each plan is implemented on its own branch using gitflow semantics so `main` stays releasable and reviews are scoped:

- Branch from up-to-date `main`: `git checkout -b feature/<short-name>`.
- `<short-name>` mirrors (or shortens) the plan's filename slug — e.g. `feature/google-maps-location-picker` for `docs/plans/2026-05-07_google-maps-location-picker.md`. One branch per plan; follow-up tweaks that extend the same plan (e.g. read-only map on the detail page) ride on that branch until it merges.
- **Place / subject roadmap (`docs/plans/2026-05-08_place-review-grouping.md`):** implement each sub-phase in a **git worktree** under **`.worktrees/<branch-suffix>/`** (e.g. `feature/subject-1.7-write-service-dual-shape` → `.worktrees/subject-1.7-write-service-dual-shape`). Keep the **root clone on `main`** while the feature branch is checked out only in that worktree. See the plan’s **Phase boundary checklist** and Lessons Learned for commands.
- Use `fix/<short-name>` for bug fixes or workflow changes that don't have a plan, and `chore/<short-name>` for tooling-only changes.
- Open the PR against `main` only after the workflow below is green (tests, coverage, code-review pass, docs).
- Never commit feature work directly to `main`. If you started on `main` by mistake, branch off before committing (`git checkout -b feature/<name>` on dirty worktree carries the changes over).

## Lessons Learned

<!-- Agent appends here after each task -->
- 2026-05-09: **Phase 2 (media subjects)** on **`feature/subject-phase-2-media`**: **`MediaEditor`** + active **Media** tab in **`SubjectPicker`**; **`ReviewForm`** Zod **union** for place vs media (avoid **`discriminatedUnion`** when member schemas use **`.superRefine`** — Zod wraps them as **`ZodEffects`** and **`discriminatedUnion` fails at runtime**); **`reviewToDefaultSubjectInput`** hydrates **`type: media`** + **`year`**; detail page **External link** card for **`provider_url`**; docs **`docs/plans/2026-05-08_subject-domain-media.md`**. Backend **`media` / `(media, uri)`** was already on **`main`**; branch verifies **`go test ./...`** + **`npm test`** + **`npm run build`**.
- 2026-05-09: Sub-phase **1.13** (**cleanup / single-shape**): migration **`000005_reviews_drop_legacy_fields`** backfills **`subjects`** for any **`reviews.subject_id IS NULL`** rows, drops legacy review columns, sets **`subject_id NOT NULL`**, FK **`ON DELETE RESTRICT`**; domain **`review.Review`** is **`user_id` + `subject_id` + rating/comment/metadata** only; HTTP **`CreateReviewRequest` / `UpdateReviewRequest` / `ReviewResponse`** and **`web/src/types/api.ts`** are subject-first; **`ViewService`** errors if a review’s subject row is missing. **Rollback** needs a **DB snapshot** (down migration is best-effort). **`approve 1.13`** 2026-05-09; merged to **`main`** as one squash commit. Run **`go test ./...`**, **`cd web && npm install && npm test && npm run build`**, apply migrations on dev DB before deploy.
- 2026-05-08: Sub-phase **1.12** (**frontend list/detail subject UX**) is **approved** on **`feature/subject-1.12-fe-list-detail`** (worktree **`.worktrees/subject-1.12-fe-list-detail`**): subject-scoped **`/reviews?subject_id=`** list with banner + **Leave subject filter**; **`ReviewCard`** **+N more** (primary-tint pill) and type icons; **`ReviewDetailPage`** **`provider_url`** CTA (**`openLinkLabelForSubject`**), **`coordsFromReview`**, related reviews with **`exclude_review_id`**; **`uriLabels`** extended.
- 2026-05-08: Sub-phase **1.11** (**SubjectPicker + new-shape `ReviewForm`**): SPA create/update sends **`{ rating, comment, subject }`** only (**SubjectInput** with optional **google_maps** **external_ref** from **PlaceSelection.placeId**); **SubjectPicker** wraps **LocationPicker** + display name / category fields, Place tab active and Media stub; **reviewToDefaultSubjectInput** hydrates edit defaults from **review.subject** or legacy flat fields; **uriLabels.prettyLabelForUrl** for known media hosts (Phase 2 presentation); **LocationPicker** requests **id** in **fetchFields**. In **ReviewForm** tests, call map callbacks via **pickerHandle.current** on each action so **onClear** / **onPlacePick** are not stale closures from the first render. **Approved** on **feature/subject-1.11-fe-subject-picker** (worktree **.worktrees/subject-1.11-fe-subject-picker**).
- 2026-05-09: Sub-phase **1.9** (**HTTP dual-shape**: `CreateReviewRequest` / `UpdateReviewRequest` accept legacy flat fields **or** embedded `subject`; **`subject_factory`** + **`review_factory`** dispatch; reads use **`ReviewViews`**; **`GET /reviews?subject_id=`** + **`exclude_review_id`**; OpenAPI + **`docs/user_flows.md`** updated) is **approved** on **`feature/subject-1.9-http-dual-shape`** (worktree **`.worktrees/subject-1.9-http-dual-shape`**).
- 2026-05-08: Sub-phase **1.10** (**frontend dual-shape `ReviewResponse`**): `web/src/types/api.ts` makes legacy review fields optional and adds optional `subject`, `subject_id`, and `subject_reviews_total`; **`web/src/types/api.test-d.ts`** holds compile-time fixtures for legacy-only vs subject-bearing API payloads; **`fetchReviews`** / **`queryKeys.reviews`** accept optional **`subject_id`** and **`exclude_review_id`**; list/detail/edit/create UIs prefer **`subject?.display_name`** / **`subject?.category`** with legacy fallbacks. New git worktrees need **`cd web && npm install`** before **`npm test`**. **`@vis.gl/react-google-maps`** map-click detail can surface **`placeId: string | null`** — type handlers accordingly. **Approved** on **`feature/subject-1.10-fe-types-dual-shape`** (worktree **`.worktrees/subject-1.10-fe-types-dual-shape`**).
- 2026-05-08: Sub-phase **1.8** (**read-side `app/review.ViewService`**: `ReviewView` bundles `*review.Review`, optional `*domain/subject.Subject`, and **`SubjectReviewsTotal`** from **`CountBySubjectIDs`**; **`ListBySubject`** uses **`FindBySubjectID`** on the review repo; **`app.Services.ReviewViews`** wires **`NewViewService(reviews, subjects)`**; HTTP still uses the write **`Review`** service until **1.9**) is **approved** on branch **`feature/subject-1.8-view-service`** (worktree **`.worktrees/subject-1.8-view-service`**). Open design notes (no code change in 1.8): **`ViewService` vs merging reads into `review.Service`** and **single create command vs parallel handler args** are captured under **Known issue #4**.
- 2026-05-08: Sub-phase **1.7** (**review write dual-shape**: optional `*appsubject.SubjectInput` on **`CreateReview` / `UpdateReview`** (HTTP passes **`nil`** until **1.9**); **`applySubject`** calls **`Subject.FindOrCreate`** then **`reviewFromSubject`** to set **`subject_id`** and mirror **display_name → subject_name**, category, and place fields for legacy read parity; **`app.NewServices`** shares one **`appsubject.Service`** for **Review** and **Subject**; `reviewFromSubject` carries a **TODO** to fold into an app-layer factory with **Known issue #4**) is **approved** on branch **`feature/subject-1.7-write-service-dual-shape`** (worktree **`.worktrees/subject-1.7-write-service-dual-shape`**). Base **1.8** from this branch after merge or continue in this worktree.
- 2026-05-08: Sub-phase **1.6** (**review domain + schema dual-shape**: optional `reviews.subject_id` FK to `subjects` with `ON DELETE SET NULL`, migration **`000004_reviews_subject_id`**, domain `Review.SubjectID()` / `Builder.SubjectID`, Postgres row/queries/repo, **`app/review` rebuild** preserves `subject_id` on update when the incoming review omits it) is **approved** on branch **`feature/subject-1.6-review-dual-shape`** (worktree **`.worktrees/subject-1.6-review-dual-shape`**). Sub-phase **1.7** builds on this line.
- 2026-05-08: Sub-phase **1.5** of the place/subject roadmap (**`internal/app/subject`** — `FindOrCreate`, `Get`, wiring via `app.Services` / `infra` `subjectRepo`) is **approved** on branch `feature/subject-1.5-app-service` (tip includes subject text normalization via domain only, not `app/sanitize`). Merge with prior subject branches or base **1.6** from that line as appropriate.
- 2026-05-06: CI integration tests use a GitHub Actions Postgres service plus `INTEGRATION_DATABASE_URL` (instead of `testcontainers-go`) to keep module/tooling portable in restricted environments; local runs can point the same env var at Compose Postgres.
- 2026-05-06: Total-repo coverage is not yet at the aspirational 100% gate from the kickstarting plan; CI currently runs `go test ./...` with a coverage summary. Raise thresholds as handler/service tests expand.
- 2026-05-06: Keep workstation/editor-local artifacts out of commits (`.cursor/`, local env overrides, and logs) and use `.gitmessage-template.txt` for consistent, review-friendly commit history.
- 2026-05-06: Keep handler methods focused on transport concerns (DTO decode/validate, DTO→app-command mapping, response mapping); **domain construction for writes belongs in `internal/app`**, not in HTTP factories—see Key Architectural Rule 2. Keep repository SQL centralized in `*_queries.go` files instead of inline strings.
- 2026-05-06: Domain immutability should be enforced at the type boundary (`Review` with private fields + getters, defensive copies for pointer/slice data) and app services should rebuild validated entities rather than mutating them in place.
- 2026-05-06: Repository and (when needed) application-service metrics use the decorator pattern in `internal/infra/` so domain and app stay free of Prometheus imports; wire decorators in `infra/services.go`.
- 2026-05-06: The Vite + React SPA lives under `web/` and is intentionally a separate Go module (`web/go.mod`) so `go test ./...` from the repo root does not descend into `web/node_modules` (some npm packages, e.g. `flatted`, ship `.go` files). Frontend tooling is wired through `make web-*` targets and tests run via `npm test` (Vitest + RTL).
- 2026-05-06: Frontend prefers the Vite dev proxy (`/auth`, `/api` → `VITE_API_PROXY_TARGET`) for local dev so the browser stays same-origin and avoids CORS misconfiguration; production builds set `VITE_API_BASE_URL` to the API origin and rely on `CORS_ALLOWED_ORIGINS` on the Go side. JWT lives in `localStorage` per plan; document the XSS trade-off in `web/README.md`.
- 2026-05-06: With `react-hook-form` + `zodResolver`, mixing `z.transform` and `superRefine` in the same schema confuses the form's input/output generic. Keep schema input and output identical (validate strings, coerce in `handleSubmit`) for the simplest typings; use `Controller` for non-input widgets like the half-step rating control.
- 2026-05-06: Frontend theming uses a single set of HSL CSS variables in `web/src/index.css` swapped via `class="dark"` on `<html>`. Light is the default; the in-app toggle (`web/src/theme/ThemeContext.tsx` + `ThemeToggle`) persists the choice to `localStorage` and is read by an inline script in `index.html` before React mounts to avoid a theme flash. When a token plays a role-flipped part across modes (e.g. accent = pale tint in light, near-white pop in dark), prefer full-opacity utilities (`bg-accent`) over alpha utilities (`bg-accent/20`) so badges/pills stay legible in both themes.
- 2026-05-06: `ReviewResponse` currently exposes `user_id` but not author `display_name`; review UIs that need author names should resolve them via cached `fetchUser(user_id)` queries (and pass known names down where already available, like the user profile page) to avoid duplicate requests.
- 2026-05-07: Documented local full-stack dev as `make docker-up` (Compose detached), `make run`, `make web-dev`, then http://localhost:5173; `make docker-up-fg` runs Compose in the foreground when you want logs in-terminal.
- 2026-05-07: Compose Postgres must mount a named volume on `/var/lib/postgresql/data`; without it, `docker compose down` removes the container and all cluster files live only on the ephemeral container filesystem.
- 2026-05-07: Frontend Google Maps integration uses `@vis.gl/react-google-maps` (Google-supported wrapper). The new `google.maps.places.PlaceAutocompleteElement` is mounted imperatively inside a `useEffect` to skip JSX intrinsic typing; selections call `place.fetchFields({ fields: ["displayName", "formattedAddress", "location", "types"] })` (kept minimal to control Places API cost). `AdvancedMarker` works without a Map ID but emits a console warning, so `VITE_GOOGLE_MAPS_MAP_ID` is optional but recommended. The picker degrades gracefully when `VITE_GOOGLE_MAPS_API_KEY` is unset (no map, free-form `place_name` only) so CI and contributors without a key keep working. `<APIProvider>` is hoisted to the create/edit pages via `MapsApiProvider` so the SDK loads at most once per session. To consume `google.maps.*` ambient types, add `"google.maps"` to `compilerOptions.types` in `web/tsconfig.app.json` (only `vitest/globals` and `@testing-library/jest-dom` were enabled by default).
- 2026-05-07: When iterating in this workspace, the Shell tool's `working_directory` is occasionally ignored and `npm install` runs from the project root, which creates a stray root `package.json` / `node_modules`. Always prefix npm commands with `cd web &&` (or use the `make web-*` targets) and double-check `pwd` before running install/build/test commands.
- 2026-05-07: Read-only `LocationView` on the review detail page is wrapped in `MapsApiProvider` (so the SDK loads on that route too) and uses `key={"<lat>,<lng>"}` on `<Map>` because `defaultCenter` is read once on mount — without the key, navigating between two reviews via `<Link>` keeps the old viewport even though the marker moves.
- 2026-05-07: `PlaceAutocompleteElement` fires `gmp-select` with **no `CustomEvent.detail`** in current Maps JS builds — resolve the shell via `event.placePrediction.toPlace()` (fallbacks: `detail.place`, `event.place`, `detail.placePrediction`), then `fetchFields`. The form picker pans with `useMap().panTo` after picks because `<Map defaultCenter>` is sticky after mount; map clicks/drags reverse-geocode via Geocoding API when enabled.
- 2026-05-07: Map picker resolves **`subject.display_name`** from `displayName` (fallback: formatted address). After sub-phase **1.13**, the REST API is **subject-only** (embedded `subject` on create/update; no flat legacy review fields).
- 2026-05-07: In this app's runtime, setting `PlaceAutocompleteElement.locationBias` regressed suggestions. Keep autocomplete relevance stable with `includedRegionCodes` (env: `VITE_GOOGLE_MAPS_BIAS_REGION_CODES`) and use `VITE_GOOGLE_MAPS_BIAS_LAT/LNG` for initial map centering; picker props stay override-ready for future browser geolocation.
- 2026-05-07: One branch per plan using gitflow (`feature/<plan-slug>`). Started this convention with `feature/google-maps-location-picker`. The Agent Workflow's first step is now "create/checkout the right feature branch" so we never accumulate work on `main`. **Subject roadmap:** use a **`.worktrees/<slug>/`** checkout (see **Phase boundary checklist** in `docs/plans/2026-05-08_place-review-grouping.md`), not the root clone on the feature branch.
- 2026-05-07: `bluemonday.StrictPolicy().Sanitize` strips tags but also HTML-escapes text (`&#39;`, `&amp;`); keep plain-text API/form values by unescaping after sanitization (`html.UnescapeString`) and decode legacy entity-encoded strings when hydrating frontend form defaults.
- 2026-05-08: If `git worktree add -b feature/foo base` fails because `feature/foo` already exists, attach a directory with `git worktree add .worktrees/foo feature/foo` (no `-b`) instead of deleting the branch blindly.

## Agent Workflow

After completing any task:
1. Make sure work is on the right branch — `feature/<plan-slug>` for plan work, `fix/<short-name>` or `chore/<short-name>` otherwise. For **[Place / review grouping (subjects)](docs/plans/2026-05-08_place-review-grouping.md)** sub-phases, that work must live in **`.worktrees/<matching-slug>/`**, not on the root checkout while it holds `main`. See **Branching** above.
2. Append lessons learned to the section above (if any new insight, gotcha, or decision was made)
3. Save the plan to `docs/plans/` if a new plan was created
4. Run `go test ./... -coverprofile=coverage.out` — fix failures before closing
5. Compare coverage against the previous baseline and ensure total coverage does not drop; if it drops, add/adjust tests until coverage is restored or improved
6. After tests and coverage checks pass, run a code review pass focused on regressions, security concerns, and missing tests
7. **Review [`README.md`](README.md) every time** — local setup, env vars, Compose, and Makefile targets drift quickly; update it in the same change set whenever behavior or developer workflow changes. Also check other docs as needed (e.g. `.env.example`, Swagger handler annotations + `make swag` / `docs/` when HTTP contracts or examples change).
8. Update this file if any architectural rule, convention, or tech stack entry changed

## Git Commit Message Template

Use `.gitmessage-template.txt` as the canonical commit message structure when creating commits in this repository.

## Updating This File

Update `AGENTS.md` when any of the following occur:
- **`README.md`** should stay accurate for local development and common commands; treat mismatches as bugs to fix alongside code changes.
- A new architectural decision is made (e.g. new layer, new pattern, new convention)
- A new technology or dependency is added to the stack
- A new coding convention or rule is established
- The project structure changes significantly
- A new plan is created (add reference under Plans section)
- A lesson is learned during implementation
- Known issues are added or resolved (update **Known issues**)
- Testing strategy changes

Keep this file concise and actionable. It should be a quick reference, not a full design document — link to `docs/plans/` for detailed plans.
