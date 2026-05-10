package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type SubjectRow struct {
	ID          uuid.UUID   `db:"id"`
	Type        string      `db:"type"`
	Provider    pgtype.Text `db:"provider"`
	ExternalID  pgtype.Text `db:"external_id"`
	DisplayName string      `db:"display_name"`
	Category    pgtype.Text `db:"category"`
	Attributes  []byte      `db:"attributes"`
	CreatedAt   time.Time   `db:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at"`
}
