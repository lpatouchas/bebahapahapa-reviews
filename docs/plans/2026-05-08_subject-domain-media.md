# Subject domain — Phase 2 (media) addendum

**Date:** 2026-05-09  
**Status:** Implemented on branch `feature/subject-phase-2-media` (pending merge approval)  
**Parent plan:** [Place / review grouping (subjects)](2026-05-08_place-review-grouping.md) — Phase 2

## Scope delivered

- **2.1 Backend (`media` + `(media, uri)`):** Already present on `main` before this branch (`SubjectTypeMedia`, `MediaAttributes`, provider registry, Postgres JSONB, HTTP subject factory). Verified with `go test ./...`.
- **2.2 Frontend Media editor:** `web/src/components/MediaEditor.tsx` — URL, title, optional year and category; raw URL sent as `external_ref` `{ provider: uri, external_id }` for server canonicalization. `SubjectPicker` Place/Media tabs; switching tabs resets subject shape. `ReviewForm` uses a Zod **union** (not `discriminatedUnion`) of place vs media subjects because `.superRefine` wraps schemas as `ZodEffects`. `reviewToDefaultSubjectInput` hydrates media edits including optional `year`.
- **2.3 Presentation:** Review detail wraps media `provider_url` CTA in an **External link** card; list cards omit empty category badges; `Film` icon / related-copy behavior unchanged from earlier work.
- **2.4 Docs:** This file; root `README.md`; `web/README.md`; `AGENTS.md` Plans + Lessons Learned.

## Verification

- `go test ./...`
- `cd web && npm test && npm run build`

## Approval

Awaiting maintainer: **`approve 2.4`** (Phase 2 closeout).
