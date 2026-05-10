# Polymorphic Subject Domain + Review Grouping

## Goal
Reviews should attach to a **canonical, polymorphic Subject** (place, media, ... extensible) so that:
1. Multiple reviews for the same subject are recognized server-side (no heuristics).
2. The list page shows a "+N more reviews" indicator on cards that share a subject.
3. The review detail page shows **one** subject header (with one map for places, IMDB link for movies, etc.) and a paginated list of every review for that subject.

## Decisions (confirmed)
- Subject is a first-class aggregate; 1:N to Review.
- Storage: single `subjects` table with `type` + `provider` + `external_id` + `display_name` + `category` + `attributes JSONB` (Option A).
- Two types end-to-end now: **place** (Google Maps) and **media** (URL-based — IMDB/TMDB/Spotify/Wikipedia/anything; covers movies, TV series, episodes, shorts, documentaries, music, podcasts, etc.).
- **Two providers only**: `google_maps` (special-cased for `place`, identified by Google's `place.id`) and `uri` (universal — the canonicalized URL itself is the identity). Adding TMDB / Wikipedia / Spotify / OpenLibrary / etc. requires **no code changes**: they're all `uri` subjects. URL canonicalization (lowercase host/scheme, trim trailing slash, drop fragment, drop tracking params) handles "same URL, slightly different form" dedup.
- **`category` belongs to Subject**, not Review. Place categories are derived from Google `place.types` (e.g. `restaurant`, `bar`, `museum`); `uri`-based subjects have no derived category by default (user-typed or empty). `Review.category` is removed.
- **No `external_id` regex validation** — we don't process the value beyond storing it and substituting into a URL template, so a bespoke regex per provider is overhead with no upside. Validation is just non-empty + max length + sanitize. URL canonicalization is the only structural validation `uri` external_ids receive.
- One provider per Subject (`Subject 0..1 ExternalRef`). Same logical thing reachable by two URLs (e.g. IMDB and TMDB pages for The Matrix) becomes two Subjects; future admin "merge subjects" tool can reconcile.
- Existing reviews get auto-backfilled into Subjects via migration.
- One feature branch per sub-phase (per the Phased Execution Plan below); no single mega-branch.
- **TDD is mandatory.** Every sub-phase commits tests first (red), implementation second (green), optional refactor third — verifiable in the diff package presented for approval.

## Identity Rationale: why `(type, provider, external_id)`?
With only two providers (`google_maps` and `uri`), the key still needs all three columns:
- **Provider distinguishes Google Maps `place_id` from a generic URL.** A Google `place_id` like `ChIJN1t_tDeu` and a URL `https://maps.google.com/...` could in principle look similar; `provider` keeps them in distinct namespaces.
- **Type prevents accidental cross-type matches.** Even with `uri`, a hypothetical place URL and a media URL should never be considered the same Subject. `type` enforces that.
- **Same URL stored as two Subjects across types is impossible by design** — the registry rejects forbidden `(type, provider)` pairs (`(place, uri)` and `(media, google_maps)` are not allowed today).
- The unique key answers: "have we already stored this exact `(type, provider, external_id)` triple?" — which is the dedup question.

URL-based dedup correctness depends on **canonicalization** (lowercase scheme/host, trim trailing slash, drop fragment, drop tracking params, sort query params). Two reviewers pasting `https://www.imdb.com/title/tt0133093/?ref_=fn_al_tt_1` and `https://www.imdb.com/title/tt0133093` end up at the same canonical external_id → one Subject, two reviews. Canonicalization rules live in `internal/domain/subject/url_canonical.go` with table-driven tests.

## Provider Model: two providers, fixed registry
Provider is an enum-like type with **two values**: `google_maps` and `uri`. That's the entire provider catalog. New URL-based subject sources (TMDB, Wikipedia, Spotify, etc.) are all `uri` — they don't expand the catalog.

### Go enum idiom
Go has no native `enum` keyword. The idiomatic equivalent is a typed string with named constants and a validating constructor at the boundary:
```go
type Provider string

const (
    ProviderGoogleMaps Provider = "google_maps"
    ProviderURI        Provider = "uri"
)

func NewProvider(s string) (Provider, error) {
    switch Provider(s) {
    case ProviderGoogleMaps, ProviderURI:
        return Provider(s), nil
    }
    return "", &domain.ValidationError{Message: "unknown provider"}
}
```
This gives **compile-time** type safety (functions taking `Provider` reject raw strings) AND **runtime** validation at deserialization. Same idiom for `Type`. DTOs don't re-validate via `validate:"oneof=..."` — the domain constructor is the single validation seam.

### Backend registry (`internal/domain/subject/providers.go`)
```go
type ProviderRule struct {
    Provider    Provider
    URLTemplate string
}

var providerRegistry = map[Type][]ProviderRule{
    Place: {
        {Provider: ProviderGoogleMaps, URLTemplate: "https://www.google.com/maps/?api=1&query={lat},{lng}&query_place_id=%s"},
    },
    Media: {
        {Provider: ProviderURI, URLTemplate: "%s"},
    },
}
```
- Forbidden combos like `(place, uri)` and `(media, google_maps)` are rejected at `NewExternalRef(type, provider, externalID)` → 422.
- `external_id` validation is just: non-empty + max 256 chars + StripTags. **No regex per provider.** When the provider is `uri`, `external_id` is also passed through `CanonicalizeURL` for normalization.
- `URLTemplate` is the **only** place public URLs for a Subject are constructed. `Subject.ProviderURL()` renders it.

### What the frontend does (and doesn't do)
The frontend has **no provider registry**. Its responsibilities:
- **Place tab:** uses Google Maps SDK autocomplete to capture `place.id`, sends `external_ref = (google_maps, place.id)`.
- **Media tab:** plain URL input field. Sends `external_ref = (uri, raw_url)`. Backend canonicalizes.
- **Display URLs:** read from `subject.provider_url` in the response. Frontend never assembles URLs from `(provider, external_id)` itself.
- **Pretty labels for `uri` URLs:** small client-only host map (`web/src/lib/uriLabels.ts`) renders nicer link labels — `imdb.com` → "Open on IMDB", `themoviedb.org` → "Open on TMDB", `open.spotify.com` → "Open on Spotify", default fallback "Open URL". Adding a label = one frontend line. Adding a new URL source without a pretty label still works (default label).

### Who fills what
- `provider` + `external_id`: the frontend picker sets these. Place tab → google_maps + place.id; Media tab → uri + URL. Free-form (no autocomplete pick / no URL pasted) → both nil; Subject created without dedup.
- `type`: implied by which picker tab the user is on; never user-typed.
- `display_name`: filled from provider data when available (Google `displayName`); user can override before submit. **Only ever set at Subject creation** (first-writer-wins).
- `category`: Place tab derives from Google `place.types` via `categoryFromPlaceTypes`; Media tab leaves empty (no provider data to derive from). Only set at creation.
- `attributes`: per-type shape, filled by the picker (lat/lng/address for place; year for media).
- `provider_url`: derived on read by backend from `URLTemplate` + canonical `external_id`. Returned in `SubjectResponse.provider_url`; not stored.

### Adding a new "provider source" (TMDB, Spotify, Wikipedia, etc.)
- **Zero code changes.** It's a `uri` Subject. Paste the URL, done.
- Optional polish: add a one-line entry to `web/src/lib/uriLabels.ts` so the detail page's "Open URL" button reads "Open on TMDB" / "Open on Spotify" / etc. instead of generic "Open URL".

### Adding a new type (e.g. `book`)
- Backend: add `TypeBook` constant + `BookAttributes` value object + a `(book, uri)` registry entry. No migration.
- Frontend: add a Book tab + `<BookEditor>` component (URL input + ISBN attribute). No new provider plumbing.

## Subject Aggregate Rules: first-writer-wins
- A Subject is **created once** by the first review that resolves to it. Subsequent reviews of the same Subject (matched on `(type, provider, external_id)`) reuse the existing row **without** mutating any of its metadata (`display_name`, `category`, `attributes`).
- Repo enforces this with `INSERT ... ON CONFLICT DO NOTHING RETURNING *`; on empty return, the repo `SELECT`s the existing row. Two-statement upsert, first-writer-wins.
- Removes the "shared Subject metadata can be tampered with by any reviewer" risk class. UI doesn't need to hide override fields; the backend simply ignores any conflicting metadata in subsequent submissions.
- Future curation: a separate, authenticated `PATCH /api/v1/subjects/{id}` (deferred) can update Subject metadata under audit. Out of scope here.

## Domain Model

```mermaid
erDiagram
  USER ||--o{ REVIEW : authors
  SUBJECT ||--o{ REVIEW : "reviewed via"
  SUBJECT {
    uuid id PK
    string type
    string provider
    string external_id
    string display_name
    string category
    jsonb attributes
  }
  REVIEW {
    uuid id PK
    uuid user_id FK
    uuid subject_id FK
    float rating
    text comment
    jsonb metadata
  }
```

### `internal/domain/subject/`
- `Type` value object (`types.go`) — `place`, `media`. Go enum idiom: `type Type string` + named constants + `NewType(s)` validating constructor. Single validation layer.
- `Provider` value object (`types.go`) — `google_maps`, `uri`. Same idiom + `NewProvider(s)`.
- `Category` value object — sanitized string (`max=256`, optional/blank allowed). Subject-level taxonomy.
- `ExternalRef` value object — `(Provider, ExternalID)`. Optional (free-form subjects have none). `NewExternalRef(type Type, providerStr, externalID string)` validates the `(type, provider)` combo against the registry, applies `StripTags` to `external_id`, enforces non-empty + max 256 chars, and **canonicalizes** when `provider == uri`. No regex pattern per provider.
- `Attributes` interface (sealed sum) — per-type value object validated by its own constructor:
    - `PlaceAttributes` — `latitude`, `longitude` (range checks, present together), optional `address`. Reuses today's `review.NewLocation` semantics moved here.
    - `MediaAttributes` — optional `year`. URL is not stored as an attribute; it's the `external_id` for `uri` provider, and rendering is via `URLTemplate`.
- `url_canonical.go` — `CanonicalizeURL(raw string) (string, error)` lowercases scheme+host, trims trailing slash, drops fragment + tracking params (`utm_*`, `fbclid`, `gclid`, `ref_=*`), sorts remaining query params, rejects non-`http(s)`, rejects > 256 chars. Heavily table-driven tested.
- `providers.go` — `ProviderRule { Provider, URLTemplate }`. Registry maps `Type → []ProviderRule`. Today: `(place, google_maps)` and `(media, uri)` only. `NewExternalRef` and `Subject.ProviderURL()` both consult this registry — single source of truth.
- `Subject` aggregate (`entity.go`) — `id`, `type`, `displayName` (sanitized, max 512), `category` (sanitized, max 256, optional), `externalRef *ExternalRef` (**at most one**), `attributes Attributes`, timestamps.
- `Subject.ProviderURL() (string, bool)` — renders `URLTemplate` against the canonical `external_id`. For `uri` the template is identity (`%s`). For `google_maps` the template includes `{lat}`/`{lng}` placeholders that are substituted from `PlaceAttributes`.
- `subject.Repository` interface (CRUD-only, no orchestration):
    - `Upsert(ctx, *Subject) (*Subject, error)` — `INSERT ... ON CONFLICT DO NOTHING RETURNING *`, then on empty result `SELECT` by `(type, provider, external_id)`. **First-writer-wins**: existing Subject metadata is never overwritten. When `external_ref` is nil, plain `INSERT` (no dedup possible).
    - `FindByID(ctx, id) (*Subject, error)`
    - `FindByExternalRef(ctx, type Type, ref ExternalRef) (*Subject, error)`
    - `FindByIDs(ctx, ids []uuid.UUID) (map[uuid.UUID]*Subject, error)` — batch read for list-page hydration.
- Mock at [`internal/domain/subject/mock_repository.go`](internal/domain/subject/mock_repository.go) (per AGENTS.md).

### `internal/domain/review/` updates
- Replace `subjectName`, `category`, `latitude`, `longitude`, `placeName` with a single `subjectID uuid.UUID` (required). Category moves to Subject; everything else also moves to Subject.
- `Builder.SubjectID(id uuid.UUID)` replaces `Subject(name)`/`Category(...)`/`Location()`/`PlaceName()`. Renamed from `Subject(...)` to avoid ambiguity with the new aggregate.
- `review.Repository` adds:
    - `FindBySubjectID(ctx, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params PageParams)` — for "all reviews for this subject" pages, with optional exclusion of the current review on the detail page.
    - `CountBySubjectIDs(ctx, []uuid.UUID) (map[uuid.UUID]int64, error)` — for list-page badges.
- `ListParams` extends with optional `SubjectID *uuid.UUID` and `Category string` (now joins `subjects.category` server-side).

## Application Layer

### `internal/app/subject/service.go` (new)
- `FindOrCreate(ctx, SubjectInput) (*Subject, error)` — sanitizes `display_name` and `category`, builds the domain Subject (which validates type/provider/attributes), then calls `repo.Upsert`. App orchestrates; repo persists. First-writer-wins is enforced inside `Upsert` (see Subject Aggregate Rules).
- `Get(ctx, id) (*Subject, error)` — pure read.

### `internal/app/review/service.go` (write side, updated)
- `CreateReview` accepts `(userID, SubjectInput, rating, comment, metadata)`:
    1. Calls `subjectService.FindOrCreate` to resolve the Subject.
    2. Builds the Review with the resolved `subjectID` via the domain builder (sanitizing `comment`).
    3. Persists via `reviewRepo.Create`.
    4. Returns the created Review. (Hydration happens via the read service; see below.)
- `UpdateReview` follows the same pattern; can repoint to a different Subject.
- `DeleteReview` unchanged in spirit (ownership check, then delete).

### `internal/app/review/view.go` (new — read model / view-builder)
A dedicated read service that handles the multi-repo orchestration the HTTP layer should not. This is read-side CQRS-lite without the bus complexity.
- Type:
  ```go
  type ReviewView struct {
      Review              *review.Review
      Subject             *subject.Subject
      SubjectReviewsTotal int64
  }
  ```
- Service interface (`ViewService`):
    - `Get(ctx, reviewID) (ReviewView, error)`
    - `List(ctx, params review.ListParams) (domain.PagedResult[ReviewView], error)`
    - `ListByUser(ctx, userID, params) (domain.PagedResult[ReviewView], error)`
    - `ListBySubject(ctx, subjectID, excludeReviewID *uuid.UUID, params) (domain.PagedResult[ReviewView], error)`
- Composition inside each method:
    1. Call appropriate `reviewRepo.Find*` to get the page of reviews (with `subjects` joined for category filtering when needed).
    2. Collect `subject_id`s, call `subjectRepo.FindByIDs` for hydration.
    3. Call `reviewRepo.CountBySubjectIDs` for badge totals.
    4. Compose `ReviewView`s. Return.
- HTTP layer calls this service and maps `ReviewView` → DTO. **Zero multi-repo logic in handlers.**

## Infrastructure — Postgres

### Migration `000003_create_subjects.up.sql`
```sql
CREATE TABLE subjects (
    id UUID PRIMARY KEY,
    type VARCHAR(32) NOT NULL,
    provider VARCHAR(64),
    external_id VARCHAR(256),
    display_name VARCHAR(512) NOT NULL,
    category VARCHAR(256),
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX uniq_subjects_external
    ON subjects (type, provider, external_id)
    WHERE provider IS NOT NULL AND external_id IS NOT NULL;
CREATE INDEX idx_subjects_type ON subjects (type);
CREATE INDEX idx_subjects_category ON subjects (category) WHERE category IS NOT NULL;
```

### Migration `000004_reviews_subject_id.up.sql`
1. `ALTER TABLE reviews ADD COLUMN subject_id UUID REFERENCES subjects(id) ON DELETE RESTRICT;`
2. Auto-backfill in SQL (single CTE-based statement). For every existing review:
    - Insert a `type='place'` Subject with `display_name = COALESCE(NULLIF(place_name,''), subject_name)`, `category = reviews.category` (carry it from the review row so existing filters keep working), and `attributes = jsonb_build_object('latitude', latitude, 'longitude', longitude)` when coords exist, else `'{}'::jsonb`.
    - Set `reviews.subject_id` to the newly-created Subject.
3. `ALTER TABLE reviews ALTER COLUMN subject_id SET NOT NULL;`
4. `ALTER TABLE reviews DROP COLUMN subject_name, DROP COLUMN category, DROP COLUMN latitude, DROP COLUMN longitude, DROP COLUMN place_name;` plus `DROP INDEX idx_reviews_lat_lng;` and `DROP INDEX idx_reviews_category;`
5. `CREATE INDEX idx_reviews_subject_id ON reviews (subject_id);`

`down` migration: re-create the dropped columns and copy back from `subjects.{display_name,category,attributes}` (best-effort) so dev recovery is possible.

### `internal/infra/storage/postgres/`
- New [`subject_repository.go`](internal/infra/storage/postgres/subject_repository.go) + [`subject_queries.go`](internal/infra/storage/postgres/subject_queries.go):
    - `Upsert`: when `external_ref` is present, runs `INSERT ... ON CONFLICT (type, provider, external_id) WHERE provider IS NOT NULL AND external_id IS NOT NULL DO NOTHING RETURNING *`; if no row is returned, runs `SELECT * FROM subjects WHERE (type, provider, external_id) = ($1,$2,$3)` to fetch the canonical existing row. **First-writer-wins** — existing `display_name`, `category`, `attributes` are never overwritten. When `external_ref` is nil, plain `INSERT` (no dedup).
    - `FindByID`, `FindByExternalRef`, `FindByIDs (id = ANY($1))` — straightforward reads.
    - `attributes JSONB` scanned as `[]byte`, unmarshaled by repository code into the right `Attributes` value object via a per-type unmarshaler registry (mirror of the domain registry, lives in postgres package).
- New [`metrics_subject_repository.go`](internal/infra/storage/postgres/metrics_subject_repository.go) decorator (template: existing `metrics_review_repository.go`).
- Update [`review_repository.go`](internal/infra/storage/postgres/review_repository.go) + [`review_queries.go`](internal/infra/storage/postgres/review_queries.go):
    - Drop legacy columns from all SQL constants, add `subject_id`.
    - Add `FindBySubjectID` (with optional `exclude_review_id`) and `CountBySubjectIDs (subject_id = ANY($1) GROUP BY subject_id)`.
    - `?category=` filter SQL is updated to `JOIN subjects ON reviews.subject_id = subjects.id WHERE subjects.category = $1` — same filter semantics, source column changed.
- `infra/services.go` wires `MetricsSubjectRepository(NewSubjectRepository(pool), dbm)` and passes it (plus the existing review repo) into `app.NewServices`. The new `ViewService` is wired here too with both repos injected.

## Infrastructure — HTTP

### DTOs (`internal/infra/http/dto/`)
- `SubjectInput` (request side):
  ```json
  {
    "type": "place",
    "external_ref": {"provider": "google_maps", "external_id": "ChIJ..."},
    "display_name": "Mama Roux",
    "category": "restaurant",
    "attributes": {"latitude": 37.98, "longitude": 23.72, "address": "Athens"}
  }
  ```
  ```json
  {
    "type": "media",
    "external_ref": {"provider": "uri", "external_id": "https://www.imdb.com/title/tt0133093"},
    "display_name": "The Matrix",
    "category": "",
    "attributes": {"year": 1999}
  }
  ```
  Note: for `uri` provider, `external_id` IS the canonicalized URL — `provider_url` on the response is the same value (identity template). Pretty link labels (e.g. "Open on IMDB") are a frontend concern, derived from URL host.
- `SubjectResponse`: `id`, `type`, `display_name`, `category`, `external_ref`, `attributes`, `provider_url` (derived; nullable when no external_ref or no template), timestamps.
- `CreateReviewRequest` / `UpdateReviewRequest`: drop `subject_name`, `category`, `latitude`, `longitude`, `place_name`; add `subject SubjectInput`. Keep `rating`, `comment`, `metadata`. DTO-level validation only checks shape (required strings, sane number ranges); type/provider validation lives in domain (single layer).
- `ReviewResponse`: drop legacy fields (incl. `category`); add `subject SubjectResponse` and `subject_reviews_total int`.

### Handlers (`internal/infra/http/`) — thin
- `POST /api/v1/reviews`:
    1. Decode + DTO-shape validate.
    2. `subjectFactory.FromInput(req.Subject) -> *domain/subject.Subject` — domain validation here (type, external_ref, attributes).
    3. Call `subjectService.FindOrCreate(...)` to get the canonical Subject id.
    4. `reviewFactory.FromCreateRequest(userID, subjectID, req)` — builds the Review (no Subject orchestration in here).
    5. Call `reviewService.CreateReview(...)`.
    6. Hydrate via `viewService.Get(reviewID)` to return the embedded Subject + total.
- `PUT /api/v1/reviews/{id}`: same shape as POST; can repoint to a different Subject.
- `GET /api/v1/reviews?subject_id=<uuid>&exclude_review_id=<uuid>&category=<string>&page=...` — calls `viewService.List` (or `ListBySubject` when `subject_id` is set). The `category` filter now joins `subjects.category` server-side, transparent to clients.
- `GET /api/v1/users/{id}/reviews` — calls `viewService.ListByUser`.
- `GET /api/v1/reviews/{id}` — calls `viewService.Get` (returns review with embedded subject + total).
- **Deferred:** `GET /api/v1/subjects/{id}` — no current screen needs it (subject is always embedded in review responses, and "all reviews for this subject" comes via `?subject_id=`). Add when a use case appears.
- Validation:
    - `validate` tags catch shape/type/range errors → 400.
    - Domain constructors (`NewType`, `NewExternalRef`, `New*Attributes`, `NewSubject`) enforce business invariants → 422.
    - Two factories with single responsibilities live in `internal/infra/http/`: `subjectFactory` (DTO → domain Subject) and `reviewFactory` (DTO + subjectID → domain Review). Handlers stay thin.

## Frontend — `web/`

### Types + queries (`web/src/types/api.ts`, `web/src/lib/queries.ts`)
- New `Subject`, `SubjectInput`, `PlaceAttributes`, `MovieAttributes`, `ExternalRef`.
- `ReviewResponse.subject` replaces inline fields; new `subject_reviews_total`.
- `fetchReviews({ subject_id?, exclude_review_id?, ... })`.
- `fetchSubject(id)`.

### Form
- New `SubjectPicker` component shipped as a single tabbed component: `<TypeChooser>` (tabs) and per-type editors (`<PlaceEditor>` / `<MediaEditor>`). The wrapper is type-agnostic; only the inner editor varies. There is no provider chooser — provider is implied by the editor.
    - **Place** tab (`<PlaceEditor>`): existing [`LocationPicker.tsx`](web/src/components/LocationPicker.tsx), extended to capture Google `place_id` and surface it as `external_ref` (`provider="google_maps"`, `external_id=<place.id>`). The existing `categoryFromPlaceTypes` derivation now feeds `subject.category` (not the review). Map clicks/drags create a Place Subject with no `external_ref` (degraded dedup) and no derived category.
    - **Media** tab (`<MediaEditor>`): simple form with **URL** (any URL — IMDB, TMDB, Spotify, Wikipedia, etc.), **Title** (display name), optional **Year**. The URL is sent as-is; backend canonicalizes it and stores it as `external_ref` (`provider="uri"`, `external_id=<canonical URL>`). Falls back to free-form (no `external_ref`) when the URL is empty.
- The picker emits a single `SubjectInput`; the per-review `category` field is removed from the form (it's a Subject concern now and is derived).
- The frontend never builds public URLs to providers. Display URLs come from `subject.provider_url` in the response — for `uri` subjects this is identical to `external_id`, for `place + google_maps` it's the rendered Google Maps deep-link. Pretty link labels (`web/src/lib/uriLabels.ts`) only style the link text; they never change the URL.
- [`ReviewForm.tsx`](web/src/components/ReviewForm.tsx) replaces `subject_name` + `place_name` + lat/lng + `category` with `<SubjectPicker>`. Known issue #4 (subject_name vs place_name confusion) goes away with this.
- **First-writer-wins UX:** when the resolved Subject already exists, the picker may show "✓ Existing Subject — your review will be added to N existing reviews" before submission, derived from a lightweight pre-flight `GET /api/v1/reviews?subject_id=...&per_page=1` (using the existing endpoint; no new endpoint needed). Optional polish — can defer.

### List page ([`ReviewCard.tsx`](web/src/components/ReviewCard.tsx))
- Title becomes `subject.display_name`.
- Category badge sources from `subject.category` (was `review.category`); icon varies by `subject.type` (`MapPin` for place, `Film` for media).
- "+N also reviewed this" pill when `subject_reviews_total > 1`. Clicking it links to `/reviews?subject_id=<id>`.
- The category filter input on [`ReviewsListPage.tsx`](web/src/routes/ReviewsListPage.tsx) keeps working unchanged from the user's perspective; the URL/API still uses `?category=`, but server-side it now filters `subjects.category`.

### Detail page ([`ReviewDetailPage.tsx`](web/src/routes/ReviewDetailPage.tsx))
- One subject header card at the top (single map for `place`, URL link card for `media` — link label resolved from `prettyLabelForUrl(subject.provider_url)`, so an IMDB URL renders as "Open on IMDB", a TMDB URL as "Open on TMDB", others as "Open URL").
- Below: "All reviews for this {place|media}" section using `fetchReviews({ subject_id, exclude_review_id })` with pagination.

```mermaid
flowchart LR
  client[Web Client] --> reviewReq["POST /api/v1/reviews with SubjectInput"]
  reviewReq --> reviewHandler[Review Handler]
  reviewHandler --> subjectSvc[subject.Service.FindOrCreate]
  subjectSvc --> subjectRepo["subject.Repo upsert ON CONFLICT type+provider+external_id"]
  subjectRepo --> subjectsTbl[(subjects)]
  reviewHandler --> reviewSvc[review.Service.CreateReview]
  reviewSvc --> reviewRepo[review.Repo.Create]
  reviewRepo --> reviewsTbl[(reviews.subject_id)]
```

## Tests

Backend (table-driven, testify):
- `domain/subject`: `Type`/`Provider` constructors (rejection of unknown strings), `ExternalRef` (forbidden `(type, provider)` combos rejected; `uri` external_id canonicalized; non-`uri` external_id sanitized only), `PlaceAttributes`, `MediaAttributes`, `Category`, `Subject` builder happy/error paths (lat/lng range, missing display name).
- `domain/subject/url_canonical`: extensive table-driven tests — trailing slash, mixed case, fragment stripping, tracking-param removal, query-param sort, IDN/Unicode, length cap, scheme rejection, malformed URLs.
- `domain/review`: builder rejects missing `subject_id`; legacy fields removed (compile-time guarantee + tests covering removal).
- `app/subject.Service.FindOrCreate`: dedupes on external_ref (first-writer-wins via repo `Upsert`); sanitizes `display_name` and `category`; tolerates absent ref.
- `app/review.Service.CreateReview`: integrates subject service; update repoints subject when subject input changes; `?category=` filter joins subjects.
- `infra/http`: DTO decode/validate for place and media inputs; list with `subject_id`/`exclude_review_id`/`category`; response includes `subject` + `subject_reviews_total`.
- `infra/storage/postgres` (testcontainers / GH Actions Postgres service): `Upsert` race semantics (first-writer-wins), `FindBySubjectID` + `CountBySubjectIDs`. Dedicated migration test seeds pre-`000004` rows and asserts post-migration shape including category carry-over.
- Metrics decorators record duration/errors for subject + review repos.

Frontend (Vitest + RTL):
- `SubjectPicker`: switches Place ↔ Media; emits correct `SubjectInput` (incl. derived category for place); Media tab sends the raw URL (canonicalization is server-side; no client regex parser).
- `LocationPicker`: includes `place_id` in selection when picked; absent when bare map click; emits derived category in the selection (place_types → category).
- `ReviewForm`: new payload shape; submit and edit roundtrips; legacy `category` input removed.
- `ReviewCard`: badge rendering when `subject_reviews_total > 1`; per-type icon; subject category badge.
- `ReviewDetailPage`: single map for place subjects; URL link card with `prettyLabelForUrl` for media; "All reviews for this place/media" list excludes current review and paginates.
- `uriLabels`: host-aware pretty labels with default fallback.

## Docs
- [`README.md`](README.md): mention Subject domain, new payload shape, category lives on Subject, no env var changes.
- [`web/README.md`](web/README.md): document the Subject picker tabs (Place uses Maps autocomplete; Media accepts any URL — IMDB, TMDB, Spotify, Wikipedia, etc. — with backend canonicalization); confirm graceful degradation when `VITE_GOOGLE_MAPS_API_KEY` is unset (only place picker is degraded; media tab fully functional).
- [`docs/database_model.md`](../database_model.md): keep **Current schema** in sync with committed `migrations/`; keep **Target schema** (subjects + `reviews.subject_id`) aligned with this plan until migrations merge, then collapse into a single current-state section.
- [`docs/user_flows.md`](../user_flows.md): keep **Create review** / browse bullets aligned with the **subject-only** API (after sub-phase **1.13**).
- [`AGENTS.md`](../AGENTS.md):
    - Architecture: add Subject as a sibling aggregate to Review; document the `(type, provider, external_id)` upsert pattern, the `media` umbrella type, the provider registry, and per-type attribute value objects.
    - Known issues: remove #4 (subject_name vs place_name) and #5 (no place_id stored).
    - Plans: link to this plan.
    - Lessons learned (after execution): JSONB attribute polymorphism, per-type validators, provider registry as the contract for extensibility, backfill mechanics.

### Documentation maintenance

These files drift quickly from code if not updated in the **same PR** as schema or flow changes:

| Deliverable | When to update |
|---------------|----------------|
| [`docs/database_model.md`](../database_model.md) | Any new/changed migration; merge of **1.4** (subjects table), **1.6** (`subject_id` column), **1.13** (drop legacy review columns). After **1.13**, remove the split “Current vs Target” narrative and document only what `migrations/` on `main` actually ship. |
| [`docs/user_flows.md`](../user_flows.md) | HTTP contract or UX change for signup/login/reviews; **1.9** (dual-shape API), **1.12** (list/detail subject UX), **1.13** (subject-only body). |

Optional: add a one-line “Docs: updated database_model + user_flows” to the PR template or commit checklist for any sub-phase that touches migrations, DTOs, or review/subject handlers.

## Risks & Mitigations
- **Backfill correctness:** dedicated migration test seeds the legacy schema (with mixed coords/no-coords/categories) and asserts the post-migration shape including category carry-over; `down` migration reverses the column drop best-effort. Run on dev/Compose first. **All legacy reviews become `type=place` Subjects** regardless of original semantics — acceptable given pre-prod scale; users can re-create as `media` later. Place is fine as a "named-thing-with-optional-coords" bucket.
- **Unknown subject types in DB:** repository surfaces them as 500 (server data corruption) instead of silently coercing.
- **Free-form subjects can't dedup:** explicitly accepted. Place subjects without a Google `place_id` (bare map click) won't merge with another. We can add a "consolidate subjects" admin action later.
- **URL canonicalization edge cases:** the canonicalizer is the dedup contract. If we tweak its rules later (e.g. add a new tracking-param to strip), reviews created before the change won't dedup against reviews created after, until/unless we re-canonicalize stored values. Mitigation: comprehensive table-driven tests up front, conservative initial ruleset (when in doubt, keep the param), document any future canonicalization change as a data migration concern.
- **First-writer-wins is permanent:** once a Subject exists, no review submission updates its `display_name`/`category`/`attributes`. If the first writer typed a typo (`"Mama Roox"`), it stays until a future authenticated `PATCH /api/v1/subjects/{id}` admin path is shipped. Acceptable trade-off — eliminates an entire tampering risk class. Future curation is additive, not blocking.
- **Same logical thing across two URLs:** "The Matrix" reachable via `imdb.com/title/tt0133093` AND `themoviedb.org/movie/603` becomes two Subjects (different canonical external_ids). Documented and accepted; future "merge subjects" admin tool reconciles.
- **No backend registry endpoint needed:** the registry has 2 entries and is stable. If we ever introduce per-host pretty labels or per-host attribute hints from the backend, expose them via `GET /api/v1/subject-providers` then.

## Design Visualization

### Domain class diagram

```mermaid
classDiagram
  class Subject {
    +UUID id
    +Type type
    +String displayName
    +Category category
    +ExternalRef externalRef
    +Attributes attributes
    +Time createdAt
    +Time updatedAt
  }
  class Type {
    <<enumeration>>
    place
    media
  }
  class Provider {
    <<enumeration>>
    google_maps
    uri
  }
  class ExternalRef {
    +Provider provider
    +String externalId
  }
  class Category {
    +String value
  }
  class Attributes {
    <<interface>>
  }
  class PlaceAttributes {
    +Float latitude
    +Float longitude
    +String address
  }
  class MediaAttributes {
    +Int year
  }
  class Review {
    +UUID id
    +UUID userId
    +UUID subjectId
    +Rating rating
    +String comment
    +JSON metadata
    +Time createdAt
    +Time updatedAt
  }
  class User {
    +UUID id
    +String username
    +String email
    +String displayName
  }
  Subject --> Type
  Subject --> Category
  Subject --> ExternalRef : "0..1 nullable"
  Subject --> Attributes
  ExternalRef --> Provider
  Attributes <|.. PlaceAttributes
  Attributes <|.. MediaAttributes
  Review --> Subject : "subjectId required"
  Review --> User : "userId required"
```

### Aggregate boundaries

```mermaid
flowchart TB
  subgraph subjectAgg [Subject Aggregate]
    subjectRoot["Subject root id, type, displayName, category"]
    extRef["ExternalRef provider, externalId"]
    placeAttrs["PlaceAttributes lat, lng, address"]
    mediaAttrs["MediaAttributes year"]
    subjectRoot --- extRef
    subjectRoot --- placeAttrs
    subjectRoot --- mediaAttrs
  end
  subgraph reviewAgg [Review Aggregate]
    reviewRoot["Review root rating, comment, metadata"]
  end
  subgraph userAgg [User Aggregate]
    userRoot["User root credentials, profile"]
  end
  reviewRoot -->|"refs subjectId"| subjectRoot
  reviewRoot -->|"refs userId"| userRoot
```

### End-to-end create-review sequence

```mermaid
sequenceDiagram
  actor U as User
  participant Form as ReviewForm
  participant Picker as SubjectPicker
  participant API as POST /api/v1/reviews
  participant RH as Review Handler
  participant SS as subject.Service
  participant SR as Subject Repo
  participant RS as review.Service
  participant RR as Review Repo
  participant DB as Postgres

  U->>Form: Click New Review
  Form->>Picker: Render Subject Picker
  U->>Picker: Choose tab Place or Media
  alt Place tab
    U->>Picker: Search and select from autocomplete
    Picker->>Picker: Build SubjectInput type place provider google_maps external_id place.id attrs lat lng address category from place.types
  else Media tab
    U->>Picker: Paste any URL plus title plus optional year
    Picker->>Picker: Build SubjectInput type media provider uri external_id raw URL attrs year category empty
  end
  U->>Form: Fill rating and comment then submit
  Form->>API: POST review with embedded subject input
  API->>RH: validate body
  RH->>SS: FindOrCreate subject input
  SS->>SS: canonicalize uri external_id if uri provider
  SS->>SR: Upsert ON CONFLICT type provider external_id DO NOTHING then SELECT
  SR->>DB: INSERT or SELECT
  DB-->>SR: subject row
  SR-->>SS: Subject
  SS-->>RH: Subject id
  RH->>RS: CreateReview userId subjectId rating comment
  RS->>RR: insert review with subject_id
  RR->>DB: INSERT
  DB-->>RR: ok
  RR-->>RS: Review
  RS-->>RH: Review
  RH->>RH: enrich with subject and total count
  RH-->>Form: 201 Created with embedded subject
```

### UI flow narrative

- **Type selection:** tabs at the top of the SubjectPicker (`Place | Media`). Tab choice sets `subject.type`. Adding a new type later = new tab; everything else stays.
- **Provider selection:** implicit when a type has only one provider (today both do). The picker shows it as a passive label. As soon as a type gains a 2nd provider, the picker auto-renders a segmented control between the registered providers.
- **Free-form path:** allowed everywhere — Place via map click without picking a suggestion, Media via leaving the URL blank. Subject is created without `external_ref` and won't dedup (accepted trade-off).

### Mockup — Subject Picker, Place tab

```text
+---------------------------------------------------------------+
|  New review                                                   |
+---------------------------------------------------------------+
|  WHAT ARE YOU REVIEWING?                                      |
|  +-----------+  +-----------+                                 |
|  | * Place   |  |   Media   |                                 |
|  +-----------+  +-----------+                                 |
|                                                               |
|  +---------------------------------------------------------+  |
|  | Search a place, shop, or address...                  Q  |  |
|  +---------------------------------------------------------+  |
|  +---------------------------------------------------------+  |
|  |              [ Map - draggable pin ]                    |  |
|  |                          *                              |  |
|  +---------------------------------------------------------+  |
|                                                               |
|  Picked: Mama Roux                          [open in maps ↗]  |
|  Athens, Greece                                               |
|  Auto-detected category: restaurant                           |
|  Provider: google_maps    place_id: ChIJN1t_tDeu...           |
|                                                               |
|  Display name (override)                                      |
|  +---------------------------------------------------------+  |
|  | Mama Roux                                               |  |
|  +---------------------------------------------------------+  |
|                                                               |
|  YOUR REVIEW                                                  |
|  Rating: * * * *      (4.0/5)                                 |
|  Comment:                                                     |
|  +---------------------------------------------------------+  |
|  | Great brunch spot...                                    |  |
|  +---------------------------------------------------------+  |
|                                              [Cancel] [Submit]|
+---------------------------------------------------------------+
```

### Mockup — Subject Picker, Media tab

```text
+---------------------------------------------------------------+
|  New review                                                   |
+---------------------------------------------------------------+
|  WHAT ARE YOU REVIEWING?                                      |
|  +-----------+  +-----------+                                 |
|  |   Place   |  | * Media   |                                 |
|  +-----------+  +-----------+                                 |
|                                                               |
|  URL (IMDB, TMDB, Spotify, Wikipedia, anywhere)               |
|  +---------------------------------------------------------+  |
|  | https://www.imdb.com/title/tt0133093/                   |  |
|  +---------------------------------------------------------+  |
|  > Recognized as imdb.com (will link as 'Open on IMDB')       |
|                                                               |
|  Title (display name)                                         |
|  +---------------------------------------------------------+  |
|  | The Matrix                                              |  |
|  +---------------------------------------------------------+  |
|                                                               |
|  Year (optional)                                              |
|  +-------+                                                    |
|  | 1999  |                                                    |
|  +-------+                                                    |
|                                                               |
|  YOUR REVIEW                                                  |
|  Rating: * * * * *    (5.0/5)                                 |
|  Comment:                                                     |
|  +---------------------------------------------------------+  |
|  | A cyberpunk classic...                                  |  |
|  +---------------------------------------------------------+  |
|                                              [Cancel] [Submit]|
+---------------------------------------------------------------+
```

### Mockup — Review list with "+N more" indicator

```text
+---------------------------------------------------------------+
| All reviews                                  [+ New review]   |
| Filter by category: [restaurant      ] [Apply] [Clear]        |
+---------------------------------------------------------------+

+-------------------------------+ +-------------------------------+
| Mama Roux             4 stars | | The Matrix            5 stars|
| [restaurant] [pin place]      | | [sci-fi] [film media]         |
| +2 more reviews here          | | +5 more reviews here          |
| "Great brunch spot..."        | | "A cyberpunk classic..."      |
| jane.doe              May 7   | | bob                   May 6   |
+-------------------------------+ +-------------------------------+

+-------------------------------+ +-------------------------------+
| Mama Roux             3 stars | | The Matrix            5 stars|
| [restaurant] [pin place]      | | [sci-fi] [film media]         |
| +2 more reviews here          | | +5 more reviews here          |
| "Coffee was meh..."           | | "Holds up two decades later"  |
| alex                  May 5   | | sam                   May 4   |
+-------------------------------+ +-------------------------------+
```

### Mockup — Review detail page

```text
< Back to reviews

+---------------------------------------------------------------+
| THIS REVIEW                                                   |
+---------------------------------------------------------------+
| [restaurant] [pin place]                                      |
| Mama Roux                                  4 stars (4.0/5)    |
| jane.doe • Posted May 7, 2026                                 |
| Great brunch spot, the avocado toast was excellent...         |
+---------------------------------------------------------------+

+---------------------------------------------------------------+
| ABOUT THIS PLACE                                              |
+---------------------------------------------------------------+
| Mama Roux                                                     |
| Athens, Greece                   [open in google maps]        |
| Provider: google_maps                                         |
|                                                               |
| [ Single map - subject location, read-only ]                  |
+---------------------------------------------------------------+

+---------------------------------------------------------------+
| ALL REVIEWS FOR THIS PLACE  (3 total)                         |
+---------------------------------------------------------------+
| 4 stars  jane.doe      May 7    "Great brunch spot..."        |
| 3 stars  alex          May 5    "Coffee was meh..."           |
| 5 stars  bob           May 3    "Best in town"                |
|                                            < Page 1 of 1 >    |
+---------------------------------------------------------------+
```

For `type=media`, the middle panel becomes "ABOUT THIS MEDIA" with an IMDB link card (poster deferred) instead of a map. Bottom list is identical.

### Where every detail is stored and shown

| UI Field | Tab | Domain (Subject) | DTO (`SubjectInput`) | DB column / JSONB key | Shown on screen |
|---|---|---|---|---|---|
| Picked place from autocomplete | Place | `externalRef.provider="google_maps"`, `externalRef.externalId=place.id` | `external_ref.{provider, external_id}` | `subjects.provider`, `subjects.external_id` | "Provider: google_maps · place_id: ..." in detail |
| Place display name | Place | `displayName` | `display_name` | `subjects.display_name` | Card title, detail header |
| Place coordinates | Place | `attributes.latitude`, `.longitude` | `attributes.{latitude, longitude}` | `subjects.attributes->>'latitude' / ->>'longitude'` | Single map on detail page |
| Place address | Place | `attributes.address` | `attributes.address` | `subjects.attributes->>'address'` | Detail subtitle |
| Place category (auto from `place.types`) | Place | `category` | `category` | `subjects.category` | Card badge, detail badge, list filter |
| URL (any: IMDB/TMDB/Spotify/Wikipedia/...) | Media | `externalRef = (uri, canonicalURL)` | `external_ref.{provider, external_id}` (provider always `uri`) | `subjects.provider='uri'`, `subjects.external_id` (canonical URL) | Detail header "Open URL" / "Open on IMDB" / etc. via host pretty-label map |
| Title | Media | `displayName` | `display_name` | `subjects.display_name` | Card title, detail header |
| Year | Media | `attributes.year` | `attributes.year` | `subjects.attributes->>'year'` | Detail subtitle |
| Rating, Comment | both | (Review fields) | `rating`, `comment` | `reviews.rating`, `reviews.comment` | Both screens |
| Multi-review badge "+N more" | both | computed | response `subject_reviews_total` | `COUNT(*) GROUP BY subject_id` | Card pill, detail "X total" |

### Adding a new "URL source" (TMDB / Spotify / Wikipedia / ...) — concrete walkthrough

**Backend changes:** **none**. Any URL is a `uri` Subject. The registry already has `(media, uri)`. `Subject.FindOrCreate` deduplicates on the canonical URL. Done.

**Frontend changes:** at most one line in `web/src/lib/uriLabels.ts` for a polished link label:
```ts
export const URI_PRETTY_LABELS: Record<string, string> = {
  "imdb.com": "Open on IMDB",
  "themoviedb.org": "Open on TMDB",
  "open.spotify.com": "Open on Spotify",
  "wikipedia.org": "Open on Wikipedia",
  // adding TMDB or any other source = one entry here, optional
};
```
Without this entry the link still works — it just renders as "Open URL". So technically zero frontend changes are required; the entry is polish.

**Tests:** add a `uriLabels` test case for the new host. URL canonicalization tests already cover the new URL implicitly (no host-specific code).

**Database / Migrations:** nothing changes.

**Documentation:** an `AGENTS.md` `lessons learned` entry if anything noteworthy came up; otherwise no docs change.

### Adding a new Subject type (e.g. `book`) — concrete walkthrough

Backend: `TypeBook` constant + `BookAttributes` value object (`isbn`, optional `subtitle`) + `(book, uri)` registry entry. No migration.

Frontend: a Book tab + `<BookEditor>` (URL input + ISBN field).

Provider mechanic is reused — a book is just another `uri` Subject.

## Phased Execution Plan

### Approval Protocol (applies to every sub-phase)

For every sub-phase, the loop is:
1. **Implementation** — agent works on a dedicated sub-phase branch (`feature/subject-<id>-<slug>`) off the latest `main`. Local commits are made; nothing is pushed until approval.
2. **TDD Red-Green-Refactor (mandatory).** Each sub-phase produces at least two commits in this order:
    - **Red:** failing tests for the new behavior. Test output captured (the user sees "this expected to fail").
    - **Green:** implementation that turns the red commit green. Full test suite passes.
    - **Refactor (optional):** code cleanup with tests still green.
      The diff package shown for approval contains test output for each commit so the user can verify red→green progression.
3. **Show diff package** — agent presents:
    - Branch name + commit messages.
    - List of changed files (added / modified / deleted) per commit.
    - Key diffs (signatures, public API, migration SQL, dual-shape shims).
    - Test output for the red commit (failing) and the green commit (`go test ./...` and/or `npm test`).
    - Coverage delta vs. baseline.
    - For frontend sub-phases: `npm run build` succeeds.
    - Smoke check: confirmation that `make docker-up && make run` against the new code keeps existing reviews list/detail flow green (each sub-phase preserves backwards-compat).
    - Backwards-compat statement: precisely which shims this sub-phase adds/maintains, and which the cleanup PR (1.13) will remove.
4. **Explicit sign-off gate** — user types one of:
    - `approve <subphase-id>` — agent pushes branch and opens PR to `main`.
    - `revise: <feedback>` — agent iterates locally without pushing.
    - `abort <subphase-id>` — agent discards the branch (no push), restores worktree to `main`.
5. **Post-merge rollback hook** — if a sub-phase is found broken after merging to `main`, rollback is `git revert <merge-commit>` on a `fix/revert-<subphase-id>` branch with its own approval gate. Every sub-phase is backwards-compatible, so reverts never strand data — except 1.13, which drops legacy columns and requires a DB snapshot for rollback.
6. **Coverage rule** — total `go test` + `npm test` coverage MUST NOT drop. If a sub-phase would lower coverage, agent adds tests until parity is restored before requesting approval.

### Backwards-Compatibility Strategy

`main` stays releasable throughout Phase 1. Each sub-phase ships with shims that preserve the legacy contract until the final cleanup PR (1.13). Concretely:

- **Database:** migration `000004` adds `reviews.subject_id` as **nullable** with FK; legacy `subject_name`/`category`/`latitude`/`longitude`/`place_name` columns stay until `000005` (in 1.13). New rows get a Subject created on insert; legacy rows are bulk-backfilled in 1.13.
- **Domain `review.Review`:** carries both `subjectID *uuid.UUID` AND legacy fields during transition. Builder accepts either. Cross-validator: if `subjectID` is set, legacy fields are ignored on write but still readable; if `subjectID` is nil, legacy path is used. Removed in 1.13.
- **Repository:** writes both new column and legacy columns from the same Review when `subjectID` is set (mirroring data into legacy columns by reading the resolved Subject). Reads both. Removed in 1.13.
- **DTOs:** `CreateReviewRequest`/`UpdateReviewRequest` accept either `{subject: SubjectInput, ...}` (new) or the existing legacy fields. Server validates exactly one shape is present. `ReviewResponse` always populates **both** legacy fields and the new `subject`/`subject_reviews_total` when a Subject exists, so old clients don't break. Legacy fields removed in 1.13.
- **Frontend types:** `ReviewResponse` makes legacy fields optional and adds the new `subject` field. Components prefer `subject` when present, fall back to legacy. Removed in 1.13.

The cleanup sub-phase (1.13) is intentionally the largest single PR; everything before it is small and reviewable.

### Branch Naming

Phase 1 (13 sub-phases):
- `feature/subject-1.1-type`
- `feature/subject-1.2-building-blocks`
- `feature/subject-1.3-aggregate`
- `feature/subject-1.4-persistence`
- `feature/subject-1.5-app-service`
- `feature/subject-1.6-review-dual-shape`
- `feature/subject-1.7-write-service-dual-shape`
- `feature/subject-1.8-view-service`
- `feature/subject-1.9-http-dual-shape`
- `feature/subject-1.10-fe-types-dual-shape`
- `feature/subject-1.11-fe-subject-picker`
- `feature/subject-1.12-fe-list-detail`
- `feature/subject-1.13-cleanup` (Phase 1 closeout — drops shims)

Phase 2 (4 sub-phases):
- `feature/subject-2.1-domain-media`
- `feature/subject-2.2-fe-media-editor`
- `feature/subject-2.3-fe-media-presentation`
- `feature/subject-2.4-media-cleanup`

Each is opened against `main` as its own PR.

---

## Phase 1 — Place subject end-to-end

### 1.1 — Type primitive

- **Branch:** `feature/subject-1.1-type`
- **Goal:** Land just the `Type` value object as a Go enum-like.
- **Red commit (`test(subject): NewType validator`):**
    - `internal/domain/subject/types_test.go` — table-driven: `NewType("place")` accepts; rejects empty/whitespace/`unknown`/case-mismatch.
- **Green commit (`feat(subject): Type value object`):**
    - `internal/domain/subject/types.go` — `type Type string`, `TypePlace` constant, `NewType(s string) (Type, error)`. Idiomatic Go enum: typed string + named constant + validating constructor.
- **Backwards-compat:** N/A (additive package, no callers yet).
- **Verification:** `go test ./internal/domain/subject/...`; `go build ./...`.
- **Approval gate:** `approve 1.1`.
- **Rollback:** revert merge; package becomes orphaned.

### 1.2 — Subject building blocks

- **Branch:** `feature/subject-1.2-building-blocks`
- **Goal:** All value objects + provider registry + URL canonicalization that compose into `Subject`. No aggregate yet.
- **Red commit (`test(subject): building blocks`):**
    - `internal/domain/subject/types_test.go` (extend) — `NewProvider` accepts `google_maps`, `uri`; rejects unknowns.
    - `internal/domain/subject/category_test.go` — sanitization, length cap (256), blank allowed.
    - `internal/domain/subject/url_canonical_test.go` — heavy table-driven: trailing slash, mixed case, fragment stripping, tracking-param removal (`utm_*`, `fbclid`, `gclid`, `ref_=*`), query-param sort, IDN/Unicode hosts, scheme rejection (non-http/s), length cap, malformed URLs.
    - `internal/domain/subject/external_ref_test.go` — `(place, google_maps)` and `(media, uri)` accepted; `(place, uri)` and `(media, google_maps)` rejected; `uri` external_id is canonicalized; non-`uri` external_id is sanitized + length-checked; empty external_id rejected.
    - `internal/domain/subject/attributes_test.go` — `PlaceAttributes`: lat/lng range, paired-or-empty, address sanitized; `MediaAttributes`: optional year ≥ 0.
    - `internal/domain/subject/providers_test.go` — registry exposes only `(place, google_maps)` and `(media, uri)`; URL template substitution for both.
- **Green commit (`feat(subject): VOs, registry, canonicalization`):**
    - `internal/domain/subject/types.go` (extend) — `Provider` enum + `NewProvider`.
    - `internal/domain/subject/category.go` — `Category` value object.
    - `internal/domain/subject/url_canonical.go` — `CanonicalizeURL(raw string) (string, error)`.
    - `internal/domain/subject/external_ref.go` — `ExternalRef` + `NewExternalRef(type, providerStr, externalID string)`.
    - `internal/domain/subject/attributes.go` — `Attributes` interface + `PlaceAttributes` + `MediaAttributes`.
    - `internal/domain/subject/providers.go` — `ProviderRule{Provider, URLTemplate}`, registry, rendering helper.
- **Backwards-compat:** N/A.
- **Verification:** `go test ./internal/domain/subject/...` 100% on the new files.
- **Approval gate:** `approve 1.2`.
- **Rollback:** revert merge.

### 1.3 — Subject aggregate

- **Branch:** `feature/subject-1.3-aggregate`
- **Goal:** Land the `Subject` aggregate root + repository interface + mock.
- **Red commit (`test(subject): aggregate and repository contract`):**
    - `internal/domain/subject/entity_test.go` — builder happy paths (place with externalRef, place without externalRef, place with full attributes); error paths (missing displayName, type/attributes mismatch); `ProviderURL()` rendering for `google_maps` (lat/lng substitution from PlaceAttributes) and `uri` (identity).
    - `internal/domain/subject/mock_repository_test.go` — verifies the testify mock implements `Repository` and records calls.
- **Green commit (`feat(subject): aggregate root and repository`):**
    - `internal/domain/subject/entity.go` — `Subject` (private fields + getters), `Builder`, `ProviderURL() (string, bool)`.
    - `internal/domain/subject/repository.go` — `Repository` interface (`Upsert`, `FindByID`, `FindByExternalRef`, `FindByIDs`).
    - `internal/domain/subject/mock_repository.go` — testify mock.
- **Backwards-compat:** N/A.
- **Verification:** `go test ./internal/domain/subject/...`; `go build ./...`.
- **Approval gate:** `approve 1.3`.
- **Rollback:** revert merge.

### 1.4 — Subject persistence

- **Branch:** `feature/subject-1.4-persistence`
- **Goal:** Add `subjects` table + repository + metrics decorator, still unused.
- **Red commit (`test(infra/postgres): subject repository`):**
    - `internal/infra/storage/postgres/subject_repository_test.go` — integration tests against CI Postgres / testcontainers covering: `Upsert` insert, `Upsert` race (two concurrent calls return same row, no metadata mutation — first-writer-wins), `FindByID`, `FindByExternalRef` (found and not-found), `FindByIDs` batch, JSONB roundtrip for PlaceAttributes.
    - `internal/infra/storage/postgres/metrics_subject_repository_test.go` — decorator records `db_query_duration_seconds` and `db_query_errors_total`.
- **Green commit (`feat(infra/postgres): subjects table and repository`):**
    - `migrations/000003_create_subjects.{up,down}.sql`.
    - `internal/infra/storage/postgres/subject_queries.go`.
    - `internal/infra/storage/postgres/subject_repository.go`.
    - `internal/infra/storage/postgres/model/subject_row.go`.
    - `internal/infra/storage/postgres/metrics_subject_repository.go`.
    - `infra/services.go` — wires constructor only; no consumer yet.
    - `docs/database_model.md` — move **`subjects`** from “Target” into **Current schema** (diagram + tables + indexes) once `000003` is on the branch.
- **Backwards-compat:** N/A.
- **Verification:** `make migrate-up && make migrate-down`; `go test ./...`; existing review API smoke unchanged.
- **Approval gate:** `approve 1.4`.
- **Rollback:** revert merge; `make migrate-down 1` rolls back `000003`.

### 1.5 — Subject app service

- **Branch:** `feature/subject-1.5-app-service`
- **Goal:** Add `app/subject.Service`, still unused by review service.
- **Red commit (`test(app/subject): FindOrCreate and Get`):**
    - `internal/app/subject/service_test.go` — mocked-repo: FindOrCreate happy path (with externalRef → Upsert called once; without externalRef → Upsert called once on no-dedup path); display_name + category sanitization (`StripTags` + `html.UnescapeString`); error propagation from repo.
- **Green commit (`feat(app/subject): service`):**
    - `internal/app/subject/service.go` — `FindOrCreate(ctx, SubjectInput)`, `Get(ctx, id)`.
    - `internal/app/services.go` — wire constructor.
- **Backwards-compat:** N/A.
- **Verification:** `go test ./...`.
- **Approval gate:** `approve 1.5`.
- **Rollback:** revert merge.

### 1.6 — Review domain + schema dual-shape

- **Branch:** `feature/subject-1.6-review-dual-shape`
- **Goal:** Make Review able to point at a Subject without breaking legacy callers.
- **Red commit (`test(review): dual-shape builder + migration`):**
    - `internal/domain/review/entity_test.go` (extend) — builder accepts `SubjectID(uuid)`; cross-validator rejects "both modes set" and "both modes empty"; legacy builder methods still work.
    - `internal/infra/storage/postgres/migration_004_test.go` — apply migration to a DB seeded with legacy rows; assert `subject_id` column exists, nullable, FK, indexed; legacy rows untouched and still readable.
- **Green commit (`feat(review): subject_id dual-shape`):**
    - `migrations/000004_reviews_add_subject_id.{up,down}.sql` — `ALTER TABLE reviews ADD COLUMN subject_id UUID NULL REFERENCES subjects(id) ON DELETE RESTRICT; CREATE INDEX idx_reviews_subject_id ON reviews(subject_id);`. **No drops, no required backfill yet.**
    - `internal/domain/review/entity.go` — `subjectID *uuid.UUID` alongside legacy fields; `Builder.SubjectID(uuid)`; cross-validator.
    - `internal/domain/review/list_params.go` — `SubjectID *uuid.UUID` added.
    - `internal/domain/review/repository.go` — `FindBySubjectID(ctx, subjectID, excludeReviewID *uuid.UUID, params)`, `CountBySubjectIDs(ctx, []uuid.UUID)`.
    - `internal/domain/review/mock_repository.go` — extend.
    - `docs/database_model.md` — add nullable **`reviews.subject_id`** FK to **Current schema** (keep legacy review columns until **1.13**).
- **Backwards-compat:** legacy builder methods + SQL paths preserved. Existing tests unchanged.
- **Verification:** full `go test ./...`; migrate up/down on a DB with legacy rows.
- **Approval gate:** `approve 1.6`.
- **Rollback:** revert merge; migration `000004` down drops the column + index.

### 1.7 — Review write service supports SubjectInput optionally

- **Branch:** `feature/subject-1.7-write-service-dual-shape`
- **Worktree:** **`.worktrees/subject-1.7-write-service-dual-shape`** — do all commits from this directory; keep the repo root on **`main`**. See [Phase boundary checklist](#phase-boundary-checklist).
- **Goal:** App service accepts either shape; repo writes both legacy and new columns when subject path is used.
- **Red commit (`test(review): dual-shape write paths`):**
    - `internal/app/review/service_test.go` (extend) — table-driven: legacy-only path (no SubjectInput, subject_id stays NULL); subject-only path (SubjectInput → subjectService.FindOrCreate → review built with subjectID, legacy fields mirrored from Subject for old-client read parity).
    - `internal/infra/storage/postgres/review_repository_test.go` (extend) — integration tests for new SQL paths.
- **Green commit (`feat(review): subject-aware write service`):**
    - `internal/app/review/service.go` — branches on `SubjectInput`.
    - `internal/infra/storage/postgres/review_queries.go` — SQL inserts/updates both `subject_id` and legacy columns.
    - `internal/infra/storage/postgres/review_repository.go` — implementation.
- **Backwards-compat:** old-shape callers continue to work.
- **Verification:** `go test ./...`; manual smoke (curl old-shape POST and new-shape POST both succeed).
- **Approval gate:** `approve 1.7`.
- **Rollback:** revert merge.

### 1.8 — Read-side ViewService

- **Branch:** `feature/subject-1.8-view-service`
- **Worktree:** **`.worktrees/subject-1.8-view-service`** — do all commits from this directory; keep the repo root on **`main`**. See [Phase boundary checklist](#phase-boundary-checklist).
- **Status:** Approved 2026-05-08 (recorded under **Lessons Learned** in `AGENTS.md` on branch `feature/subject-1.8-view-service`).
- **Goal:** Add `app/review.ViewService` for hydrated reads.
- **Red commit (`test(review): view service composition`):**
    - `internal/app/review/view_test.go` — mocked review + subject repos; Get / List / ListByUser / ListBySubject; full hydration; partial (some reviews with NULL subject_id → nil Subject, zero total); ListBySubject excludes the current review when `excludeReviewID` is set; counts merged correctly.
- **Green commit (`feat(review): view service`):**
    - `internal/app/review/view.go` — `ReviewView` type, `ViewService`.
    - `internal/app/services.go` — wire `ReviewViews` (`NewViewService(reviews, subjects)`).
    - `internal/domain/review/repository.go` (+ mock) — `FindBySubjectID`, `CountBySubjectIDs` for subject-scoped lists and badge counts.
    - `internal/infra/storage/postgres/review_{queries,repository}.go` (+ `metrics_review_repository.go`) — SQL + metrics delegation.
- **Backwards-compat:** N/A.
- **Verification:** `go test ./...`.
- **Approval gate:** `approve 1.8`.
- **Rollback:** revert merge.

### 1.9 — HTTP DTOs + factories + handlers (dual-shape)

- **Branch:** `feature/subject-1.9-http-dual-shape`
- **Worktree:** `.worktrees/subject-1.9-http-dual-shape/` (create with `git worktree add .worktrees/subject-1.9-http-dual-shape -b feature/subject-1.9-http-dual-shape feature/subject-1.8-view-service` if missing).
- **Goal:** API accepts both shapes; response always includes both when applicable. Swagger regenerated.
- **Red commit (`test(http): dual-shape DTOs and handlers`):**
    - `internal/infra/http/review_handlers_test.go` (extend) — table-driven: legacy POST + new-shape POST both succeed; mismatched shape (both branches set OR neither set) → 400; response contains both legacy fields and `subject` + `subject_reviews_total` when subject is present; new query params (`subject_id`, `exclude_review_id`) work.
    - `internal/infra/http/dto/dto_test.go` (extend) — DTO validation rules.
    - `internal/infra/http/subject_factory_test.go` — DTO → domain Subject for `place + google_maps` and `media + uri` (factory must accept all valid registry combos for forward compatibility).
- **Green commit (`feat(http): subject DTOs, factories, view handlers`):**
    - `internal/infra/http/dto/{subject_request,subject_response,review_request,review_response}.go`.
    - `internal/infra/http/subject_factory.go`.
    - `internal/infra/http/review_factory.go` — slimmed; dispatches to subjectFactory + service when `subject` is present.
    - `internal/infra/http/review_handlers.go` — calls `viewService` for reads; new query params.
    - `docs/` — regenerated by `make swag`.
    - `docs/user_flows.md` — document **dual-shape** create/list/detail (legacy flat body vs embedded `subject`; new query params).
- **Backwards-compat:** old-shape POST/PUT works; old-shape responses parseable.
- **Verification:** `go test ./...`; `make swag`; manual curl smoke for both shapes.
- **Approval gate:** `approve 1.9`.
- **Rollback:** revert merge.
- **Status:** Approved 2026-05-09 (includes committed `web/.env.local` for worktree / local dev parity; restrict keys in Google Cloud to HTTP referrers only).

### 1.10 — Frontend types accept dual-shape ReviewResponse

- **Branch:** `feature/subject-1.10-fe-types-dual-shape`
- **Worktree:** `.worktrees/subject-1.10-fe-types-dual-shape/` (from `feature/subject-1.9-http-dual-shape`).
- **Goal:** Type-only changes; existing components compile unchanged.
- **Red commit (`test(web/types): dual-shape ReviewResponse`):**
    - `web/src/types/api.test-d.ts` — type tests against legacy-only and subject-bearing example responses.
- **Green commit (`feat(web/types): subject types`):**
    - `web/src/types/api.ts` — `Subject`, `SubjectInput`, `ExternalRef`, `PlaceAttributes`, `MediaAttributes` (placeholder for Phase 2). `ReviewResponse` makes legacy fields optional, adds `subject?: Subject`, `subject_reviews_total?: number`.
    - `web/src/lib/queries.ts` — `fetchReviews` adds optional `subject_id`/`exclude_review_id`.
- **Backwards-compat:** existing components compile unchanged.
- **Verification:** `npm run build` + `npm test` green.
- **Approval gate:** `approve 1.10`.
- **Rollback:** revert merge.
- **Status:** Approved 2026-05-08 (recorded under **Lessons Learned** in `AGENTS.md` on branch `feature/subject-1.10-fe-types-dual-shape`).

### 1.11 — Frontend SubjectPicker + ReviewForm (Place tab only)

- **Branch:** `feature/subject-1.11-fe-subject-picker`
- **Worktree:** `.worktrees/subject-1.11-fe-subject-picker/` (from `feature/subject-1.10-fe-types-dual-shape`).
- **Goal:** Form sends new `subject` field for new/edited reviews. Place tab active; Media tab disabled with "coming soon" stub.
- **Red commit (`test(web): subject picker, review form, uri labels`):**
    - `web/src/components/SubjectPicker.test.tsx` — Place tab active, Media tab disabled stub; Place tab emits SubjectInput with `provider=google_maps` when picked from autocomplete; emits SubjectInput without `external_ref` for bare map clicks; derives category from `place.types`.
    - `web/src/components/ReviewForm.test.tsx` (extend) — submits new payload shape; edit roundtrip from `review.subject`.
    - `web/src/components/LocationPicker.test.tsx` (extend) — selection includes `place_id` when picked.
    - `web/src/lib/uriLabels.test.ts` — host-aware label resolution; default fallback "Open URL".
- **Green commit (`feat(web): subject picker, place editor, uri labels`):**
    - `web/src/lib/uriLabels.ts` — host map + `prettyLabelForUrl(url)`.
    - `web/src/lib/reviewSubjectDefaults.ts` — map `ReviewResponse` → default `SubjectInput` for edit.
    - `web/src/components/LocationPicker.tsx` — surface `placeId` in selection (`Place.fetchFields` / autocomplete includes `id`).
    - `web/src/components/SubjectPicker.tsx` — Place tab (active) + Media tab (disabled) + “Coming soon”; wraps `LocationPicker`; text fields for display name + category.
    - `web/src/components/ReviewForm.tsx` — uses `SubjectPicker`; `CreateReviewRequest` is `{ rating, comment, subject }` only.
    - `web/src/types/api.ts` — `CreateReviewRequest` / `UpdateReviewRequest` match new-shape POST/PUT.
- **Backwards-compat:** form sends only the new shape. Backend still accepts legacy from any other client.
- **Verification:** `npm test`, `npm run build`, manual smoke create + edit.
- **Approval gate:** `approve 1.11`.
- **Rollback:** revert merge.
- **Status:** Approved 2026-05-08 (recorded under **Lessons Learned** in `AGENTS.md` on branch `feature/subject-1.11-fe-subject-picker`).

### 1.12 — Frontend list, detail, edit screens

- **Branch:** `feature/subject-1.12-fe-list-detail`
- **Worktree:** **`.worktrees/subject-1.12-fe-list-detail/`** — do all commits from this directory; branched from **`feature/subject-1.11-fe-subject-picker`**. See [Phase boundary checklist](#phase-boundary-checklist).
- **Goal:** UI prefers Subject data when present, falls back to legacy fields.
- **Red commit (`test(web): list/detail/edit dual-shape`):**
    - `web/src/components/ReviewCard.test.tsx` (extend) — title from `subject?.display_name ?? subject_name`; per-type icon (MapPin); category from `subject?.category ?? category`; "+N more" rendering rules; click routes to `/reviews?subject_id=`.
    - `web/src/routes/ReviewDetailPage.test.tsx` (new) — subject header; "Open in Google Maps" / **Open on IMDB** from `subject.provider_url` via `openLinkLabelForSubject` / `prettyLabelForUrl`; "All reviews for this place" lists with `exclude_review_id`; falls back to legacy when `subject` is absent.
    - `web/src/routes/ReviewsListPage.test.tsx` (new) — handles `?subject_id=` and **Leave subject filter**.
    - `web/src/routes/ReviewEditPage.test.tsx` (new) — `ReviewForm` defaultValues from `review.subject` vs legacy (mocked form).
    - `web/src/lib/uriLabels.test.ts` (extend) — `openLinkLabelForSubject`.
- **Green commit (`feat(web): place-grouped list and detail`):**
    - Implementations in `web/src/components/ReviewCard.tsx` and `web/src/routes/{ReviewsListPage,ReviewDetailPage}.tsx` (+ `web/src/lib/uriLabels.ts` helper).
    - `docs/user_flows.md` — align **Browse and filter** with subject-aware list/detail (`subject_id`, `exclude_review_id`, “+N more” UX).
- **Backwards-compat:** legacy reviews render exactly like today.
- **Verification:** `npm test`, `npm run build`, manual smoke (Compose, two reviews same place via new picker → "+1 more" appears on both cards).
- **Approval gate:** `approve 1.12`.
- **Rollback:** revert merge.
- **Status:** Approved 2026-05-08 (recorded under **Lessons Learned** in `AGENTS.md` on branch `feature/subject-1.12-fe-list-detail`). Follow-up: **`+N more`** link restyled for prominence (`style(web): make subject +N more link more prominent`).

### 1.13 — Cleanup: backfill, drop shims, drop legacy code, docs

- **Branch:** `feature/subject-1.13-cleanup`
- **Goal:** Remove all backwards-compat shims now that all writers go through the Subject path.
- **Red commit (`test(*): single-shape suites`):**
    - All dual-shape tests are replaced by single-shape (subject-required) tests.
    - `internal/infra/storage/postgres/migration_005_test.go` — seeds pre-005 rows (some with `subject_id`, some still NULL) and asserts post-005 shape (legacy columns gone, all rows have non-null `subject_id`).
- **Green commit (`refactor: drop legacy fields and shims`):**
    - `migrations/000005_reviews_drop_legacy_fields.{up,down}.sql` — bulk backfill any remaining `subject_id IS NULL` rows; `ALTER TABLE reviews DROP COLUMN subject_name, DROP COLUMN category, DROP COLUMN latitude, DROP COLUMN longitude, DROP COLUMN place_name`; drop `idx_reviews_lat_lng` and `idx_reviews_category`; `ALTER TABLE reviews ALTER COLUMN subject_id SET NOT NULL`.
    - `internal/domain/review/entity.go` — drop legacy fields and builder methods.
    - `internal/infra/storage/postgres/review_*.go` — drop legacy SQL paths.
    - `internal/app/review/service.go` — drop legacy branch.
    - `internal/infra/http/dto/*` — drop legacy DTO fields.
    - `internal/infra/http/{subject_factory,review_factory,review_handlers}.go` — drop dual-shape branches.
    - `docs/` — re-run `make swag`.
    - `web/src/types/api.ts` — drop optional legacy fields; tighten types.
    - `web/src/components/*.tsx`, `web/src/routes/*.tsx` — drop fallbacks; subject is now required.
    - `README.md`, `web/README.md` updated.
    - `docs/database_model.md`, `docs/user_flows.md` — single-schema / subject-only narrative (remove dual-shape and “target” split).
    - `AGENTS.md` — superseded map-picker / `place_id` known issues removed; deferred write-path note renumbered; Lessons Learned appended; Plans entry updated.
- **Doc commit (`docs: phase 1 plan persistence`):**
    - Update **this** plan file (`docs/plans/2026-05-08_place-review-grouping.md`) sub-phase **1.13** status and any checklist rows touched by the cleanup (do not add a duplicate dated plan file unless product asks for a split).
- **Backwards-compat:** breaks legacy clients. Acceptable: only the SPA hits this API and it's at parity. Coordinated cut.
- **Verification:** `go test ./... -coverprofile=coverage.out`; `npm test`; `npm run build`; full Compose smoke; review of [`README.md`](README.md) per AGENTS.md workflow.
- **Approval gate:** `approve 1.13` — critical sign-off for the whole phase.
- **Rollback:** non-trivial because legacy columns are gone. Path: revert the merge AND restore from a pre-merge DB snapshot. Documented in PR description. (Acceptable trade-off; every prior sub-phase has a clean rollback.)
- **Status:** **Approved 2026-05-09** (`approve 1.13`). Implemented on **`feature/subject-1.13-cleanup`**; merged to **`main`** as one squash commit. Rollback: revert merge **and** restore DB from snapshot taken before migration **`000005`** (down migration is best-effort).

**End of Phase 1.**

---

## Phase 2 — Media subject

Phase 1 having landed, the architecture handles the new `media` Subject type as a pure extension with no shims (everything is additive — `media` Subjects didn't exist before).

### 2.1 — Add `media` type and `(media, uri)` to backend

- **Branch:** `feature/subject-2.1-domain-media`
- **Goal:** `media` Subjects can be created via the API. UI doesn't expose them yet.
- **Red commit (`test(subject,review,http): media type and (media, uri)`):**
    - `internal/domain/subject/types_test.go` (extend) — `NewType("media")` accepted.
    - `internal/domain/subject/external_ref_test.go` (extend) — `(media, uri)` accepted; `(media, google_maps)` rejected.
    - `internal/domain/subject/attributes_test.go` (extend) — `MediaAttributes`: optional year ≥ 0.
    - `internal/domain/subject/providers_test.go` (extend) — registry includes `(media, uri)` with identity URL template.
    - `internal/infra/storage/postgres/subject_repository_test.go` (extend) — JSONB roundtrip for `MediaAttributes`.
    - `internal/infra/http/subject_factory_test.go` (extend) — DTO → media Subject.
- **Green commit (`feat(subject): media type with uri provider`):**
    - `internal/domain/subject/types.go` — `TypeMedia` constant.
    - `internal/domain/subject/attributes.go` — `MediaAttributes` (optional `year`).
    - `internal/domain/subject/providers.go` — registry adds `(media, uri)` rule with identity template `%s`.
    - `internal/infra/storage/postgres/...` — JSONB unmarshaler registered for media.
    - `internal/infra/http/subject_factory.go` — accepts `type=media`.
- **Backwards-compat:** N/A (additive).
- **Verification:** `go test ./...`; curl POST a media review → 201.
- **Approval gate:** `approve 2.1`.

### 2.2 — Frontend Media editor

- **Branch:** `feature/subject-2.2-fe-media-editor`
- **Goal:** SubjectPicker grows an active Media tab.
- **Red commit (`test(web): MediaEditor and uri labels`):**
    - `web/src/components/SubjectPicker.test.tsx` (extend) — Media tab activates; emits SubjectInput with `(uri, raw_url)`; emits `display_name` from title; falls back to free-form when URL absent.
    - `web/src/lib/uriLabels.test.ts` (extend) — IMDB / TMDB / Spotify / Wikipedia entries return correct pretty labels.
- **Green commit (`feat(web): media editor`):**
    - `web/src/components/MediaEditor.tsx` — URL input, title, optional year. Note: URL canonicalization is server-side; the editor sends the raw URL.
    - `web/src/components/SubjectPicker.tsx` — Media tab activates with `<MediaEditor>`.
    - `web/src/lib/uriLabels.ts` — entries for popular hosts.
- **Backwards-compat:** N/A.
- **Verification:** `npm test`, `npm run build`, manual smoke.
- **Approval gate:** `approve 2.2`.

### 2.3 — Frontend list/detail support for media

- **Branch:** `feature/subject-2.3-fe-media-presentation`
- **Goal:** ReviewCard and ReviewDetailPage handle `type=media`.
- **Red commit (`test(web): media presentation`):**
    - `web/src/components/ReviewCard.test.tsx` (extend) — Film icon for media.
    - `web/src/routes/ReviewDetailPage.test.tsx` (extend) — URL link card replaces map for media; uses `subject.provider_url` and `prettyLabelForUrl`.
- **Green commit (`feat(web): media review presentation`):**
    - Implementations.
- **Backwards-compat:** N/A.
- **Verification:** `npm test`, `npm run build`, manual smoke.
- **Approval gate:** `approve 2.3`.

### 2.4 — Phase 2 closeout: docs + lessons + plan

- **Branch:** `feature/subject-2.4-media-cleanup`
- **Files:**
    - `README.md` — mention media support.
    - `web/README.md` — Media tab documentation.
    - `AGENTS.md` — Lessons Learned entries from Phase 2.
    - `docs/plans/2026-05-08_subject-domain-media.md` — phase 2 plan addendum.
- **Verification:** full coverage and code-review pass per AGENTS.md.
- **Approval gate:** `approve 2.4`.

**End of Phase 2.**

---

## Phase boundary checklist

**Git worktree (mandatory for this roadmap):** Sub-phase work must **not** live on the repository **root** checkout while that feature branch is checked out there. Use a dedicated linked tree under **`.worktrees/<slug>/`** whose directory name mirrors the branch suffix (e.g. branch `feature/subject-1.7-write-service-dual-shape` → **`.worktrees/subject-1.7-write-service-dual-shape`**). Typical flow: `git checkout main` in the root clone, then `git worktree add .worktrees/subject-1.N-<suffix> feature/subject-1.N-<suffix>` (or attach an existing branch with the same command without `-b`). Open the **`.worktrees/...`** path in your editor and run tests/commits from there. This avoids “orphan” feature checkouts on `main`’s working tree and matches prior subject sub-phases (1.1–1.6).

Before any sub-phase commit:
- [ ] **Worktree:** edits and commits happen under **`.worktrees/<slug>/`** on **`feature/<plan-branch>`**; repo root stays on **`main`** (or another non-conflicting branch) while the sub-phase is active.
- [ ] **Branch:** created from the latest merged sub-phase tip (or its worktree) and named per convention (`feature/subject-1.x-...`).
- [ ] Red commit (failing tests) precedes Green commit (passing implementation). TDD verified.
- [ ] Backwards-compat shim explicitly described in PR body when applicable.
- [ ] All tests green (Go + Vitest).
- [ ] Coverage delta non-negative.
- [ ] User typed `approve <subphase-id>`.

After each sub-phase merge:
- [ ] Compose smoke run on a fresh DB confirms legacy + new paths still work.
- [ ] AGENTS.md "Lessons Learned" gets a one-line entry capturing any non-obvious decision.
- [ ] If any cross-cutting issue surfaced, the plan file in `.cursor/plans/` is updated before the next sub-phase begins.
- [ ] **`docs/database_model.md`** and **`docs/user_flows.md`** updated when this phase changes **migrations**, **review/subject HTTP contracts**, or **end-user flows** (at minimum: **1.4**, **1.6**, **1.9**, **1.12**, **1.13**; see [Documentation maintenance](#documentation-maintenance) above).
