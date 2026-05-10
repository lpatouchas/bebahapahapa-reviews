package httpserver

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/auth"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	domainuser "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/middleware"
)

func registerAuthRoutes(r chi.Router, svc auth.Service) {
	r.Post("/auth/signup", signup(svc))
	r.Post("/auth/login", login(svc))
	r.With(middleware.BearerAuth(svc)).Post("/auth/logout", logout())
}

// signup creates a user account.
//
// @Summary Sign up
// @Description Creates a new user account and returns basic user information.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body SignupRequest true "Signup payload"
// @Success 201 {object} SignupResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 422 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/signup [post]
func signup(svc auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.SignupRequest
		if err := decodeJSON(w, r, &req); err != nil {
			return
		}
		u, err := svc.Signup(r.Context(), req.Username, req.Email, req.Password, req.DisplayName)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		respondJSON(w, http.StatusCreated, signupResponseFromDomain(u))
	}
}

// login authenticates a user with email and password.
//
// @Summary Log in
// @Description Authenticates credentials and returns a JWT access token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login payload"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func login(svc auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.LoginRequest
		if err := decodeJSON(w, r, &req); err != nil {
			return
		}
		tok, exp, u, err := svc.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			handleLoginError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, loginResponseFromDomain(tok, exp, u))
	}
}

// logout invalidates the current authentication context.
//
// @Summary Log out
// @Description Ends the current authenticated session.
// @Tags auth
// @Security BearerAuth
// @Success 204 {string} string "No Content"
// @Failure 401 {object} ErrorResponse
// @Router /auth/logout [post]
func logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleLoginError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrUnauthorized) {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid email or password")
		return
	}
	mapServiceError(w, err)
}

func signupResponseFromDomain(u *domainuser.User) dto.SignupResponse {
	return dto.SignupResponse{
		ID:          u.ID.String(),
		Username:    u.Username,
		DisplayName: u.DisplayName,
	}
}

func loginResponseFromDomain(token string, expiresAt time.Time, u *domainuser.User) dto.LoginResponse {
	return dto.LoginResponse{
		AccessToken: token,
		ExpiresAt:   expiresAt,
		User: dto.UserPublic{
			ID:          u.ID.String(),
			Username:    u.Username,
			DisplayName: u.DisplayName,
		},
	}
}
