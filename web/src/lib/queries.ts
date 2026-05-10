import { apiFetch } from "@/lib/api";
import type {
  CreateReviewRequest,
  PaginatedResponse,
  ReviewResponse,
  UpdateReviewRequest,
  UserResponse,
} from "@/types/api";

export interface PageQuery {
  page?: number;
  perPage?: number;
}

export type ReviewsListParams = PageQuery & {
  category?: string;
  subject_id?: string;
  exclude_review_id?: string;
};

export const queryKeys = {
  reviews: (params: ReviewsListParams = {}) => ["reviews", params] as const,
  review: (id: string) => ["review", id] as const,
  users: (params: PageQuery = {}) => ["users", params] as const,
  user: (id: string) => ["user", id] as const,
  reviewsByUser: (id: string, params: PageQuery = {}) =>
    ["reviewsByUser", id, params] as const,
};

export function fetchReviews(params: ReviewsListParams = {}) {
  return apiFetch<PaginatedResponse<ReviewResponse>>("/api/v1/reviews", {
    query: {
      page: params.page ?? 1,
      per_page: params.perPage ?? 20,
      category: params.category,
      subject_id: params.subject_id,
      exclude_review_id: params.exclude_review_id,
    },
  });
}

export function fetchReview(id: string) {
  return apiFetch<ReviewResponse>(`/api/v1/reviews/${id}`);
}

export function createReview(input: CreateReviewRequest) {
  return apiFetch<ReviewResponse>("/api/v1/reviews", {
    method: "POST",
    json: input,
  });
}

export function updateReview(id: string, input: UpdateReviewRequest) {
  return apiFetch<ReviewResponse>(`/api/v1/reviews/${id}`, {
    method: "PUT",
    json: input,
  });
}

export function deleteReview(id: string) {
  return apiFetch<void>(`/api/v1/reviews/${id}`, { method: "DELETE" });
}

export function fetchUsers(params: PageQuery = {}) {
  return apiFetch<PaginatedResponse<UserResponse>>("/api/v1/users", {
    query: {
      page: params.page ?? 1,
      per_page: params.perPage ?? 20,
    },
  });
}

export function fetchUser(id: string) {
  return apiFetch<UserResponse>(`/api/v1/users/${id}`);
}

export function fetchReviewsByUser(id: string, params: PageQuery = {}) {
  return apiFetch<PaginatedResponse<ReviewResponse>>(
    `/api/v1/users/${id}/reviews`,
    {
      query: {
        page: params.page ?? 1,
        per_page: params.perPage ?? 20,
      },
    },
  );
}
