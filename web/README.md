# Bebahapahapa Web

Vite + React + TypeScript SPA for the [Bebahapahapa Reviews](../README.md) API. Tailwind CSS + a hand-rolled shadcn/ui-flavoured component layer, turquoise + white palette with light (default) and dark themes, JWT auth, half-star reviews, optional geo tagging.

## Requirements

- Node 18+ (tested on Node 20/24)
- npm 9+
- A running Bebahapahapa API on `127.0.0.1:8080` (or any host you point `VITE_API_PROXY_TARGET` at)

## Getting started

```bash
cd web
npm install
npm run dev
```

Copy [`.env.example`](./.env.example) to **`web/.env.local`** (git-ignored) and set values for your machine—especially `VITE_GOOGLE_MAPS_API_KEY` if you want the map picker. For extra overrides only, you can also use **`.env.development.local`** (git-ignored via `.env.*.local`).

The dev server runs on http://localhost:5173 and proxies `/auth/*` and `/api/*` to the address in `VITE_API_PROXY_TARGET`. With `VITE_API_BASE_URL` left empty, the browser talks to the SPA origin so CORS never enters the picture during local dev.

## Scripts

- `npm run dev` — Vite dev server with HMR
- `npm run build` — type-check then bundle to `dist/`
- `npm run preview` — preview production build
- `npm run lint` — ESLint
- `npm run typecheck` — TypeScript project references, no emit
- `npm test` — Vitest one-shot
- `npm run test:watch` — Vitest watch mode

## Environment

All client-readable variables must be `VITE_*`. See [`.env.example`](./.env.example) for the full list; copy it to **`.env.local`** for local values. Browser keys must stay **HTTP-referrer–restricted** in Google Cloud.

| Variable | Dev value | Production value |
|----------|-----------|-------------------|
| `VITE_API_PROXY_TARGET` | `http://127.0.0.1:8080` (Go API) | unused |
| `VITE_API_BASE_URL` | empty (proxy) | `https://api.your-domain` |
| `VITE_GOOGLE_MAPS_API_KEY` | optional (no map without it) | optional |
| `VITE_GOOGLE_MAPS_MAP_ID` | optional (recommended) | optional (recommended) |
| `VITE_GOOGLE_MAPS_BIAS_LAT` / `VITE_GOOGLE_MAPS_BIAS_LNG` | optional map/search default origin | optional |
| `VITE_GOOGLE_MAPS_BIAS_RADIUS_METERS` | `200000` | optional |
| `VITE_GOOGLE_MAPS_BIAS_REGION_CODES` | `gr` | optional |

In production:

1. Set `VITE_API_BASE_URL` to the API's public origin at build time.
2. Make sure `CORS_ALLOWED_ORIGINS` on the Go API includes the SPA's deployed origin (e.g. `https://app.your-domain`).

## Maps & Places

The review create/edit form embeds a Google Maps Platform location picker (Places autocomplete + draggable map pin) inside the **Place** subject tab. Choosing a place fills **What you're reviewing** with Google's display name (not the street address when a name exists) and suggests **Category**. Clicking a labeled POI on the map uses the Places API the same way. Bare-map clicks or pin drags reverse-geocode and fill the display name from the best geocoder label (establishment / route / locality, not the full formatted address when a shorter label exists). If geocoding fails or the library is still loading, only coordinates update. Autocomplete relevance is focused via `VITE_GOOGLE_MAPS_BIAS_REGION_CODES` (for example `gr`); map initial center still uses `VITE_GOOGLE_MAPS_BIAS_LAT/LNG`. The picker props also allow runtime override so future browser-geolocation can replace env defaults.

Submissions send **`rating`**, **`comment`**, and a required **`subject`** JSON object. Use **`type: place`** with optional Google **`external_ref`** and **`place`** coordinates, or **`type: media`** with optional **`external_ref`** (`provider: uri`, `external_id`: pasted URL) and optional **`media`** (`year`). The API is **subject-only** (no flat legacy fields); see [`docs/user_flows.md`](../../docs/user_flows.md).

### Media subject tab

The review form’s **Media** tab (`SubjectPicker` + `MediaEditor`) collects a canonical link (IMDB, TMDB, Spotify, Wikipedia, etc.), a **Title** (maps to `subject.display_name`), optional **Year**, and optional **Category**. URL canonicalization and dedup happen on the API; the browser sends the raw URL string. For a title-only review, leave **Link URL** empty — the backend still creates a subject without an external ref.

On **browse** pages, cards link **+N more** to `/reviews?subject_id=<uuid>` when several reviews share a subject; the list page shows a banner for that filter with **Leave subject filter**. Review detail uses the API’s **`subject.provider_url`** for the outbound CTA and lists other reviews for the same subject when **`subject_reviews_total > 1`**.

Both the picker (after a pick) and the read-only map on review detail pages render an **Open in Google Maps** link. It uses the [official `api=1` URL](https://developers.google.com/maps/documentation/urls/get-started#search-action) `https://www.google.com/maps/search/?api=1&query=<lat>,<lng>` so the same link opens the Maps web client on desktop and the native Maps app on Android / iOS via universal links — once landed, the user can use Google's own "Save" affordance to add the place to one of their lists.

### Required Google Cloud setup

1. Create a Google Cloud project (or reuse an existing one) with a billing account attached. Maps Platform requires billing even when usage stays within the free tier.
2. Enable these APIs in the project:
   - **Maps JavaScript API**
   - **Places API (New)**
   - **Geocoding API** (map click / pin drag → address + category suggestions)
3. Create a browser API key and **restrict it** to the SPA's HTTP referrers (e.g. `http://localhost:5173/*`, `https://app.your-domain/*`) under Google Cloud Console -> APIs & Services -> Credentials.
4. (Recommended) Create a Map Style under **Maps -> Map Styles** to obtain a Map ID. Required by `AdvancedMarker` to render on the new vector renderer; without it Google emits a console warning and falls back to a legacy renderer.
5. Set hard daily quota caps on Maps JS, Places, and Geocoding in the Cloud Console to avoid bill surprises.

Set the values in `web/.env.local` (create from `.env.example`) or override in `.env.development.local`:

```bash
VITE_GOOGLE_MAPS_API_KEY=AIza...
VITE_GOOGLE_MAPS_MAP_ID=abcdef0123456789
VITE_GOOGLE_MAPS_BIAS_LAT=39.0742
VITE_GOOGLE_MAPS_BIAS_LNG=21.8243
VITE_GOOGLE_MAPS_BIAS_RADIUS_METERS=200000
VITE_GOOGLE_MAPS_BIAS_REGION_CODES=gr
```

If `VITE_GOOGLE_MAPS_API_KEY` is empty in your override file, the form gracefully degrades: no map and no autocomplete render; you can still type **What you're reviewing** and **Category**, and submissions go through with no `place` coordinates on the subject.

### Pricing notes

After Google Cloud's free monthly credit (~$200 USD for new accounts), Maps JavaScript API loads cost roughly $7 per 1 000 dynamic loads and Places Autocomplete (per-session) costs roughly $2.83 per 1 000 sessions, with extra cost for each `Place.fetchFields()` call (we request `displayName`, `formattedAddress`, `location`, `types`, and `id` to attach Google Place ids to subjects while keeping usage minimal). Reverse geocoding map clicks uses the Geocoding API (priced per request — check current rates). Always check the [official pricing page](https://developers.google.com/maps/billing-and-pricing/pricing) — rates change.

### Architecture

- [`src/lib/env.ts`](./src/lib/env.ts) reads the env vars (with empty/whitespace strings normalised to `undefined`).
- [`src/components/MapsApiProvider.tsx`](./src/components/MapsApiProvider.tsx) conditionally wraps the create/edit pages with `<APIProvider>` when the key is set, so the SDK loads at most once per session.
- [`src/components/LocationPicker.tsx`](./src/components/LocationPicker.tsx) renders the autocomplete element (mounted imperatively to side-step JSX intrinsic typing for the new web component), the map, and the draggable marker. Loading and `AUTH_FAILURE` / `FAILED` states are handled explicitly. Theme is bound to the existing `ThemeContext`, mapping `light`/`dark` to the Map's `colorScheme`.
- [`src/lib/places.ts`](./src/lib/places.ts) maps Google place types (e.g. `restaurant`, `cafe`, `museum`) to the form's `category` label.
- [`src/components/MediaEditor.tsx`](./src/components/MediaEditor.tsx) — Media tab fields (URL, title, year, optional category) for `type: media` subjects.
- [`src/components/SubjectPicker.tsx`](./src/components/SubjectPicker.tsx) — **Place** vs **Media** tabs; Place wires the map into the embedded `subject` payload; Media wires URL/title/year/category into `type: media`.

## Auth flow

- `POST /auth/signup` then `POST /auth/login` populate `localStorage` with the JWT, expiry, and basic profile.
- The typed fetch wrapper (`src/lib/api.ts`) attaches `Authorization: Bearer <jwt>` to every authenticated call and clears the session on `401`.
- Sign-out calls `POST /auth/logout` and wipes local state regardless of the server response.

## Theming

Two themes share the same Tailwind tokens, swapped via `class="dark"` on `<html>`:

- **Light (default)** — paper-white background, deep slate text, deep turquoise primary, very pale turquoise as the "accent" pill (with deep-turquoise text).
- **Dark** — midnight indigo background, cool off-white text, bright turquoise primary, near-white as the accent pill.

The user's choice is persisted in `localStorage` under `bebahapahapa.theme`. An inline script in [`index.html`](./index.html) reads that key before React mounts so the page never flashes the wrong palette. The toggle lives in the navbar (sun/moon icon) and on the login/signup screens.

To extend the palette, edit the CSS custom properties in [`src/index.css`](./src/index.css). Components consume them through Tailwind tokens (`bg-primary`, `text-accent-foreground`, etc.) so a single token change ripples everywhere.

## Security notes

- JWTs live in `localStorage`, which is **vulnerable to XSS**. The plan accepts this trade-off for v1; tighten this with httpOnly cookie auth on the backend if exposure widens.
- Avoid `dangerouslySetInnerHTML`, keep dependencies patched, and consider sending a strict CSP from whatever process serves the SPA bundle.
- Never log access tokens; the error UI deliberately surfaces `code`, `message`, and field-level `details` only.

## Project layout

```
web/
├── src/
│   ├── App.tsx              # router map
│   ├── main.tsx             # providers (Query, Auth, Toast, Router)
│   ├── auth/                # AuthContext, ProtectedRoute
│   ├── components/          # shell + UI primitives + domain widgets
│   ├── lib/                 # api client, queries, env, token, utils
│   ├── routes/              # page components
│   ├── test/                # Vitest setup + component tests
│   └── types/api.ts         # DTO shapes mirrored from Go
├── tailwind.config.ts
└── vite.config.ts           # proxy + Vitest config
```

## Tests

```bash
npm test
```

The setup uses Vitest + React Testing Library + `@testing-library/jest-dom`. Focused tests live in `src/test/` and cover the protected route guard and the login form happy path.
