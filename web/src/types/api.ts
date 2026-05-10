export interface UserPublic {
  id: string;
  username: string;
  display_name: string;
}

export interface UserResponse {
  id: string;
  username: string;
  email: string;
  display_name: string;
}

export interface LoginResponse {
  access_token: string;
  expires_at: string;
  user: UserPublic;
}

export type SignupResponse = UserPublic;

/** Provider + opaque id as returned by the API (e.g. google_maps + place id, uri + canonical URL). */
export interface ExternalRef {
  provider: string;
  external_id: string;
}

/** Place tab attributes (maps / geocoding). */
export interface PlaceAttributes {
  latitude?: number | null;
  longitude?: number | null;
  address?: string;
}

/** Media tab attributes (Phase 2 UI; types are ready for API payloads). */
export interface MediaAttributes {
  year?: number | null;
}

/** Canonical subject row returned on review responses when hydrated. */
export interface Subject {
  id: string;
  type: string;
  display_name: string;
  category: string;
  external_ref?: ExternalRef | null;
  attributes: Record<string, unknown>;
  provider_url?: string | null;
  created_at: string;
  updated_at: string;
}

/** Embedded subject on create/update (mirrors HTTP SubjectRequest). */
export interface SubjectInput {
  type: string;
  display_name: string;
  category?: string;
  external_ref?: ExternalRef;
  place?: PlaceAttributes;
  media?: MediaAttributes;
}

/** API review row: subject-first (Phase 1.13+). */
export interface ReviewResponse {
  id: string;
  user_id: string;
  subject_id: string;
  rating: number;
  comment: string;
  metadata?: string | null;
  subject: Subject;
  subject_reviews_total: number;
  created_at: string;
  updated_at: string;
}

/** SPA create/update body: embedded `subject` required. */
export interface CreateReviewRequest {
  rating: number;
  comment: string;
  subject: SubjectInput;
}

export type UpdateReviewRequest = CreateReviewRequest;

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

export interface FieldError {
  field: string;
  message: string;
}

export interface ErrorResponse {
  code: string;
  message: string;
  details?: FieldError[];
}
