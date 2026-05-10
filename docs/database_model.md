# Database model

This document tracks the **PostgreSQL schema** shipped by [`migrations/`](../migrations/) and how it relates to the **domain model** in [`AGENTS.md`](../AGENTS.md). Update it whenever migrations change (see [Subject / review grouping plan](plans/2026-05-08_place-review-grouping.md)).

---

## Current schema (migrations through `000005`)

After **`000005_reviews_drop_legacy_fields`**, **`reviews`** stores only **`subject_id`** (required FK to **`subjects`**), **`rating`**, **`comment`**, **`metadata`**, and timestamps. Subject display name, category, geo, and place address live on **`subjects`** (JSONB **`attributes`** for place lat/lng/address). Legacy inline review columns (`subject_name`, `category`, `latitude`, `longitude`, `place_name`) are removed.

### ER diagram

```mermaid
erDiagram
    users {
        uuid id PK
        varchar username UK
        varchar email UK
        varchar password_hash
        varchar display_name
        timestamptz created_at
        timestamptz updated_at
    }
    subjects {
        uuid id PK
        varchar type
        varchar provider
        varchar external_id
        varchar display_name
        varchar category
        jsonb attributes
        timestamptz created_at
        timestamptz updated_at
    }
    reviews {
        uuid id PK
        uuid user_id FK
        uuid subject_id FK
        numeric rating
        text comment
        jsonb metadata
        timestamptz created_at
        timestamptz updated_at
    }
    users ||--o{ reviews : authors
    subjects ||--o{ reviews : "subject (required)"
```

### Tables

| Table | Purpose |
|-------|---------|
| **users** | Accounts with unique `username` and `email`; `password_hash` stores a bcrypt hash (max 72 chars). |
| **subjects** | Canonical “what is being reviewed”: `type` (`place` / `media`), optional dedup key (`provider` + `external_id`), `display_name`, optional `category`, JSONB `attributes` (typed in domain). First-writer-wins on upsert when an external key is present. |
| **reviews** | User-authored reviews: half-star `rating` (0.0–5.0), required **`subject_id`** to **`subjects`**, `comment`, `metadata` JSONB. |

### Indexes — `reviews`

- `idx_reviews_user_id` — list reviews by author.
- `idx_reviews_subject_id` — filter/join by subject.

Category-scoped review lists filter on **`subjects.category`** via a join in repository queries (no `reviews.category` column).

### Indexes — `subjects`

- **`uniq_subjects_external`** — unique partial index on `(type, provider, external_id)` where `provider` and `external_id` are both non-null (dedup key).
- **`idx_subjects_type`** — filter by subject type.
- **`idx_subjects_category`** — partial index on `category` where `category` is not null.

### Domain vs storage

- **Domain** (`internal/domain/subject/`): value objects + `Subject` aggregate; `provider_url` is derived on read, not stored.
- **Domain** (`internal/domain/review/`): `Review` holds **`subject_id`** (UUID), rating, comment, metadata, timestamps — no inline subject text or geo.
- **Postgres** (`internal/infra/storage/postgres/`): `SubjectRepository` and `ReviewRepository` map row models ↔ domain; SQL lives in `*_queries.go`.

---

## When to edit this file

| Event | Action |
|-------|--------|
| New migration added or changed | Update diagram, tables, and indexes to match `migrations/` on `main`. |
