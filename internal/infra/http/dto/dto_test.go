package dto

import (
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

var dtoValidate = validator.New()

func TestErrorResponse_fields(t *testing.T) {
	e := ErrorResponse{Code: "c", Message: "m", Details: []FieldError{{Field: "f", Message: "x"}}}
	require.Equal(t, "c", e.Code)
}

func TestPaginatedResponse_generic(t *testing.T) {
	p := PaginatedResponse[string]{Items: []string{"a"}, Total: 1, Page: 1, PerPage: 20, TotalPages: 1}
	require.Len(t, p.Items, 1)
}

func TestLoginResponse_shape(t *testing.T) {
	l := LoginResponse{AccessToken: "t", ExpiresAt: time.Now(), User: UserPublic{ID: "i", Username: "u", DisplayName: "d"}}
	require.Equal(t, "t", l.AccessToken)
}

func TestCreateReviewRequest_subjectRequired(t *testing.T) {
	t.Run("missing subject fails validation", func(t *testing.T) {
		req := CreateReviewRequest{Rating: 4, Comment: "c"}
		err := dtoValidate.Struct(req)
		require.Error(t, err)
	})
	t.Run("with subject ok", func(t *testing.T) {
		req := CreateReviewRequest{
			Rating:  4,
			Comment: "c",
			Subject: &SubjectRequest{Type: "place", DisplayName: "d"},
		}
		require.NoError(t, dtoValidate.Struct(req))
	})
}
