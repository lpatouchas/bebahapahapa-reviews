package subject

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMockRepository_ImplementsRepository(t *testing.T) {
	t.Parallel()

	var _ Repository = (*MockRepository)(nil)
}

func TestMockRepository_RecordsUpsertAndFindByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := &MockRepository{}
	id := uuid.MustParse("018f1234-5678-7abc-8def-123456789abc")
	created := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)

	attrs, err := NewPlaceAttributes(nil, nil, "")
	require.NoError(t, err)
	subject, err := NewBuilder().
		WithID(id).
		WithTimestamps(created, updated).
		Type(SubjectTypePlace).
		DisplayName("Recorded").
		Attributes(attrs).
		Build(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	m.On("Upsert", ctx, subject).Return(subject, nil).Once()
	m.On("FindByID", ctx, id).Return(subject, nil).Once()

	got, err := m.Upsert(ctx, subject)
	require.NoError(t, err)
	require.Equal(t, subject.ID(), got.ID())

	found, err := m.FindByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, found.ID())
	m.AssertExpectations(t)
}

func TestMockRepository_FindByExternalRefAndFindByIDs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := &MockRepository{}

	ref, err := NewExternalRef(SubjectTypeMedia, "uri", "https://example.com/a")
	require.NoError(t, err)
	attrs, err := NewMediaAttributes(nil)
	require.NoError(t, err)
	sub, err := NewBuilder().
		Type(SubjectTypeMedia).
		DisplayName("Example").
		ExternalRef(&ref).
		Attributes(attrs).
		Build(time.Now())
	require.NoError(t, err)

	ids := []uuid.UUID{sub.ID()}
	byID := map[uuid.UUID]*Subject{sub.ID(): sub}

	m.On("FindByExternalRef", ctx, SubjectTypeMedia, ref).Return(sub, nil).Once()
	m.On("FindByIDs", ctx, ids).Return(byID, nil).Once()

	got, err := m.FindByExternalRef(ctx, SubjectTypeMedia, ref)
	require.NoError(t, err)
	require.Equal(t, sub.ID(), got.ID())

	out, err := m.FindByIDs(ctx, ids)
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Equal(t, sub.DisplayName(), out[sub.ID()].DisplayName())
	m.AssertExpectations(t)
}
