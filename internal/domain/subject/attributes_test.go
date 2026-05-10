package subject

import (
	"errors"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestNewPlaceAttributes(t *testing.T) {
	t.Parallel()

	lat := 37.9838
	lng := 23.7275
	badLat := 95.0
	badLng := 200.0

	tests := []struct {
		name      string
		lat       *float64
		lng       *float64
		address   string
		wantError string
	}{
		{
			name:    "accepts valid coordinates and sanitizes address",
			lat:     &lat,
			lng:     &lng,
			address: " <b>Athens</b> ",
		},
		{
			name:    "accepts both coordinates omitted",
			lat:     nil,
			lng:     nil,
			address: "Athens",
		},
		{
			name:      "rejects out of range latitude",
			lat:       &badLat,
			lng:       &lng,
			address:   "Athens",
			wantError: "latitude must be between -90 and 90",
		},
		{
			name:      "rejects out of range longitude",
			lat:       &lat,
			lng:       &badLng,
			address:   "Athens",
			wantError: "longitude must be between -180 and 180",
		},
		{
			name:      "rejects missing longitude",
			lat:       &lat,
			lng:       nil,
			address:   "Athens",
			wantError: "latitude and longitude must both be set or both omitted",
		},
		{
			name:      "rejects missing latitude",
			lat:       nil,
			lng:       &lng,
			address:   "Athens",
			wantError: "latitude and longitude must both be set or both omitted",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewPlaceAttributes(tc.lat, tc.lng, tc.address)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, "Athens", got.Address())
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}

func TestNewMediaAttributes(t *testing.T) {
	t.Parallel()

	validYear := 1999
	invalidYear := -1

	tests := []struct {
		name      string
		year      *int
		wantYear  *int
		wantError string
	}{
		{
			name:     "accepts nil year",
			year:     nil,
			wantYear: nil,
		},
		{
			name:     "accepts non negative year",
			year:     &validYear,
			wantYear: &validYear,
		},
		{
			name:      "rejects negative year",
			year:      &invalidYear,
			wantError: "year must be greater than or equal to 0",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewMediaAttributes(tc.year)
			if tc.wantError == "" {
				require.NoError(t, err)
				if tc.wantYear == nil {
					require.Nil(t, got.Year())
				} else {
					require.NotNil(t, got.Year())
					require.Equal(t, *tc.wantYear, *got.Year())
				}
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}

func TestAttributesMarkerMethods(t *testing.T) {
	t.Parallel()

	place := PlaceAttributes{}
	place.subjectAttributes()

	media := MediaAttributes{}
	media.subjectAttributes()
}
