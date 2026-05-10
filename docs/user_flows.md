# User flows

## Signup

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Go API
    participant DB as PostgreSQL

    U->>FE: Fill signup form
    FE->>API: POST /auth/signup
    API->>API: DTO validation (HTTP)
    API->>DB: Check username/email uniqueness
    API->>API: bcrypt hash password
    API->>DB: INSERT user
    API-->>FE: 201 Created (user without password hash)
```

## Login

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Go API
    participant DB as PostgreSQL

    U->>FE: Enter email + password
    FE->>API: POST /auth/login
    API->>DB: SELECT user by email
    API->>API: bcrypt compare
    alt success
        API->>API: Sign JWT (HS256)
        API-->>FE: 200 OK (access_token, expires_at, user)
    else failure
        API-->>FE: 401 Unauthorized (generic message)
    end
```

## Create review

Create and update requests require an embedded **`subject`** (same shape as the SPA **SubjectPicker** / **SubjectInput**): `rating`, `comment`, optional `metadata`, and **`subject`** with `type`, `display_name`, optional `category`, optional `external_ref`, and type-specific **`place`** or **`media`** attributes. Omitting **`subject`** fails HTTP validation (400).

Responses include **`subject_id`**, the hydrated **`subject`** object, and **`subject_reviews_total`** (count of reviews sharing that subject, including the current row). Legacy flat review fields (`subject_name`, `category`, top-level lat/lng, `place_name`) are not returned.

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Go API
    participant DB as PostgreSQL

    U->>FE: Submit review form
    FE->>API: POST /api/v1/reviews (Bearer token)
    API->>API: Validate JWT + DTO
    API->>DB: Upsert subject, INSERT review with subject_id
    API->>API: Hydrate read model (subject + totals)
    API-->>FE: 201 Created (review JSON with subject block)
```

## List and browse reviews

- `GET /api/v1/reviews` supports optional `subject_id` (UUID) to list all reviews for one subject; optional `exclude_review_id` removes one review from that list (e.g. current detail page). Pagination uses `page` and `per_page` as before. When **not** using `subject_id`, optional `category` filters on the joined **`subjects.category`** (not a column on `reviews`).
- `GET /api/v1/reviews/{id}` and list endpoints return **`subject_id`**, **`subject`**, and **`subject_reviews_total`**.
- `GET /api/v1/users/{id}/reviews` returns the same review item shape with subject hydration.

### Web UI (subject-aware browse)

- **List (`/reviews`):** optional `?subject_id=<uuid>` shows only reviews for that subject; the page shows a short banner and **Leave subject filter** to return to the full list. Pagination keeps `subject_id` in the query string.
- **Cards:** when `subject_reviews_total > 1`, each card shows **+N more** (N = total minus this row) linking to `/reviews?subject_id=<id>` so readers can open the shared subject feed.
- **Detail (`/reviews/:id`):** if `subject.provider_url` is set, the page shows an outbound CTA (**Open in Google Maps** for `place`, or **`prettyLabelForUrl`** for `media` / URI hosts). When `subject_reviews_total > 1`, an **All reviews for this place** (or **this media**) section lists other reviews via `GET /api/v1/reviews?subject_id=…&exclude_review_id=…` (paginated slice; first page shown in MVP).
