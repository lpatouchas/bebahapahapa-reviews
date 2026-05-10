package review

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewRating(t *testing.T) {
	r, err := NewRating(4.5)
	require.NoError(t, err)
	require.Equal(t, 4.5, r.Float64())

	_, err = NewRating(5.3)
	require.Error(t, err)
	_, err = NewRating(-0.5)
	require.Error(t, err)
	_, err = NewRating(6)
	require.Error(t, err)
	_, err = NewRating(3.25)
	require.Error(t, err)
	_, err = NewRating(0)
	require.NoError(t, err)
}

func TestNewRating_nonFinite(t *testing.T) {
	_, err := NewRating(math.NaN())
	require.Error(t, err)
	_, err = NewRating(math.Inf(1))
	require.Error(t, err)
}

func TestBuilder_buildCreate(t *testing.T) {
	now := time.Unix(10, 0).UTC()
	uid := uuid.New()
	sid := uuid.New()
	rt, err := NewRating(3.5)
	require.NoError(t, err)

	rev, err := NewBuilder().
		UserID(uid).
		SubjectID(sid).
		Rating(rt).
		Comment("Nice").
		Metadata([]byte(`{"k":"v"}`)).
		Build(now)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, rev.ID())
	require.Equal(t, uid, rev.UserID())
	require.Equal(t, sid, rev.SubjectID())
	require.NotNil(t, rev.Metadata())
}

func TestBuilder_validation(t *testing.T) {
	now := time.Now()
	rt, _ := NewRating(1)

	_, err := NewBuilder().Build(now)
	require.Error(t, err)

	_, err = NewBuilder().UserID(uuid.New()).SubjectID(uuid.New()).Rating(rt).Comment("").Build(now)
	require.Error(t, err)

	badRating := Rating{value: 5.5}
	_, err = NewBuilder().UserID(uuid.New()).SubjectID(uuid.New()).Rating(badRating).Comment("x").Build(now)
	require.Error(t, err)
}

func TestBuilder_withID(t *testing.T) {
	now := time.Now()
	sid := uuid.New()
	rt, _ := NewRating(1)
	id := uuid.New()
	created := now.Add(-time.Hour)

	rev, err := NewBuilder().
		WithID(id).
		WithTimestamps(created, now).
		UserID(uuid.New()).
		SubjectID(sid).
		Rating(rt).
		Comment("c").
		Build(now)
	require.NoError(t, err)
	require.Equal(t, id, rev.ID())
	require.Equal(t, created, rev.CreatedAt())
}

func TestBuilder_subjectIDZeroAllowedUntilPersisted(t *testing.T) {
	now := time.Now()
	rt, _ := NewRating(1)
	rev, err := NewBuilder().
		UserID(uuid.New()).
		SubjectID(uuid.Nil).
		Rating(rt).
		Comment("draft").
		Build(now)
	require.NoError(t, err)
	require.Equal(t, uuid.Nil, rev.SubjectID())
}
