package subject

import (
	"errors"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestProviderRegistry(t *testing.T) {
	t.Parallel()

	placeRules := ProviderRulesForType(SubjectTypePlace)
	require.Len(t, placeRules, 1)
	require.Equal(t, ProviderGoogleMaps, placeRules[0].Provider)

	mediaRules := ProviderRulesForType(SubjectTypeMedia)
	require.Len(t, mediaRules, 1)
	require.Equal(t, ProviderURI, mediaRules[0].Provider)
}

func TestRenderProviderURL(t *testing.T) {
	t.Parallel()

	lat := 37.9838
	lng := 23.7275
	placeAttrs, err := NewPlaceAttributes(&lat, &lng, "Athens")
	require.NoError(t, err)

	placeRef, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	placeURL, err := RenderProviderURL(SubjectTypePlace, placeRef, placeAttrs)
	require.NoError(t, err)
	require.Equal(t, "https://www.google.com/maps/?api=1&query=37.9838,23.7275&query_place_id=ChIJN1t_tDeuEmsRUsoyG83frY4", placeURL)

	mediaRef, err := NewExternalRef(SubjectTypeMedia, "uri", "https://www.imdb.com/title/tt0133093/")
	require.NoError(t, err)

	mediaAttrs, err := NewMediaAttributes(nil)
	require.NoError(t, err)

	mediaURL, err := RenderProviderURL(SubjectTypeMedia, mediaRef, mediaAttrs)
	require.NoError(t, err)
	require.Equal(t, "https://www.imdb.com/title/tt0133093", mediaURL)
}

func TestRenderProviderURL_PlaceSupportsPointerAttributes(t *testing.T) {
	t.Parallel()

	lat := 37.9838
	lng := 23.7275
	attrs, err := NewPlaceAttributes(&lat, &lng, "Athens")
	require.NoError(t, err)

	ref, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	url, err := RenderProviderURL(SubjectTypePlace, ref, &attrs)
	require.NoError(t, err)
	require.Equal(t, "https://www.google.com/maps/?api=1&query=37.9838,23.7275&query_place_id=ChIJN1t_tDeuEmsRUsoyG83frY4", url)
}

func TestRenderProviderURL_PlaceValidationErrors(t *testing.T) {
	t.Parallel()

	ref, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	mediaAttrs, err := NewMediaAttributes(nil)
	require.NoError(t, err)

	_, err = RenderProviderURL(SubjectTypePlace, ref, mediaAttrs)
	require.Error(t, err)
	var validationErr *domain.ValidationError
	require.True(t, errors.As(err, &validationErr))
	require.Equal(t, "place attributes are required for place provider URL", validationErr.Message)

	_, err = RenderProviderURL(SubjectTypePlace, ref, PlaceAttributes{})
	require.Error(t, err)
	require.True(t, errors.As(err, &validationErr))
	require.Equal(t, "latitude and longitude are required for place provider URL", validationErr.Message)
}

func TestRenderProviderURL_RejectsDisallowedProvider(t *testing.T) {
	t.Parallel()

	lat := 37.9838
	lng := 23.7275
	placeAttrs, err := NewPlaceAttributes(&lat, &lng, "Athens")
	require.NoError(t, err)

	// Build an invalid combo explicitly to exercise the provider-rule miss path.
	ref := ExternalRef{
		provider:   ProviderURI,
		externalID: "https://example.com/place",
	}

	_, err = RenderProviderURL(SubjectTypePlace, ref, placeAttrs)
	require.Error(t, err)
	var validationErr *domain.ValidationError
	require.True(t, errors.As(err, &validationErr))
	require.Equal(t, "provider uri is not allowed for type place", validationErr.Message)
}
