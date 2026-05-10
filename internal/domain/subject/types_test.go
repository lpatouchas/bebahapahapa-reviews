package subject

import (
	"errors"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestNewType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantType  SubjectType
		wantError string
	}{
		{
			name:     "accepts place",
			input:    "place",
			wantType: SubjectTypePlace,
		},
		{
			name:      "rejects empty",
			input:     "",
			wantError: "type is required",
		},
		{
			name:      "rejects whitespace",
			input:     "   ",
			wantError: "type is required",
		},
		{
			name:      "rejects unknown value",
			input:     "venue",
			wantError: "type must be one of: place, media",
		},
		{
			name:      "rejects case mismatch",
			input:     "Place",
			wantError: "type must be one of: place, media",
		},
		{
			name:     "accepts media",
			input:    "media",
			wantType: SubjectTypeMedia,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewType(tc.input)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, tc.wantType, got)
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}

func TestNewProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		input        string
		wantProvider Provider
		wantError    string
	}{
		{
			name:         "accepts google maps",
			input:        "google_maps",
			wantProvider: ProviderGoogleMaps,
		},
		{
			name:         "accepts uri",
			input:        "uri",
			wantProvider: ProviderURI,
		},
		{
			name:      "rejects unknown provider",
			input:     "spotify",
			wantError: "provider must be one of: google_maps, uri",
		},
		{
			name:      "rejects empty provider",
			input:     "",
			wantError: "provider is required",
		},
		{
			name:      "rejects whitespace provider",
			input:     "  ",
			wantError: "provider is required",
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewProvider(tc.input)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, tc.wantProvider, got)
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}
