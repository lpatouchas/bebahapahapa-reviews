package subject

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestSubjectBuilder_PlaceWithExternalRef(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	lat := 37.9838
	lng := 23.7275
	attrs, err := NewPlaceAttributes(&lat, &lng, "Athens")
	require.NoError(t, err)

	ref, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	cat, err := NewCategory("restaurant")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("  Mama Roux  ").
		Category(cat).
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now)

	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, s.ID())
	require.Equal(t, SubjectTypePlace, s.Type())
	require.Equal(t, "Mama Roux", s.DisplayName())
	require.Equal(t, cat, s.Category())
	require.NotNil(t, s.ExternalRef())
	require.Equal(t, ProviderGoogleMaps, s.ExternalRef().Provider())
	require.Equal(t, attrs.Address(), s.Attributes().(PlaceAttributes).Address())

	url, ok := s.ProviderURL()
	require.True(t, ok)
	require.Equal(t, "https://www.google.com/maps/?api=1&query=37.9838,23.7275&query_place_id=ChIJN1t_tDeuEmsRUsoyG83frY4", url)
}

func TestSubjectBuilder_PlaceWithoutExternalRef(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	lat := 40.0
	lng := -74.0
	attrs, err := NewPlaceAttributes(&lat, &lng, "")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("Free pin").
		Attributes(attrs).
		Build(now)

	require.NoError(t, err)
	require.Nil(t, s.ExternalRef())

	_, ok := s.ProviderURL()
	require.False(t, ok)
}

func TestSubjectBuilder_PlaceFullAttributes(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	lat := 1.0
	lng := 2.0
	attrs, err := NewPlaceAttributes(&lat, &lng, "  Main St  ")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("Spot").
		Attributes(attrs).
		Build(now)

	require.NoError(t, err)
	pa := s.Attributes().(PlaceAttributes)
	require.Equal(t, "Main St", pa.Address())
	require.InDelta(t, 1.0, *pa.Latitude(), 1e-9)
	require.InDelta(t, 2.0, *pa.Longitude(), 1e-9)
}

func TestSubjectBuilder_MediaURIProviderURL(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	attrs, err := NewMediaAttributes(nil)
	require.NoError(t, err)

	ref, err := NewExternalRef(SubjectTypeMedia, "uri", "https://www.imdb.com/title/tt0133093/?utm_source=x")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypeMedia).
		DisplayName("The Matrix").
		Attributes(attrs).
		ExternalRef(&ref).
		Build(now)

	require.NoError(t, err)

	url, ok := s.ProviderURL()
	require.True(t, ok)
	require.Equal(t, "https://www.imdb.com/title/tt0133093", url)
}

func TestSubjectBuilder_TypeRequired(t *testing.T) {
	t.Parallel()

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		DisplayName("Name").
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "type is required", v.Message)
}

func TestSubjectBuilder_ExternalRefNilWithoutPriorSet(t *testing.T) {
	t.Parallel()

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("Plain").
		ExternalRef(nil).
		Attributes(attrs).
		Build(time.Now())
	require.NoError(t, err)
	require.Nil(t, s.ExternalRef())
}

func TestSubjectBuilder_RejectsMissingDisplayName(t *testing.T) {
	t.Parallel()

	lat := 0.0
	lng := 0.0
	attrs, err := NewPlaceAttributes(&lat, &lng, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("   ").
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "display_name is required", v.Message)
}

func TestSubjectBuilder_RejectsTypeAttributesMismatch(t *testing.T) {
	t.Parallel()

	attrs, err := NewMediaAttributes(nil)
	require.NoError(t, err)

	_, err = NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("Bad combo").
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "place subjects require place attributes", v.Message)

	lat := 1.0
	lng := 2.0
	pa, err := NewPlaceAttributes(&lat, &lng, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		Type(SubjectTypeMedia).
		DisplayName("Also bad").
		Attributes(pa).
		Build(time.Now())

	require.Error(t, err)
	var v2 *domain.ValidationError
	require.True(t, errors.As(err, &v2))
	require.Equal(t, "media subjects require media attributes", v2.Message)
}

func TestSubjectBuilder_ProviderURLPlaceWithoutCoordinates(t *testing.T) {
	t.Parallel()

	ref, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	attrs, err := NewPlaceAttributes(nil, nil, "Somewhere")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("No coords").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(time.Now())

	require.NoError(t, err)

	_, ok := s.ProviderURL()
	require.False(t, ok)
}

func TestSubjectBuilder_ExternalRefNilClearsRef(t *testing.T) {
	t.Parallel()

	ref, err := NewExternalRef(SubjectTypePlace, "google_maps", "ChIJN1t_tDeuEmsRUsoyG83frY4")
	require.NoError(t, err)

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	s, err := NewBuilder().
		Type(SubjectTypePlace).
		DisplayName("No link").
		ExternalRef(&ref).
		ExternalRef(nil).
		Attributes(attrs).
		Build(time.Now())
	require.NoError(t, err)
	require.Nil(t, s.ExternalRef())
}

func TestSubjectBuilder_RejectsDisplayNameTooLong(t *testing.T) {
	t.Parallel()

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		Type(SubjectTypePlace).
		DisplayName(strings.Repeat("x", 513)).
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "display_name must be at most 512 characters", v.Message)
}

func TestSubjectBuilder_RejectsInvalidSubjectTypeValue(t *testing.T) {
	t.Parallel()

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		Type(SubjectType("other")).
		DisplayName("X").
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "type is invalid", v.Message)
}

func TestSubjectBuilder_RehydrateRequiresID(t *testing.T) {
	t.Parallel()

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	_, err = NewBuilder().
		WithTimestamps(time.Now(), time.Now()).
		Type(SubjectTypePlace).
		DisplayName("Missing id").
		Attributes(attrs).
		Build(time.Now())

	require.Error(t, err)
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
	require.Equal(t, "id is required", v.Message)
}

func TestSubjectBuilder_WithIDAndTimestamps(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("018f1234-5678-7abc-8def-123456789abc")
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	s, err := NewBuilder().
		WithID(id).
		WithTimestamps(created, updated).
		Type(SubjectTypePlace).
		DisplayName("Hydrated").
		Attributes(attrs).
		Build(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	require.Equal(t, id, s.ID())
	require.Equal(t, created, s.CreatedAt())
	require.Equal(t, updated, s.UpdatedAt())
}
