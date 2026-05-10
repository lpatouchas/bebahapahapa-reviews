# React Web Frontend — Technical Plan

> **Date:** 2026-05-06  
> **Status:** Approved  
> **Overview:** Add a `web/` monorepo package: Vite + React + TypeScript SPA with Tailwind CSS and shadcn/ui, dark-first playful UI, integrated with the existing Go API (`/auth/*`, `/api/v1/*`). MVP covers signup/login/logout, review CRUD with optional geo fields, user listing/detail, and paginated reviews-by-user. All environment-specific values are documented in the correct env files (repository root vs `web/`), not hardcoded in source.

---

## Product scope (MVP)

- **Auth:** Signup, login, logout; JWT attached to protected requests.
- **Reviews:** Browse (paginated), create, view, edit, delete own reviews; half-star rating; optional `latitude`, `longitude`, `place_name` on create/update (aligned with [`internal/infra/http/dto/review_request.go`](../../internal/infra/http/dto/review_request.go)).
- **Users:** List users, user profile, paginated reviews for a user.

Out of scope for v1: OpenAPI codegen, refresh tokens, i18n, PWA, embedding static assets inside the Go binary (optional follow-up).

---

## Key decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Location | Monorepo `web/` | Single repo; shared versioning and docs. |
| React delivery | **Vite + React SPA** | JWT Bearer against a separate API process; no SSR requirement; fastest path for a private review app. |
| UI | **Tailwind + shadcn/ui** | Accessible primitives, modern “fancy” layouts, themable. |
| Theme / aesthetic | **Dark-first**, **playful** | Rounded cards, soft gradients, friendly motion (CSS-first; optional Framer Motion if bundle budget allows). |
| Package manager | **npm** | User preference. |
| JWT storage | **`localStorage`** | User preference; document XSS risk and future hardening (CSP, httpOnly cookie only if backend adds cookie-based auth). |
| Local dev API access | **Vite dev proxy** | Browser talks same origin (`localhost:5173`); proxies `/auth` and `/api` to Go — avoids CORS misconfiguration during daily dev. Production/staging still uses explicit API base URL + CORS on the server. |
| TypeScript | **Yes** | Safer DTO alignment with API responses. |

---

## API surface (reference)

- **Public:** `POST /auth/signup`, `POST /auth/login`
- **Bearer:** `POST /auth/logout`, all `/api/v1/*` routes (see [`internal/infra/http/server.go`](../../internal/infra/http/server.go))
- **DTO field names (signup):** `username`, `email`, `password`, `display_name`
- **DTO field names (reviews):** `subject_name`, `category`, `rating`, `comment`, optional `latitude`, `longitude`, `place_name`, `metadata`

---

## Environment variables and files

**Rule:** No secrets or environment-specific URLs in committed application code except reading from `import.meta.env` / build-time Vite defines. Document every variable in the appropriate `.env.example`; developers copy to ignored local files.

### Repository root — Go API ([`.env.example`](../../.env.example))

| Variable | Role for frontend |
|----------|-------------------|
| `CORS_ALLOWED_ORIGINS` | Comma-separated origins allowed to call the API **from the browser** when the SPA is **not** same-origin (e.g. production build hosted on `https://app.example.com` talking to `https://api.example.com`). Must include that SPA origin. |
| `HTTP_ADDR` | Where the API listens (proxy target in dev). |

**Implementation note:** Update root `.env.example` to document that when using the Vite dev server on port **5173** (default), either rely on the **proxy** (no browser cross-origin) or set `CORS_ALLOWED_ORIGINS` to include `http://localhost:5173`. Prefer proxy for local dev to reduce friction.

### `web/` — Vite app

| File | Purpose |
|------|---------|
| [`web/.env.example`](../../web/.env.example) | **Committed.** Lists all `VITE_*` variables with safe placeholder values and comments. No real secrets. |
| `web/.env` | **Ignored** (already covered by repo `.env` rule). Optional local defaults for one machine. |
| `web/.env.local` | **Ignored.** Local overrides; never commit. |

| Variable | Example | Purpose |
|----------|---------|---------|
| `VITE_API_PROXY_TARGET` | `http://127.0.0.1:8080` | **Development only:** target for Vite `server.proxy` for `/auth` and `/api`. Matches `HTTP_ADDR` on the Go side. |
| `VITE_API_BASE_URL` | `""` (dev, same-origin via proxy) or `https://api.example.com` (prod) | Base URL for the HTTP client. In dev with proxy, use empty string or `/` so requests stay same-origin. In production, full origin of the API. |

**Convention:**

- **Development:** `VITE_API_BASE_URL` empty + proxy → client uses paths like `/auth/login`, `/api/v1/reviews`.
- **Production:** `VITE_API_BASE_URL` set to public API origin → client uses absolute URLs; ensure backend `CORS_ALLOWED_ORIGINS` includes the SPA’s deployed origin.

---

## Technical stack (`web/`)

- Vite, React, TypeScript
- Tailwind CSS + shadcn/ui (Radix)
- React Router
- TanStack Query (server state, mutations, pagination)
- React Hook Form + Zod (forms)
- Vitest + React Testing Library (focused tests)

---

## Implementation phases

1. **Scaffold** — `npm create vite@latest`, Tailwind, shadcn init, `@/` alias, ESLint; extend root [`.gitignore`](../../.gitignore) with `web/node_modules`, `web/dist`.
2. **Env + API client** — `web/.env.example`; Vite config proxy + typed `fetch` wrapper; read token from `localStorage`; attach `Authorization` for protected routes.
3. **Auth UX** — Signup/login/logout routes, protected layout, error mapping (`code`, `message`, `details`).
4. **Reviews** — List/detail/create/edit/delete; pagination; half-step rating control; optional geo + `place_name`.
5. **Users** — List, profile, user reviews list with pagination.
6. **Shell + polish** — Dark playful theme, responsive nav, toasts, empty states.
7. **Repo hygiene** — [`Makefile`](../../Makefile) optional targets (`web-install`, `web-dev`, `web-build`, `web-test`); [`README.md`](../../README.md) short section on running API + web; root `.env.example` CORS/proxy notes.

---

## Security notes (document in `web/README.md`)

- `localStorage` JWT is vulnerable to XSS; keep dependencies updated, avoid `dangerouslySetInnerHTML`, consider CSP headers when serving the SPA.
- Never log or echo tokens in client error reporting.

---

## Testing expectations

- Table-driven / component tests for auth guard and critical forms where practical.
- Backend remains source of truth for business rules; frontend tests focus on wiring and UX regressions.

---

## References

- API plan and architecture: [Kickstarting](2026-05-06_kickstarting.md)
- Agent instructions: [AGENTS.md](../../AGENTS.md)
