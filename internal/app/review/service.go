package review

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/sanitize"
	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

type Service interface {
	CreateReview(ctx context.Context, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error)
	GetReview(ctx context.Context, id uuid.UUID) (*review.Review, error)
	GetAllReviews(ctx context.Context, params review.ListParams) (domain.PagedResult[review.Review], error)
	GetReviewsByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error)
	UpdateReview(ctx context.Context, userID uuid.UUID, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error)
	DeleteReview(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) error
}

type service struct {
	reviews  review.Repository
	subjects appsubject.Service
	now      func() time.Time
}

func NewService(reviews review.Repository, subjects appsubject.Service) Service {
	return &service{reviews: reviews, subjects: subjects, now: func() time.Time { return time.Now().UTC() }}
}

func (s *service) CreateReview(ctx context.Context, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error) {
	if subjectInput == nil {
		return nil, &domain.ValidationError{Message: "subject is required"}
	}
	base, err := s.applySubject(ctx, r, subjectInput)
	if err != nil {
		return nil, err
	}
	sanitized, err := s.rebuildWithSanitizedFields(base, nil, base.UserID(), base.ID(), base.CreatedAt(), base.UpdatedAt())
	if err != nil {
		return nil, err
	}
	if err := s.reviews.Create(ctx, sanitized); err != nil {
		return nil, err
	}
	return sanitized, nil
}

func (s *service) GetReview(ctx context.Context, id uuid.UUID) (*review.Review, error) {
	return s.reviews.FindByID(ctx, id)
}

func (s *service) GetAllReviews(ctx context.Context, params review.ListParams) (domain.PagedResult[review.Review], error) {
	if params.Category != "" {
		params.Category = sanitize.StripTags(params.Category)
	}
	return s.reviews.FindAll(ctx, params)
}

func (s *service) GetReviewsByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	return s.reviews.FindByUserID(ctx, userID, params)
}

func (s *service) UpdateReview(ctx context.Context, userID uuid.UUID, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error) {
	if subjectInput == nil {
		return nil, &domain.ValidationError{Message: "subject is required"}
	}
	existing, err := s.reviews.FindByID(ctx, r.ID())
	if err != nil {
		return nil, err
	}
	if existing.UserID() != userID {
		return nil, domain.ErrForbidden
	}
	base, err := s.applySubject(ctx, r, subjectInput)
	if err != nil {
		return nil, err
	}
	updated, err := s.rebuildWithSanitizedFields(base, existing, existing.UserID(), existing.ID(), existing.CreatedAt(), s.now())
	if err != nil {
		return nil, err
	}
	if err := s.reviews.Update(ctx, updated); err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *service) DeleteReview(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) error {
	existing, err := s.reviews.FindByID(ctx, reviewID)
	if err != nil {
		return err
	}
	if existing.UserID() != userID {
		return domain.ErrForbidden
	}
	return s.reviews.Delete(ctx, reviewID)
}

func (s *service) applySubject(ctx context.Context, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error) {
	in := *subjectInput
	subj, err := s.subjects.FindOrCreate(ctx, in)
	if err != nil {
		return nil, err
	}
	return reviewFromSubject(r, subj)
}

// reviewFromSubject returns a review with subject_id aligned to a persisted Subject.
//
// TODO: fold into an app-layer factory with the review write-path cleanup in AGENTS.md Known issue #6.
func reviewFromSubject(r *review.Review, subj *dsubject.Subject) (*review.Review, error) {
	sid := subj.ID()
	return review.NewBuilder().
		WithID(r.ID()).
		WithTimestamps(r.CreatedAt(), r.UpdatedAt()).
		UserID(r.UserID()).
		SubjectID(sid).
		Rating(r.Rating()).
		Comment(r.Comment()).
		Metadata(r.Metadata()).
		Build(r.UpdatedAt())
}

func (s *service) rebuildWithSanitizedFields(incoming, existing *review.Review, userID, id uuid.UUID, createdAt, now time.Time) (*review.Review, error) {
	sid := incoming.SubjectID()
	if sid == uuid.Nil && existing != nil {
		sid = existing.SubjectID()
	}
	builder := review.NewBuilder().
		WithID(id).
		WithTimestamps(createdAt, now).
		UserID(userID).
		SubjectID(sid).
		Rating(incoming.Rating()).
		Comment(sanitize.StripTags(incoming.Comment())).
		Metadata(incoming.Metadata())
	return builder.Build(now)
}
