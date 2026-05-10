package subject

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Upsert(ctx context.Context, s *Subject) (*Subject, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Subject, error)
	FindByExternalRef(ctx context.Context, subjectType SubjectType, ref ExternalRef) (*Subject, error)
	FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*Subject, error)
}
