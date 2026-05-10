package subject

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

type Service interface {
	FindOrCreate(ctx context.Context, in SubjectInput) (*dsubject.Subject, error)
	Get(ctx context.Context, id uuid.UUID) (*dsubject.Subject, error)
}

type SubjectInput struct {
	Type        string
	DisplayName string
	Category    string
	Place       *PlaceAttributesInput
	Media       *MediaAttributesInput
	ExternalRef *ExternalRefInput
}

type PlaceAttributesInput struct {
	Latitude  *float64
	Longitude *float64
	Address   string
}

type MediaAttributesInput struct {
	Year *int
}

type ExternalRefInput struct {
	Provider   string
	ExternalID string
}

type service struct {
	repo dsubject.Repository
	now  func() time.Time
}

func NewService(repo dsubject.Repository) Service {
	return &service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *service) FindOrCreate(ctx context.Context, in SubjectInput) (*dsubject.Subject, error) {
	typ, err := dsubject.NewType(in.Type)
	if err != nil {
		return nil, err
	}

	cat, err := dsubject.NewCategory(in.Category)
	if err != nil {
		return nil, err
	}

	attrs, err := s.buildAttributes(typ, in)
	if err != nil {
		return nil, err
	}

	b := dsubject.NewBuilder().Type(typ).DisplayName(in.DisplayName).Category(cat).Attributes(attrs)
	if in.ExternalRef != nil {
		ref, err := dsubject.NewExternalRef(typ, strings.TrimSpace(in.ExternalRef.Provider), strings.TrimSpace(in.ExternalRef.ExternalID))
		if err != nil {
			return nil, err
		}
		b = b.ExternalRef(&ref)
	}

	built, err := b.Build(s.now())
	if err != nil {
		return nil, err
	}
	return s.repo.Upsert(ctx, built)
}

func (s *service) buildAttributes(typ dsubject.SubjectType, in SubjectInput) (dsubject.Attributes, error) {
	switch typ {
	case dsubject.SubjectTypePlace:
		if in.Place == nil {
			return dsubject.NewPlaceAttributes(nil, nil, "")
		}
		return dsubject.NewPlaceAttributes(in.Place.Latitude, in.Place.Longitude, in.Place.Address)
	case dsubject.SubjectTypeMedia:
		if in.Media == nil {
			return dsubject.NewMediaAttributes(nil)
		}
		return dsubject.NewMediaAttributes(in.Media.Year)
	default:
		return nil, &domain.ValidationError{Message: "type is invalid"}
	}
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*dsubject.Subject, error) {
	return s.repo.FindByID(ctx, id)
}
