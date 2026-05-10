package review

import (
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

type Rating struct {
	value float64
}

func NewRating(v float64) (Rating, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return Rating{}, &domain.ValidationError{Message: "rating must be a valid number"}
	}
	if v < 0 || v > 5 {
		return Rating{}, &domain.ValidationError{Message: "rating must be between 0 and 5"}
	}
	step := v * 2
	if math.Abs(step-math.Round(step)) > 1e-9 {
		return Rating{}, &domain.ValidationError{Message: "rating must be in 0.5 increments"}
	}
	return Rating{value: v}, nil
}

func (r Rating) Float64() float64 {
	return r.value
}

type Review struct {
	id        uuid.UUID
	userID    uuid.UUID
	subjectID uuid.UUID
	rating    Rating
	comment   string
	metadata  []byte
	createdAt time.Time
	updatedAt time.Time
}

type Builder struct {
	userID      uuid.UUID
	subjectID   uuid.UUID
	rating      Rating
	comment     string
	metadata    []byte
	existingID  uuid.UUID
	existingAt  time.Time
	hasExisting bool
}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) UserID(id uuid.UUID) *Builder {
	b.userID = id
	return b
}

func (b *Builder) SubjectID(id uuid.UUID) *Builder {
	b.subjectID = id
	return b
}

func (b *Builder) Rating(r Rating) *Builder {
	b.rating = r
	return b
}

func (b *Builder) Comment(text string) *Builder {
	b.comment = text
	return b
}

func (b *Builder) Metadata(md []byte) *Builder {
	if len(md) == 0 {
		b.metadata = nil
		return b
	}
	b.metadata = append([]byte(nil), md...)
	return b
}

func (b *Builder) WithTimestamps(createdAt, _ time.Time) *Builder {
	b.hasExisting = true
	b.existingAt = createdAt
	return b
}

func (b *Builder) WithID(id uuid.UUID) *Builder {
	b.hasExisting = true
	b.existingID = id
	return b
}

func (b *Builder) Build(now time.Time) (*Review, error) {
	if b.userID == uuid.Nil {
		return nil, &domain.ValidationError{Message: "user_id is required"}
	}
	if _, err := NewRating(b.rating.Float64()); err != nil {
		return nil, err
	}
	comment := strings.TrimSpace(b.comment)
	if comment == "" {
		return nil, &domain.ValidationError{Message: "comment is required"}
	}

	var id uuid.UUID
	var createdAt time.Time
	updatedAt := now
	if b.hasExisting && b.existingID != uuid.Nil {
		id = b.existingID
		createdAt = b.existingAt
	} else {
		var err error
		id, err = uuid.NewV7()
		if err != nil {
			id = uuid.New()
		}
		createdAt = now
	}

	return &Review{
		id:        id,
		userID:    b.userID,
		subjectID: b.subjectID,
		rating:    b.rating,
		comment:   comment,
		metadata:  append([]byte(nil), b.metadata...),
		createdAt: createdAt,
		updatedAt: updatedAt,
	}, nil
}

func (r *Review) ID() uuid.UUID {
	return r.id
}

func (r *Review) UserID() uuid.UUID {
	return r.userID
}

func (r *Review) SubjectID() uuid.UUID {
	return r.subjectID
}

func (r *Review) Rating() Rating {
	return r.rating
}

func (r *Review) Comment() string {
	return r.comment
}

func (r *Review) Metadata() []byte {
	return append([]byte(nil), r.metadata...)
}

func (r *Review) CreatedAt() time.Time {
	return r.createdAt
}

func (r *Review) UpdatedAt() time.Time {
	return r.updatedAt
}
