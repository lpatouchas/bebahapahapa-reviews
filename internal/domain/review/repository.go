package review

import (
	"context"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, r *Review) error
	FindByID(ctx context.Context, id uuid.UUID) (*Review, error)
	FindAll(ctx context.Context, params ListParams) (domain.PagedResult[Review], error)
	FindByUserID(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[Review], error)
	FindBySubjectID(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[Review], error)
	CountBySubjectIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error)
	Update(ctx context.Context, r *Review) error
	Delete(ctx context.Context, id uuid.UUID) error
}
