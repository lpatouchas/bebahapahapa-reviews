package httpserver

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func TestSubjectFactory_DomainSubjectFromDTO_place_google_maps(t *testing.T) {
	var f subjectFactory
	in := &dto.SubjectRequest{
		Type:        "place",
		DisplayName: "  Mama Roux ",
		Category:    "restaurant",
		ExternalRef: &dto.ExternalRefRequest{Provider: "google_maps", ExternalID: "ChIJx"},
		Place:       &dto.PlaceAttributesRequest{Latitude: ptrf(37.98), Longitude: ptrf(23.72), Address: "Athens"},
	}
	now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	s, err := f.DomainSubjectFromDTO(in, now)
	require.NoError(t, err)
	require.Equal(t, dsubject.SubjectTypePlace, s.Type())
	require.Equal(t, "Mama Roux", s.DisplayName())
	require.NotNil(t, s.ExternalRef())
	require.Equal(t, dsubject.ProviderGoogleMaps, s.ExternalRef().Provider())
}

func TestSubjectFactory_DomainSubjectFromDTO_media_uri(t *testing.T) {
	var f subjectFactory
	in := &dto.SubjectRequest{
		Type:        "media",
		DisplayName: "The Matrix",
		Category:    "",
		ExternalRef: &dto.ExternalRefRequest{Provider: "uri", ExternalID: "https://www.imdb.com/title/tt0133093"},
		Media:       &dto.MediaAttributesRequest{Year: ptrI(1999)},
	}
	now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	s, err := f.DomainSubjectFromDTO(in, now)
	require.NoError(t, err)
	require.Equal(t, dsubject.SubjectTypeMedia, s.Type())
	_, ok := s.Attributes().(dsubject.MediaAttributes)
	require.True(t, ok)
}

func TestSubjectFactory_DomainSubjectFromDTO_place_with_media_attrs_rejected(t *testing.T) {
	var f subjectFactory
	in := &dto.SubjectRequest{
		Type:        "place",
		DisplayName: "X",
		Category:    "c",
		Media:       &dto.MediaAttributesRequest{},
	}
	_, err := f.DomainSubjectFromDTO(in, time.Now().UTC())
	require.Error(t, err)
}

func TestSubjectFactory_SubjectInputFromDTO_roundTrip(t *testing.T) {
	var f subjectFactory
	in := &dto.SubjectRequest{
		Type:        "media",
		DisplayName: "Show",
		Category:    "",
		ExternalRef: &dto.ExternalRefRequest{Provider: "uri", ExternalID: "https://example.com/a"},
	}
	sin, err := f.SubjectInputFromDTO(in)
	require.NoError(t, err)
	require.Equal(t, "media", sin.Type)
	require.NotNil(t, sin.ExternalRef)
}

func ptrI(y int) *int { return &y }
