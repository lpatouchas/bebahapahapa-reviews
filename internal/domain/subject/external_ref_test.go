package subject

import (
	"errors"
	"strings"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestNewExternalRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		subjectType    SubjectType
		provider       string
		externalID     string
		wantProvider   Provider
		wantExternalID string
		wantError      string
	}{
		{
			name:           "accepts place google maps",
			subjectType:    SubjectTypePlace,
			provider:       "google_maps",
			externalID:     "ChIJN1t_tDeuEmsRUsoyG83frY4",
			wantProvider:   ProviderGoogleMaps,
			wantExternalID: "ChIJN1t_tDeuEmsRUsoyG83frY4",
		},
		{
			name:           "accepts media uri and canonicalizes",
			subjectType:    SubjectTypeMedia,
			provider:       "uri",
			externalID:     "https://www.imdb.com/title/tt0133093/?utm_source=abc",
			wantProvider:   ProviderURI,
			wantExternalID: "https://www.imdb.com/title/tt0133093",
		},
		{
			name:        "rejects place uri combination",
			subjectType: SubjectTypePlace,
			provider:    "uri",
			externalID:  "https://maps.google.com/?q=athens",
			wantError:   "provider uri is not allowed for type place",
		},
		{
			name:        "rejects media google maps combination",
			subjectType: SubjectTypeMedia,
			provider:    "google_maps",
			externalID:  "ChIJN1t_tDeuEmsRUsoyG83frY4",
			wantError:   "provider google_maps is not allowed for type media",
		},
		{
			name:           "sanitizes non uri external id",
			subjectType:    SubjectTypePlace,
			provider:       "google_maps",
			externalID:     " <b>place-id</b> ",
			wantProvider:   ProviderGoogleMaps,
			wantExternalID: "place-id",
		},
		{
			name:        "rejects unknown provider",
			subjectType: SubjectTypePlace,
			provider:    "unknown",
			externalID:  "abc",
			wantError:   "provider must be one of: google_maps, uri",
		},
		{
			name:        "rejects invalid uri external id",
			subjectType: SubjectTypeMedia,
			provider:    "uri",
			externalID:  "https:///missing-host",
			wantError:   "url is invalid",
		},
		{
			name:        "rejects empty external id",
			subjectType: SubjectTypePlace,
			provider:    "google_maps",
			externalID:  "   ",
			wantError:   "external_id is required",
		},
		{
			name:        "rejects non uri over max length",
			subjectType: SubjectTypePlace,
			provider:    "google_maps",
			externalID:  strings.Repeat("a", 257),
			wantError:   "external_id must be at most 256 characters",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewExternalRef(tc.subjectType, tc.provider, tc.externalID)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, tc.wantProvider, got.Provider())
				require.Equal(t, tc.wantExternalID, got.ExternalID())
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}
