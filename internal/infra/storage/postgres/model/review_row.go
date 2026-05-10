package model

import (
	"time"

	"github.com/google/uuid"
)

type ReviewRow struct {
	ID        uuid.UUID `db:"id"`
	UserID    uuid.UUID `db:"user_id"`
	SubjectID uuid.UUID `db:"subject_id"`
	Rating    float64   `db:"rating"`
	Comment   string    `db:"comment"`
	Metadata  []byte    `db:"metadata"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
