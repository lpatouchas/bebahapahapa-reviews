/**
 * Compile-time fixtures for ReviewResponse (subject-first API).
 * Checked by `npm run build` / `tsc -b` (see tsconfig.app include).
 */
import type { ReviewResponse, Subject } from "./api";

const _subject: Subject = {
  id: "550e8400-e29b-41d4-a716-446655440000",
  type: "place",
  display_name: "Mama Roux",
  category: "restaurant",
  external_ref: { provider: "google_maps", external_id: "ChIJx" },
  attributes: { latitude: 37.98, longitude: 23.72, address: "Athens" },
  provider_url:
    "https://www.google.com/maps/?api=1&query=37.98,23.72&query_place_id=ChIJx",
  created_at: "2026-01-01T00:00:00.000Z",
  updated_at: "2026-01-01T00:00:00.000Z",
};

const _review: ReviewResponse = {
  id: "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13",
  user_id: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14",
  subject_id: "550e8400-e29b-41d4-a716-446655440000",
  rating: 5,
  comment: "Great",
  created_at: "2026-01-01T00:00:00.000Z",
  updated_at: "2026-01-01T00:00:00.000Z",
  subject: _subject,
  subject_reviews_total: 3,
};

void _review;
