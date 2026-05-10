package subject

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

func TestService_FindOrCreate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	lat, lng := 1.0, 2.0
	year := 1999

	tests := []struct {
		name   string
		in     SubjectInput
		setup  func(t *testing.T, repo *dsubject.MockRepository)
		assert func(t *testing.T, got *dsubject.Subject, err error)
	}{
		{
			name: "with external ref calls Upsert once",
			in: SubjectInput{
				Type:        "place",
				DisplayName: "Spot",
				Place:       &PlaceAttributesInput{Latitude: &lat, Longitude: &lng, Address: "Here"},
				ExternalRef: &ExternalRefInput{Provider: "google_maps", ExternalID: "ChIJsvc_test"},
			},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				now := time.Unix(7000, 0).UTC()
				want, err := buildExpectedSubject(t, SubjectInput{
					Type:        "place",
					DisplayName: "Spot",
					Place:       &PlaceAttributesInput{Latitude: &lat, Longitude: &lng, Address: "Here"},
					ExternalRef: &ExternalRefInput{Provider: "google_maps", ExternalID: "ChIJsvc_test"},
				}, now)
				require.NoError(t, err)
				repo.On("Upsert", ctx, mock.MatchedBy(func(s *dsubject.Subject) bool {
					return s.DisplayName() == want.DisplayName() && s.ExternalRef() != nil
				})).Return(want, nil).Once()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.NoError(t, err)
				require.NotNil(t, got.ExternalRef())
			},
		},
		{
			name: "without external ref returns subject without ref",
			in: SubjectInput{
				Type:        "place",
				DisplayName: "Freeform",
				Place:       &PlaceAttributesInput{},
			},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				now := time.Unix(7100, 0).UTC()
				want, err := buildExpectedSubject(t, SubjectInput{
					Type:        "place",
					DisplayName: "Freeform",
					Place:       &PlaceAttributesInput{},
				}, now)
				require.NoError(t, err)
				repo.On("Upsert", ctx, mock.AnythingOfType("*subject.Subject")).Return(want, nil).Once()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.NoError(t, err)
				require.Nil(t, got.ExternalRef())
			},
		},
		{
			name: "normalizes display name and category via domain before Upsert",
			in: SubjectInput{
				Type:        "place",
				DisplayName: " <b>Nice</b> place ",
				Category:    " <i>park</i> ",
				Place:       &PlaceAttributesInput{},
			},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				repo.On("Upsert", ctx, mock.MatchedBy(func(s *dsubject.Subject) bool {
					return s.DisplayName() == "Nice place" && s.Category().String() == "park"
				})).Return(&dsubject.Subject{}, nil).Once()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.NoError(t, err)
			},
		},
		{
			name: "media type uses media attributes",
			in: SubjectInput{
				Type:        "media",
				DisplayName: "Film",
				Media:       &MediaAttributesInput{Year: &year},
			},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				repo.On("Upsert", ctx, mock.MatchedBy(func(s *dsubject.Subject) bool {
					ma, ok := s.Attributes().(dsubject.MediaAttributes)
					return ok && ma.Year() != nil && *ma.Year() == 1999
				})).Return(&dsubject.Subject{}, nil).Once()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.NoError(t, err)
			},
		},
		{
			name: "propagates repository error",
			in: SubjectInput{Type: "place", DisplayName: "X", Place: &PlaceAttributesInput{}},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				repo.On("Upsert", ctx, mock.Anything).Return((*dsubject.Subject)(nil), domain.ErrAlreadyExists)
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.Nil(t, got)
				require.ErrorIs(t, err, domain.ErrAlreadyExists)
			},
		},
		{
			name: "invalid type",
			in:   SubjectInput{Type: "other", DisplayName: "X", Place: &PlaceAttributesInput{}},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.Nil(t, got)
				var v *domain.ValidationError
				require.ErrorAs(t, err, &v)
				require.Contains(t, v.Message, "type must be one of")
			},
		},
		{
			name: "empty display after strip",
			in:   SubjectInput{Type: "place", DisplayName: "   <b></b>   ", Place: &PlaceAttributesInput{}},
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.Nil(t, got)
				var v *domain.ValidationError
				require.ErrorAs(t, err, &v)
				require.Contains(t, v.Message, "display_name is required")
			},
		},
		{
			name: "latitude without longitude",
			in: func() SubjectInput {
				l := 1.0
				return SubjectInput{Type: "place", DisplayName: "X", Place: &PlaceAttributesInput{Latitude: &l}}
			}(),
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.Nil(t, got)
				var v *domain.ValidationError
				require.ErrorAs(t, err, &v)
				require.Contains(t, v.Message, "latitude and longitude must both be set")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &dsubject.MockRepository{}
			svc := NewService(repo)
			tt.setup(t, repo)
			got, err := svc.FindOrCreate(ctx, tt.in)
			tt.assert(t, got, err)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_Get(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	id := uuid.New()

	tests := []struct {
		name   string
		setup  func(t *testing.T, repo *dsubject.MockRepository)
		assert func(t *testing.T, got *dsubject.Subject, err error)
	}{
		{
			name: "delegates to FindByID",
			setup: func(t *testing.T, repo *dsubject.MockRepository) {
				t.Helper()
				repo.On("FindByID", ctx, id).Return((*dsubject.Subject)(nil), domain.ErrNotFound)
			},
			assert: func(t *testing.T, got *dsubject.Subject, err error) {
				t.Helper()
				require.Nil(t, got)
				require.ErrorIs(t, err, domain.ErrNotFound)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &dsubject.MockRepository{}
			svc := NewService(repo)
			tt.setup(t, repo)
			got, err := svc.Get(ctx, id)
			tt.assert(t, got, err)
			repo.AssertExpectations(t)
		})
	}
}

func buildExpectedSubject(t *testing.T, in SubjectInput, now time.Time) (*dsubject.Subject, error) {
	t.Helper()
	typ, err := dsubject.NewType(in.Type)
	require.NoError(t, err)
	cat, err := dsubject.NewCategory(in.Category)
	require.NoError(t, err)

	var attrs dsubject.Attributes
	switch typ {
	case dsubject.SubjectTypePlace:
		p := in.Place
		if p == nil {
			attrs, err = dsubject.NewPlaceAttributes(nil, nil, "")
		} else {
			attrs, err = dsubject.NewPlaceAttributes(p.Latitude, p.Longitude, p.Address)
		}
	case dsubject.SubjectTypeMedia:
		m := in.Media
		if m == nil {
			attrs, err = dsubject.NewMediaAttributes(nil)
		} else {
			attrs, err = dsubject.NewMediaAttributes(m.Year)
		}
	}
	require.NoError(t, err)

	b := dsubject.NewBuilder().Type(typ).DisplayName(in.DisplayName).Category(cat).Attributes(attrs)
	if in.ExternalRef != nil {
		ref, err := dsubject.NewExternalRef(typ, in.ExternalRef.Provider, in.ExternalRef.ExternalID)
		require.NoError(t, err)
		b = b.ExternalRef(&ref)
	}
	return b.Build(now)
}
