package subject

import (
	"errors"
	"strings"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestNewCategory(t *testing.T) {
	t.Parallel()

	tooLong := strings.Repeat("a", 257)

	tests := []struct {
		name      string
		input     string
		want      Category
		wantError string
	}{
		{
			name:  "sanitizes html",
			input: "<b>restaurant</b>",
			want:  Category("restaurant"),
		},
		{
			name:  "allows blank value",
			input: "   ",
			want:  Category(""),
		},
		{
			name:  "keeps plain text angle brackets",
			input: "2 < 3 and 5 > 4",
			want:  Category("2 < 3 and 5 > 4"),
		},
		{
			name:      "rejects over max length",
			input:     tooLong,
			wantError: "category must be at most 256 characters",
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewCategory(tc.input)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}

func TestCategoryString(t *testing.T) {
	t.Parallel()

	category := Category("restaurant")
	require.Equal(t, "restaurant", category.String())
}
