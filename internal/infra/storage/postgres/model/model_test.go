package model

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserRow_fields(t *testing.T) {
	id := uuid.New()
	now := time.Now()
	r := UserRow{
		ID: id, Username: "u", Email: "e", PasswordHash: "h", DisplayName: "d",
		CreatedAt: now, UpdatedAt: now,
	}
	require.Equal(t, id, r.ID)
}

func TestReviewRow_fields(t *testing.T) {
	id := uuid.New()
	sid := uuid.New()
	now := time.Now()
	r := ReviewRow{
		ID:        id,
		UserID:    uuid.New(),
		SubjectID: sid,
		Rating:    2.5,
		Comment:   "x",
		Metadata:  []byte("{}"),
		CreatedAt: now,
		UpdatedAt: now,
	}
	require.Equal(t, 2.5, r.Rating)
	require.Equal(t, sid, r.SubjectID)
}
