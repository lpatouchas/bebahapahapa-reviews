# Google Maps Location Picker for the Review Form — Technical Plan

> **Date:** 2026-05-07
> **Status:** Approved (pending implementation)
> **Overview:** Add a Google Maps-based location picker to the review form (Places autocomplete + interactive map with draggable pin) that auto-populates `latitude`, `longitude`, `place_name`, `subject_name`, and `category` in the existing react-hook-form schema. The manual lat/lng inputs are removed; `place_name` stays as an editable text field. No backend changes.

---

## Goal

Replace the manual `latitude` / `longitude` number inputs in [`web/src/components/ReviewForm.tsx`](../../web/src/components/ReviewForm.tsx) with an interactive Google Maps picker. Coordinates become a non-editable derived value owned by the picker; the user no longer types raw lat/lng:

- Shows a Places autocomplete search box AND an interactive map with a draggable pin.
- On Places selection -> sets `latitude`, `longitude`, `place_name`, `subject_name`, and a suggested `category` (text fields remain editable; coordinate state is owned by the picker).
- On map click / pin drag -> sets only `latitude` + `longitude` (no reverse geocode of text fields, to keep things predictable).
- The manual `latitude` / `longitude` `<Input>` controls are removed from the UI. The `place_name` text input stays so users can hand-edit the label or set one without picking a place.
- Picking a location is still optional (the backend already treats lat/lng as optional). When the API key is missing, the map and autocomplete are hidden and the form simply ships without coordinates; the user can still type `place_name` if they want.

The Go backend already accepts the contract we need. From [`internal/infra/http/dto/review_request.go`](../../internal/infra/http/dto/review_request.go):

```go
type CreateReviewRequest struct {
    SubjectName string   `json:"subject_name" validate:"required,max=512"`
    Category    string   `json:"category" validate:"required,max=256"`
    Rating      float64  `json:"rating" validate:"gte=0,lte=5"`
    Comment     string   `json:"comment" validate:"required,max=10000"`
    Latitude    *float64 `json:"latitude,omitempty"`
    Longitude   *float64 `json:"longitude,omitempty"`
    PlaceName   *string  `json:"place_name,omitempty"`
    Metadata    []byte   `json:"metadata,omitempty"`
}
```

No backend changes are needed.

---

## Library choice

Use `@vis.gl/react-google-maps` (Google-supported React wrapper, actively maintained, plays well with React 18 + Vite). It exposes:

- `APIProvider` — loads the Maps JS SDK once.
- `Map`, `AdvancedMarker` — the map + draggable pin.
- `useMapsLibrary("places")` / `useMapsLibrary("geocoding")` — lazy-load Places + Geocoding sub-libraries.

For the search box, use the modern `google.maps.places.PlaceAutocompleteElement` (a custom HTML element). The legacy `places.Autocomplete` widget is no longer available to Google Cloud projects created after Mar 2025, so we target the new element from day one. Mount it imperatively (rather than as JSX) to avoid ambient TS type declarations:

- Inside the picker, render an empty container `<div ref={autocompleteRef} />`.
- Once `useMapsLibrary("places")` resolves, `new google.maps.places.PlaceAutocompleteElement({ ... })` and append it to the ref.
- Listen for the `gmp-select` event. The event's `place` is a shell containing only `id`; call `await place.fetchFields({ fields: ["displayName", "formattedAddress", "location", "types"] })` to retrieve the data we actually need. Keep the field list to that minimum to keep Places API cost predictable (each extra field is billed).
- Style: Google's element accepts a `requestedLanguage` and limited theming via CSS variables. We add a wrapper class to visually align with the existing `Input` (border, radius, focus ring).

Required Google Cloud APIs (documented in `web/README.md`): **Maps JavaScript API**, **Places API (New)**.

### Map ID requirement for the draggable pin

`AdvancedMarker` needs a Map ID configured in Google Cloud Console (Maps -> Map Styles); without one the marker silently falls back to the legacy renderer and Google logs a console warning. We add a second optional env var, `VITE_GOOGLE_MAPS_MAP_ID`, passed as `<Map mapId={...}>`. Behavior:

- Map ID set -> `AdvancedMarker` renders normally, draggable pin works as expected.
- Map ID missing -> render the legacy `<Marker draggable>` instead (also exported by `@vis.gl/react-google-maps`); functionally identical for our needs, just no future-proof renderer.

This pattern lets the picker work with a brand-new key while encouraging the fully-supported path via a one-line env var.

### Theme integration

The app has a theme toggle in [`web/src/theme/ThemeContext.tsx`](../../web/src/theme/ThemeContext.tsx). Pipe the current theme into the Map's `colorScheme` prop:

- Light theme -> `colorScheme="LIGHT"`.
- Dark theme -> `colorScheme="DARK"`.
- (System) follow-mode is not currently exposed by the app's toggle, so we don't need `"FOLLOW_SYSTEM"`.

Read the theme via `useTheme()` and re-render on change.

### Loading and error states

`APIProvider` exposes `useApiLoadingStatus()` (returns one of `NOT_LOADED | LOADING | LOADED | FAILED | AUTH_FAILURE`). The picker renders:

- `LOADING` -> a Tailwind skeleton card (`animate-pulse bg-muted h-72`) where the map will go.
- `LOADED` -> the map and autocomplete.
- `FAILED` / `AUTH_FAILURE` -> a small `text-destructive` notice "Map unavailable. Check the Google Maps API key." Coordinates remain `null` and the form still submits fine.

Log the failure mode via `console.error` with a tag so it's discoverable in the browser console.

### Where to mount `APIProvider`

Mount it once at the route tree level: around `ReviewCreatePage` and `ReviewEditPage` (or at the app shell, gated on `googleMapsApiKey` being set). This avoids re-instantiating the loader on every form mount and keeps the Maps script load count down (Google bills per "session"; one provider per app run is the right granularity). `LocationPicker` only consumes the context.

---

## Architecture

```mermaid
flowchart LR
    User -->|types or clicks| LocationPicker
    LocationPicker -->|setValue lat,lng,place_name,subject_name,category| ReviewForm
    ReviewForm -->|submit| createReview
    createReview -->|POST /api/v1/reviews| GoBackend

    subgraph LocationPicker
        APIProvider --> MapView
        APIProvider --> Autocomplete["PlaceAutocompleteElement"]
        MapView --> Marker["AdvancedMarker (draggable)"]
    end
```

- `LocationPicker` is a self-contained component that owns the map UI and emits a single `onPlacePick` callback up to `ReviewForm`.
- `ReviewForm` keeps owning the form state via react-hook-form; the picker is a controlled visual layer that calls `setValue(..., { shouldValidate: true, shouldDirty: true })`.
- The manual `latitude` / `longitude` `<Input>` controls are deleted. The `place_name` `<Input>` stays so users can hand-edit the label.
- Below the map we render a small read-only summary of the current pin (`Selected: <place_name>` and `<lat>, <lng>` rounded to 6 decimals) plus a "Clear location" button that resets both coordinates and the autocomplete input.

---

## Key files & changes

### New files

- [`web/src/components/LocationPicker.tsx`](../../web/src/components/LocationPicker.tsx) — encapsulates `Map` + `AdvancedMarker` + the new `PlaceAutocompleteElement`. Props:
  - `value: { latitude: number | null; longitude: number | null; placeName: string | null }`
  - `onPlacePick(place: { lat: number; lng: number; placeName?: string; subjectName?: string; category?: string })`
  - `onCoordsChange(lat: number, lng: number)` (map click / drag)
  - When `import.meta.env.VITE_GOOGLE_MAPS_API_KEY` is empty, render a small inline notice (no map, no autocomplete) and let the parent decide what to show. Coordinates simply remain `null` and the form ships without them.
- [`web/src/lib/places.ts`](../../web/src/lib/places.ts) — small pure helper `categoryFromPlaceTypes(types: string[]): string` mapping Google place types to user-friendly labels (`restaurant -> "Restaurant"`, `cafe -> "Cafe"`, `bar -> "Bar"`, `bakery -> "Bakery"`, `lodging -> "Hotel"`, `store|clothing_store|book_store -> "Store"`, `tourist_attraction -> "Attraction"`, `museum -> "Museum"`, `park -> "Park"`, fallback: title-cased first non-generic type, ignoring `point_of_interest` / `establishment` / `food`). Unit-tested.

### Edited files

- [`web/src/components/ReviewForm.tsx`](../../web/src/components/ReviewForm.tsx)
  - Import `LocationPicker`.
  - Replace the "Optional location" fieldset's lat/lng inputs with `<LocationPicker ... />`. Keep the `place_name` `<Input>` inside the same fieldset, below the picker.
  - Simplify the Zod schema for coordinates: `latitude: z.number().min(-90).max(90).nullable()` and `longitude: z.number().min(-180).max(180).nullable()`, with the existing `superRefine` rule that they must be both set or both null. Drop the `optionalCoord` string helper, the `coordToString` helper, and the `Number(...)` coercion in `submit` since coords are already numbers.
  - Wire callbacks to `setValue` for `latitude`, `longitude`, `place_name`, `subject_name`, `category` with `{ shouldValidate: true, shouldDirty: true }`. Use `getValues` to read current state when the picker needs to reflect an edit-page initial value.
  - Edit-page hydration: `LocationPicker` reads its initial pin position from `defaultValues.latitude` / `defaultValues.longitude` on mount only. After mount, the picker's internal state evolves via user interaction; we do not try to keep the picker in two-way sync with form state (which would cause feedback loops via `setValue`).
- [`web/src/lib/env.ts`](../../web/src/lib/env.ts) — export `googleMapsApiKey` and `googleMapsMapId` from `import.meta.env.VITE_GOOGLE_MAPS_API_KEY` / `VITE_GOOGLE_MAPS_MAP_ID` (both `string | undefined`). Mirror the existing `apiBaseUrl` pattern.
- [`web/src/vite-env.d.ts`](../../web/src/vite-env.d.ts) — add `readonly VITE_GOOGLE_MAPS_API_KEY?: string;` and `readonly VITE_GOOGLE_MAPS_MAP_ID?: string;` next to the existing `VITE_*` vars.
- [`web/.env.example`](../../web/.env.example) — add `VITE_GOOGLE_MAPS_API_KEY=` and `VITE_GOOGLE_MAPS_MAP_ID=` with comments about enabling Maps JS + Places API (New), restricting the key to HTTP referrers, and creating a Map Style for the Map ID.
- Wrap `<ReviewCreatePage>` and `<ReviewEditPage>` (or hoist further to the route tree in [`web/src/main.tsx`](../../web/src/main.tsx) / app shell) with `<APIProvider apiKey={googleMapsApiKey}>`, gated on the key being set, so the Maps SDK loads exactly once per session.
- [`web/package.json`](../../web/package.json) — add `@vis.gl/react-google-maps` (latest) as a runtime dep. No types package required (TS types ship via `google.maps` ambient types from the lib).
- [`web/README.md`](../../web/README.md) — new "Maps & Places" section: required Google Cloud APIs (Maps JavaScript API + Places API (New)), creating a Map ID, HTTP-referrer key restrictions, what happens when the key or Map ID is unset, and a one-paragraph note on Google's [pricing](https://developers.google.com/maps/billing-and-pricing/pricing) (Maps JS ~$7 / 1k loads, Places Autocomplete (per-session) ~$2.83 / 1k after the $200/mo free credit). Recommend setting tight quota caps in Google Cloud Console.
- [`README.md`](../../README.md) (root) — one-line note in the env-vars section pointing to the new vars.
- [`AGENTS.md`](../../AGENTS.md) — append a "Lessons Learned" entry under 2026-05-07 about the Maps integration choice (vis.gl wrapper, PlaceAutocompleteElement over legacy Autocomplete, key-missing fallback).

---

## Form-state plumbing details

The current `ReviewForm` coerces lat/lng strings to numbers at submit time:

```typescript
const submit = handleSubmit(async (values) => {
  const lat = values.latitude && values.latitude.trim() ? Number(values.latitude) : null;
  const lon = values.longitude && values.longitude.trim() ? Number(values.longitude) : null;
  const place = values.place_name?.trim();
  await onSubmit({
    subject_name: values.subject_name.trim(),
    category: values.category.trim(),
    rating: values.rating,
    comment: values.comment.trim(),
    latitude: lat,
    longitude: lon,
    place_name: place ? place : null,
  });
});
```

Since users no longer type lat/lng, switch the schema to typed numbers and drop the string coercion. New `submit` becomes essentially a passthrough for `latitude` / `longitude`:

```typescript
const submit = handleSubmit(async (values) => {
  const place = values.place_name?.trim();
  await onSubmit({
    subject_name: values.subject_name.trim(),
    category: values.category.trim(),
    rating: values.rating,
    comment: values.comment.trim(),
    latitude: values.latitude,
    longitude: values.longitude,
    place_name: place ? place : null,
  });
});
```

`LocationPicker` writes coordinates via `setValue("latitude", lat)` / `setValue("longitude", lng)` (numbers, not strings).

### Behavior matrix

- **Pick from autocomplete:** writes `latitude`, `longitude`, `place_name` (formatted address or display name, truncated to 512 chars defensively), `subject_name` (place display name, truncated to 512), `category` (mapped from `place.types`, truncated to 256). Truncation is just a safety belt — Google rarely exceeds these — but it prevents a backend `400` on any pathological response.
- **Click on map:** writes `latitude`, `longitude`. Leaves text fields alone.
- **Drag pin:** writes `latitude`, `longitude`. Leaves text fields alone.
- **User edits any text field after a pick:** untouched (form state wins).
- **"Clear location" button:** sets `latitude` and `longitude` back to `null`, clears the autocomplete input, and removes the pin. `place_name`, `subject_name`, `category` are left as-is so the user can still keep a typed place label without coords.

---

## UX details

- Default map center on a fresh form: Athens, GR (`37.9838, 23.7275`). Default zoom 12. On the edit page, if the loaded review has coordinates, center on those and drop the pin there at zoom 15.
- Map height: `h-72 sm:h-80`, full-width inside the existing `Card`. Rounded corners + border to match the rest of the form.
- Autocomplete input styled to visually match `Input` (Tailwind class overrides on the underlying element). The input lives directly above the map.
- Below the map: a small one-line summary `Selected: <place_name or "—">  ·  <lat>, <lng>` and a `Clear location` button. Hidden when no pin is set.
- Show a small "Powered by Google" attribution under the map per Google ToS.
- When the API key is missing, render only the `place_name` input plus a small `text-muted-foreground` hint: "Map picker disabled — set `VITE_GOOGLE_MAPS_API_KEY` to enable place search."

---

## Tests

Tests run under Vitest + RTL. Mock `@vis.gl/react-google-maps` so we never hit the network in CI. Add:

- [`web/src/test/places.test.ts`](../../web/src/test/places.test.ts) — unit tests for `categoryFromPlaceTypes` (table-driven).
- [`web/src/test/LocationPicker.test.tsx`](../../web/src/test/LocationPicker.test.tsx) — verifies the component renders nothing when no API key is set, and that calling the mocked `onPlacePick` propagates the right payload (mount with a stubbed module that exposes a `__triggerPick` helper).
- [`web/src/test/ReviewForm.test.tsx`](../../web/src/test/ReviewForm.test.tsx) (new) — minimum happy-path:
  1. Renders without API key (no map / autocomplete shown), user fills required text fields and submits -> `onSubmit` called with `latitude: null`, `longitude: null`, `place_name: null` (proves the form still works without Maps).
  2. With Maps mocked, calling the picker's `onPlacePick` populates `latitude`, `longitude`, `place_name`, `subject_name`, `category` in the form state and submitting sends them to `onSubmit`.
  3. Clicking "Clear location" after a pick resets `latitude` / `longitude` to `null` and `onSubmit` then sends them as `null`.

**Mock strategy:** in `vi.mock("@vis.gl/react-google-maps", ...)`, expose `APIProvider`, `Map`, `AdvancedMarker` as pass-through `div`s and a fake `useMapsLibrary` returning `null`. Then expose a test-only "trigger" via the mocked `LocationPicker` component itself (or by mocking `web/src/components/LocationPicker.tsx` in the form test).

---

## Out of scope (call out for follow-ups)

- "Use my current location" via `navigator.geolocation` — easy add-on later.
- Reverse-geocoding map clicks to fill `place_name` — intentionally skipped to keep behavior predictable; can be added behind a flag later.
- Storing a Google `place_id` server-side — explicitly deferred to a follow-up phase. Adding it later is mechanical (new nullable column + migration, plumb through DTO/domain/row model, frontend sends it). Reviews created in this phase will permanently have `place_id = NULL`, which is acceptable for early users. Until then: edit-page autocomplete starts empty (the map + pin still reflect the saved coords), no live link back to Google for enrichment, and no cross-user dedup of the same place.

---

## Implementation todos

1. **deps_env** — Add `@vis.gl/react-google-maps` dep and wire `VITE_GOOGLE_MAPS_API_KEY` + `VITE_GOOGLE_MAPS_MAP_ID` through `.env.example`, `vite-env.d.ts`, and `src/lib/env.ts`.
2. **places_helper** — Create `web/src/lib/places.ts` with `categoryFromPlaceTypes` helper + unit tests.
3. **location_picker** — Build `web/src/components/LocationPicker.tsx` (Map + AdvancedMarker w/ Map-ID fallback to legacy Marker + imperatively-mounted PlaceAutocompleteElement, theme-aware `colorScheme`, loading/error states).
4. **api_provider** — Hoist `<APIProvider>` around `ReviewCreatePage` / `ReviewEditPage` (gated on the API key) so the Maps SDK loads once per session.
5. **wire_form** — Integrate `LocationPicker` into `ReviewForm.tsx`; remove the manual latitude/longitude inputs; simplify Zod schema to nullable numbers; `setValue` for `latitude`, `longitude`, `place_name`, `subject_name`, `category` on pick.
6. **tests** — Add Vitest tests: `places.test.ts`, `LocationPicker.test.tsx` (mocked Maps), `ReviewForm.test.tsx` (no-key + picker + clear-location paths).
7. **docs** — Update `web/README.md` (Maps & Places section), root `README.md` env block, and append `AGENTS.md` Lessons Learned entry.
8. **verify** — Run `make web-test`, `make web-lint`, `make web-build`, and `go test ./...` to ensure no regressions.

---

## Verification

After implementation:

1. `make web-test` (Vitest + RTL) — all green.
2. `make web-lint` and `make web-build` — no new warnings.
3. Manual smoke: with key set, search "Mama Roux Athens" -> form fields populate, submit creates a review with non-null lat/lng. With key unset, the form ships without coordinates and the submission still succeeds.
4. `go test ./... -coverprofile=coverage.out` from the repo root — should be unaffected; verify coverage does not drop.
5. Update `web/README.md`, root `README.md`, `web/.env.example`, and append a `Lessons Learned` line to [`AGENTS.md`](../../AGENTS.md) per the agent workflow.
