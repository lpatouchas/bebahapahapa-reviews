package httpserver

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	appreview "github.com/lpatouchas/bebahapahapa-reviews/internal/app/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	domainreview "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func registerReviewRoutes(r chi.Router, svc appreview.Service, views appreview.ViewService) {
	r.Get("/reviews", listReviews(views))
	r.Post("/reviews", createReview(svc, views))
	r.Get("/reviews/{id}", getReview(views))
	r.Put("/reviews/{id}", updateReview(svc, views))
	r.Delete("/reviews/{id}", deleteReview(svc))
}

func parseSubjectListQuery(r *http.Request) (subjectID *uuid.UUID, excludeID *uuid.UUID, err error) {
	q := r.URL.Query()
	s := q.Get("subject_id")
	if s == "" {
		return nil, nil, nil
	}
	sid, err := uuid.Parse(s)
	if err != nil {
		return nil, nil, err
	}
	subjectID = &sid
	if ex := q.Get("exclude_review_id"); ex != "" {
		eid, err := uuid.Parse(ex)
		if err != nil {
			return nil, nil, err
		}
		excludeID = &eid
	}
	return subjectID, excludeID, nil
}

// listReviews returns paginated reviews, optionally filtered by category or scoped to a subject.
//
// @Summary List reviews
// @Description Returns a paginated list of reviews. Optionally filter by category, or list by subject_id.
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Page size" default(20)
// @Param category query string false "Review category filter"
// @Param subject_id query string false "Filter to reviews for this subject (UUID)"
// @Param exclude_review_id query string false "Exclude a review id from the subject-scoped list (UUID)"
// @Success 200 {object} PaginatedReviewResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/reviews [get]
func listReviews(views appreview.ViewService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subjectID, excludeID, err := parseSubjectListQuery(r)
		if err != nil {
			respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid subject_id or exclude_review_id")
			return
		}
		params := domainreview.ListParams{PageParams: pageParamsFromRequest(r), Category: r.URL.Query().Get("category")}
		var res domain.PagedResult[appreview.ReviewView]
		if subjectID != nil {
			res, err = views.ListBySubject(r.Context(), *subjectID, excludeID, params.PageParams)
		} else {
			res, err = views.List(r.Context(), params)
		}
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, paginatedResponse(res, reviewViewToDTO))
	}
}

// listReviewsByUser returns paginated reviews for a specific user.
//
// @Summary List reviews by user
// @Description Returns a paginated list of reviews authored by the user.
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID (UUID)"
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Page size" default(20)
// @Success 200 {object} PaginatedReviewResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users/{id}/reviews [get]
func listReviewsByUser(views appreview.ViewService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := requireUUIDParam(w, r, "id", "invalid user id")
		if !ok {
			return
		}
		params := pageParamsFromRequest(r)
		res, err := views.ListByUser(r.Context(), uid, params)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, paginatedResponse(res, reviewViewToDTO))
	}
}

// createReview creates a review for the authenticated user.
//
// @Summary Create review
// @Description Creates a new review with an embedded subject payload.
// @Tags reviews
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateReviewRequest true "Review payload"
// @Success 201 {object} ReviewResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 422 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/reviews [post]
func createReview(svc appreview.Service, views appreview.ViewService) http.HandlerFunc {
	rf := reviewFactory{}
	sf := subjectFactory{}
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := requireUserID(w, r)
		if !ok {
			return
		}
		var req dto.CreateReviewRequest
		if err := decodeJSON(w, r, &req); err != nil {
			return
		}
		now := time.Now().UTC()
		inp, e := sf.SubjectInputFromDTO(req.Subject)
		if e != nil {
			mapServiceError(w, e)
			return
		}
		subIn := inp
		rev, err := rf.FromCreateRequest(uid, req, now)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		out, err := svc.CreateReview(r.Context(), rev, &subIn)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		v, err := views.Get(r.Context(), out.ID())
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusCreated, reviewViewToDTO(v))
	}
}

// getReview returns a single review by id.
//
// @Summary Get review
// @Description Returns a review by its id.
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param id path string true "Review ID (UUID)"
// @Success 200 {object} ReviewResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/reviews/{id} [get]
func getReview(views appreview.ViewService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := requireUUIDParam(w, r, "id", "invalid review id")
		if !ok {
			return
		}
		v, err := views.Get(r.Context(), id)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, reviewViewToDTO(v))
	}
}

// updateReview updates a review owned by the authenticated user.
//
// @Summary Update review
// @Description Updates an existing review.
// @Tags reviews
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Review ID (UUID)"
// @Param request body UpdateReviewRequest true "Updated review payload"
// @Success 200 {object} ReviewResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 422 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/reviews/{id} [put]
func updateReview(svc appreview.Service, views appreview.ViewService) http.HandlerFunc {
	rf := reviewFactory{}
	sf := subjectFactory{}
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := requireUserID(w, r)
		if !ok {
			return
		}
		id, ok := requireUUIDParam(w, r, "id", "invalid review id")
		if !ok {
			return
		}
		var req dto.UpdateReviewRequest
		if err := decodeJSON(w, r, &req); err != nil {
			return
		}
		now := time.Now().UTC()
		inp, e := sf.SubjectInputFromDTO(req.Subject)
		if e != nil {
			mapServiceError(w, e)
			return
		}
		subIn := inp
		rev, err := rf.FromUpdateRequest(id, uid, req, now)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		out, err := svc.UpdateReview(r.Context(), uid, rev, &subIn)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		v, err := views.Get(r.Context(), out.ID())
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, reviewViewToDTO(v))
	}
}

// deleteReview removes a review owned by the authenticated user.
//
// @Summary Delete review
// @Description Deletes a review by id.
// @Tags reviews
// @Security BearerAuth
// @Param id path string true "Review ID (UUID)"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/reviews/{id} [delete]
func deleteReview(svc appreview.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := requireUserID(w, r)
		if !ok {
			return
		}
		id, ok := requireUUIDParam(w, r, "id", "invalid review id")
		if !ok {
			return
		}
		if err := svc.DeleteReview(r.Context(), uid, id); err != nil {
			mapServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
