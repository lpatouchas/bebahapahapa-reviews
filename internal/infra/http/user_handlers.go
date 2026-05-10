package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	appuser "github.com/lpatouchas/bebahapahapa-reviews/internal/app/user"
)

func registerUserRoutes(r chi.Router, svc appuser.Service) {
	r.Get("/users", listUsers(svc))
	r.Get("/users/{id}", getUser(svc))
}

// listUsers returns paginated users.
//
// @Summary List users
// @Description Returns a paginated list of users.
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Page size" default(20)
// @Success 200 {object} PaginatedUserResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users [get]
func listUsers(svc appuser.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := pageParamsFromRequest(r)
		res, err := svc.ListUsers(r.Context(), params)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, paginatedResponse(res, userToDTO))
	}
}

// getUser returns a user by id.
//
// @Summary Get user
// @Description Returns a single user by id.
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID (UUID)"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users/{id} [get]
func getUser(svc appuser.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := requireUUIDParam(w, r, "id", "invalid user id")
		if !ok {
			return
		}
		u, err := svc.GetUser(r.Context(), id)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, userToDTO(u))
	}
}
