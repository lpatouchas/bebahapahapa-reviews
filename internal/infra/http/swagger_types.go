package httpserver

import "github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"

type SignupRequest = dto.SignupRequest
type LoginRequest = dto.LoginRequest
type CreateReviewRequest = dto.CreateReviewRequest
type UpdateReviewRequest = dto.UpdateReviewRequest
type SubjectRequest = dto.SubjectRequest
type SubjectResponse = dto.SubjectResponse
type ExternalRefRequest = dto.ExternalRefRequest
type ExternalRefResponse = dto.ExternalRefResponse

type SignupResponse = dto.SignupResponse
type LoginResponse = dto.LoginResponse
type ReviewResponse = dto.ReviewResponse
type UserResponse = dto.UserResponse
type ErrorResponse = dto.ErrorResponse
type HealthResponse = dto.HealthResponse
type PaginatedReviewResponse = dto.PaginatedReviewResponse
type PaginatedUserResponse = dto.PaginatedUserResponse
