package postgres

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

func TestSubjectRepository_Upsert_insertWithExternalRef(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	sfx := uuid.NewString()[:8]
	now := time.Unix(5000, 0).UTC()
	lat := 37.98
	lng := 23.73
	attrs, err := subject.NewPlaceAttributes(&lat, &lng, "Athens")
	require.NoError(t, err)
	ref, err := subject.NewExternalRef(subject.SubjectTypePlace, "google_maps", "ChIJrace_"+sfx)
	require.NoError(t, err)
	cat, err := subject.NewCategory("restaurant")
	require.NoError(t, err)

	s, err := subject.NewBuilder().
		Type(subject.SubjectTypePlace).
		DisplayName("Mama Roux "+sfx).
		Category(cat).
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now)
	require.NoError(t, err)

	out, err := repo.Upsert(ctx, s)
	require.NoError(t, err)
	require.Equal(t, s.ID(), out.ID())
	require.Equal(t, "Mama Roux "+sfx, out.DisplayName())

	got, err := repo.FindByID(ctx, s.ID())
	require.NoError(t, err)
	require.Equal(t, out.ID(), got.ID())
	require.Equal(t, out.DisplayName(), got.DisplayName())

	pa := got.Attributes().(subject.PlaceAttributes)
	require.NotNil(t, pa.Latitude())
	require.InDelta(t, lat, *pa.Latitude(), 1e-9)
	require.InDelta(t, lng, *pa.Longitude(), 1e-9)
	require.Equal(t, "Athens", pa.Address())
}

func TestSubjectRepository_Upsert_insertWithoutExternalRef(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	now := time.Unix(5100, 0).UTC()
	attrs, err := subject.NewPlaceAttributes(nil, nil, "Somewhere")
	require.NoError(t, err)

	s, err := subject.NewBuilder().
		Type(subject.SubjectTypePlace).
		DisplayName("Freeform place").
		Attributes(attrs).
		Build(now)
	require.NoError(t, err)

	out, err := repo.Upsert(ctx, s)
	require.NoError(t, err)
	require.Nil(t, out.ExternalRef())

	got, err := repo.FindByID(ctx, s.ID())
	require.NoError(t, err)
	require.Nil(t, got.ExternalRef())
}

func TestSubjectRepository_Upsert_raceFirstWriterWins(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	sfx := uuid.NewString()[:8]
	now := time.Unix(5200, 0).UTC()
	lat := 1.0
	lng := 2.0
	attrs, err := subject.NewPlaceAttributes(&lat, &lng, "")
	require.NoError(t, err)
	ref, err := subject.NewExternalRef(subject.SubjectTypePlace, "google_maps", "ChIJrace2_"+sfx)
	require.NoError(t, err)

	first, err := subject.NewBuilder().
		Type(subject.SubjectTypePlace).
		DisplayName("First writer").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now)
	require.NoError(t, err)

	second, err := subject.NewBuilder().
		Type(subject.SubjectTypePlace).
		DisplayName("Second writer").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now.Add(time.Hour))
	require.NoError(t, err)

	var wg sync.WaitGroup
	var a, b *subject.Subject
	var errA, errB error
	wg.Add(2)
	go func() {
		defer wg.Done()
		a, errA = repo.Upsert(ctx, first)
	}()
	go func() {
		defer wg.Done()
		b, errB = repo.Upsert(ctx, second)
	}()
	wg.Wait()
	require.NoError(t, errA)
	require.NoError(t, errB)
	require.Equal(t, a.ID(), b.ID())
	require.Equal(t, "First writer", a.DisplayName())
	require.Equal(t, "First writer", b.DisplayName())
}

func TestSubjectRepository_FindByID_notFound(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	_, err := repo.FindByID(ctx, uuid.New())
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSubjectRepository_FindByExternalRef(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	now := time.Unix(5300, 0).UTC()
	sfx := uuid.NewString()[:8]
	attrs, err := subject.NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)
	ref, err := subject.NewExternalRef(subject.SubjectTypePlace, "google_maps", "ChIJfind_"+sfx)
	require.NoError(t, err)

	s, err := subject.NewBuilder().
		Type(subject.SubjectTypePlace).
		DisplayName("Find me").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now)
	require.NoError(t, err)
	_, err = repo.Upsert(ctx, s)
	require.NoError(t, err)

	got, err := repo.FindByExternalRef(ctx, subject.SubjectTypePlace, ref)
	require.NoError(t, err)
	require.Equal(t, s.ID(), got.ID())

	otherRef, err := subject.NewExternalRef(subject.SubjectTypePlace, "google_maps", "ChIJmissing_"+sfx)
	require.NoError(t, err)
	_, err = repo.FindByExternalRef(ctx, subject.SubjectTypePlace, otherRef)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSubjectRepository_FindByIDs(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	now := time.Unix(5400, 0).UTC()
	attrs, err := subject.NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)

	s1, err := subject.NewBuilder().Type(subject.SubjectTypePlace).DisplayName("A1").Attributes(attrs).Build(now)
	require.NoError(t, err)
	s2, err := subject.NewBuilder().Type(subject.SubjectTypePlace).DisplayName("A2").Attributes(attrs).Build(now)
	require.NoError(t, err)
	_, err = repo.Upsert(ctx, s1)
	require.NoError(t, err)
	_, err = repo.Upsert(ctx, s2)
	require.NoError(t, err)

	out, err := repo.FindByIDs(ctx, []uuid.UUID{s2.ID(), s1.ID(), uuid.New()})
	require.NoError(t, err)
	require.Len(t, out, 2)
	require.Equal(t, "A1", out[s1.ID()].DisplayName())
	require.Equal(t, "A2", out[s2.ID()].DisplayName())

	empty, err := repo.FindByIDs(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty)
}

func TestSubjectRepository_mediaAttributesJSONRoundtrip(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewSubjectRepository(pool)

	now := time.Unix(5500, 0).UTC()
	year := 1999
	attrs, err := subject.NewMediaAttributes(&year)
	require.NoError(t, err)
	ref, err := subject.NewExternalRef(subject.SubjectTypeMedia, "uri", "https://example.com/media/"+uuid.NewString())
	require.NoError(t, err)

	s, err := subject.NewBuilder().
		Type(subject.SubjectTypeMedia).
		DisplayName("The Matrix").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(now)
	require.NoError(t, err)

	_, err = repo.Upsert(ctx, s)
	require.NoError(t, err)

	got, err := repo.FindByID(ctx, s.ID())
	require.NoError(t, err)
	ma := got.Attributes().(subject.MediaAttributes)
	require.NotNil(t, ma.Year())
	require.Equal(t, 1999, *ma.Year())
}
