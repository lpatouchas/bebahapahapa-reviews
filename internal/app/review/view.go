package review

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

type ReviewView struct {
	Review              *review.Review
	Subject             *dsubject.Subject
	SubjectReviewsTotal int64
}

type ViewService interface {
	Get(ctx context.Context, reviewID uuid.UUID) (*ReviewView, error)
	List(ctx context.Context, params review.ListParams) (domain.PagedResult[ReviewView], error)
	ListByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error)
	ListBySubject(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error)
}

type viewService struct {
	reviews  review.Repository
	subjects dsubject.Repository
}

func NewViewService(reviews review.Repository, subjects dsubject.Repository) ViewService {
	return &viewService{reviews: reviews, subjects: subjects}
}

func (v *viewService) Get(ctx context.Context, reviewID uuid.UUID) (*ReviewView, error) {
	rv, err := v.reviews.FindByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	views, err := v.compose(ctx, []*review.Review{rv})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (v *viewService) List(ctx context.Context, params review.ListParams) (domain.PagedResult[ReviewView], error) {
	pr, err := v.reviews.FindAll(ctx, params)
	if err != nil {
		return domain.PagedResult[ReviewView]{}, err
	}
	return v.hydratePage(ctx, pr)
}

func (v *viewService) ListByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error) {
	pr, err := v.reviews.FindByUserID(ctx, userID, params)
	if err != nil {
		return domain.PagedResult[ReviewView]{}, err
	}
	return v.hydratePage(ctx, pr)
}

func (v *viewService) ListBySubject(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error) {
	pr, err := v.reviews.FindBySubjectID(ctx, subjectID, excludeReviewID, params)
	if err != nil {
		return domain.PagedResult[ReviewView]{}, err
	}
	return v.hydratePage(ctx, pr)
}

func (v *viewService) hydratePage(ctx context.Context, pr domain.PagedResult[review.Review]) (domain.PagedResult[ReviewView], error) {
	ptrs := make([]*review.Review, len(pr.Items))
	for i := range pr.Items {
		ptrs[i] = &pr.Items[i]
	}
	views, err := v.compose(ctx, ptrs)
	if err != nil {
		return domain.PagedResult[ReviewView]{}, err
	}
	return domain.NewPagedResult(views, pr.Total, domain.PageParams{Page: pr.Page, PerPage: pr.PerPage}), nil
}

func (v *viewService) compose(ctx context.Context, reviews []*review.Review) ([]ReviewView, error) {
	ids := collectSubjectIDs(reviews)
	var subjMap map[uuid.UUID]*dsubject.Subject
	var err error
	if len(ids) > 0 {
		subjMap, err = v.subjects.FindByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	} else {
		subjMap = map[uuid.UUID]*dsubject.Subject{}
	}
	var counts map[uuid.UUID]int64
	if len(ids) > 0 {
		counts, err = v.reviews.CountBySubjectIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	} else {
		counts = map[uuid.UUID]int64{}
	}
	out := make([]ReviewView, 0, len(reviews))
	for _, r := range reviews {
		var subj *dsubject.Subject
		var total int64
		if r == nil {
			continue
		}
		sid := r.SubjectID()
		if sid != uuid.Nil {
			total = counts[sid]
			var ok bool
			subj, ok = subjMap[sid]
			if !ok {
				return nil, fmt.Errorf("subject %s not found for review %s", sid, r.ID())
			}
		}
		out = append(out, ReviewView{Review: r, Subject: subj, SubjectReviewsTotal: total})
	}
	return out, nil
}

func collectSubjectIDs(reviews []*review.Review) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{})
	var ids []uuid.UUID
	for _, r := range reviews {
		if r == nil {
			continue
		}
		sid := r.SubjectID()
		if sid == uuid.Nil {
			continue
		}
		if _, ok := seen[sid]; ok {
			continue
		}
		seen[sid] = struct{}{}
		ids = append(ids, sid)
	}
	return ids
}
