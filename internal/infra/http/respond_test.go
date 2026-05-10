package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
	"github.com/stretchr/testify/require"
)

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, 200, map[string]string{"a": "b"})
	require.Equal(t, 200, w.Code)
}

func TestRespondJSON_nil(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, 204, nil)
	require.Equal(t, 204, w.Code)
}

func TestRespondError_withDetails(t *testing.T) {
	w := httptest.NewRecorder()
	respondError(w, 400, "VALIDATION_ERROR", "bad", dto.FieldError{Field: "f", Message: "m"})
	require.Equal(t, 400, w.Code)
}

func TestMapServiceError(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrNotFound, 404, "NOT_FOUND"},
		{domain.ErrForbidden, 403, "FORBIDDEN"},
		{domain.ErrAlreadyExists, 409, "CONFLICT"},
		{domain.ErrUnauthorized, 401, "UNAUTHORIZED"},
		{&domain.ValidationError{Message: "x"}, 422, "INVALID_ENTITY"},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		mapServiceError(w, tc.err)
		require.Equal(t, tc.status, w.Code, tc.err.Error())
		var body dto.ErrorResponse
		require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
		require.Equal(t, tc.code, body.Code)
	}
}

func TestMapServiceError_internal(t *testing.T) {
	w := httptest.NewRecorder()
	mapServiceError(w, errors.New("boom"))
	require.Equal(t, 500, w.Code)
}

func TestMapServiceError_deadline(t *testing.T) {
	w := httptest.NewRecorder()
	mapServiceError(w, context.DeadlineExceeded)
	require.Equal(t, 504, w.Code)
}

func TestMapValidationErrors_struct(t *testing.T) {
	type X struct {
		A string `validate:"required"`
	}
	w := httptest.NewRecorder()
	err := validate.Struct(&X{})
	require.Error(t, err)
	mapValidationErrors(w, err)
	require.Equal(t, 400, w.Code)
}

func TestMapValidationErrors_nonValidator(t *testing.T) {
	w := httptest.NewRecorder()
	mapValidationErrors(w, errors.New("x"))
	require.Equal(t, 400, w.Code)
}
