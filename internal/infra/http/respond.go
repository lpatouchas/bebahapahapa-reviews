package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, code string, message string, details ...dto.FieldError) {
	resp := dto.ErrorResponse{Code: code, Message: message}
	if len(details) > 0 {
		resp.Details = details
	}
	respondJSON(w, status, resp)
}

func mapServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		respondError(w, http.StatusGatewayTimeout, "GATEWAY_TIMEOUT", "Request timed out")
	case errors.Is(err, domain.ErrNotFound):
		respondError(w, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, domain.ErrForbidden):
		respondError(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission")
	case errors.Is(err, domain.ErrAlreadyExists):
		respondError(w, http.StatusConflict, "CONFLICT", "Resource already exists")
	case errors.Is(err, domain.ErrUnauthorized):
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid token")
	default:
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			respondError(w, http.StatusUnprocessableEntity, "INVALID_ENTITY", ve.Message)
			return
		}
		slog.Error("unexpected error", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}

func mapValidationErrors(w http.ResponseWriter, err error) {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		details := make([]dto.FieldError, 0, len(verrs))
		for _, fe := range verrs {
			details = append(details, dto.FieldError{Field: fe.Field(), Message: fe.Error()})
		}
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Request validation failed", details...)
		return
	}
	respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Request validation failed")
}
