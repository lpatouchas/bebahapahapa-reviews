package review

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestViewService_TableDriven(t *testing.T) {
	type testCase struct {
		name string
		run  func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository)
	}

	now := time.Unix(300, 0).UTC()
	ctx := context.Background()

	tests := []testCase{
		{
			name: "Get hydrates subject and total when subject_id present",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				rid := uuid.New()
				sid := uuid.New()
				revRow := mustReviewWithSubject(t, uid, rid, sid, now, "Legacy", "Cat", 3, "c", now)

				rev.On("FindByID", ctx, rid).Return(revRow, nil)
				subj := mustPlaceSubject(t, sid, now, "Place A", "Cat", 1, 2, "addr")
				sub.On("FindByIDs", ctx, mock.MatchedBy(func(ids []uuid.UUID) bool {
					return len(ids) == 1 && ids[0] == sid
				})).Return(map[uuid.UUID]*dsubject.Subject{sid: subj}, nil)
				rev.On("CountBySubjectIDs", ctx, mock.MatchedBy(func(ids []uuid.UUID) bool {
					return len(ids) == 1 && ids[0] == sid
				})).Return(map[uuid.UUID]int64{sid: 7}, nil)

				out, err := svc.Get(ctx, rid)
				require.NoError(t, err)
				require.NotNil(t, out.Review)
				require.Equal(t, rid, out.Review.ID())
				require.NotNil(t, out.Subject)
				require.Equal(t, "Place A", out.Subject.DisplayName())
				require.Equal(t, int64(7), out.SubjectReviewsTotal)
			},
		},
		{
			name: "Get propagates FindByID error",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				rid := uuid.New()
				rev.On("FindByID", ctx, rid).Return((*review.Review)(nil), domain.ErrNotFound)
				_, err := svc.Get(ctx, rid)
				require.ErrorIs(t, err, domain.ErrNotFound)
				sub.AssertNotCalled(t, "FindByIDs")
			},
		},
		{
			name: "List dedupes subject ids and merges counts for mixed rows",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				r1 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "a", "c", 1, "x", now)
				r2 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "b", "c", 2, "y", now)

				params := review.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 20}}
				pr := domain.NewPagedResult([]review.Review{*r1, *r2}, 2, params.PageParams)
				rev.On("FindAll", ctx, params).Return(pr, nil)
				sub.On("FindByIDs", ctx, mock.MatchedBy(func(ids []uuid.UUID) bool {
					return len(ids) == 1 && ids[0] == sid
				})).Return(map[uuid.UUID]*dsubject.Subject{sid: mustPlaceSubject(t, sid, now, "Shared", "c", 0, 0, "")}, nil)
				rev.On("CountBySubjectIDs", ctx, mock.MatchedBy(func(ids []uuid.UUID) bool {
					return len(ids) == 1 && ids[0] == sid
				})).Return(map[uuid.UUID]int64{sid: 99}, nil)

				out, err := svc.List(ctx, params)
				require.NoError(t, err)
				require.Len(t, out.Items, 2)
				require.Equal(t, int64(2), out.Total)
				require.Equal(t, int64(99), out.Items[0].SubjectReviewsTotal)
				require.Equal(t, int64(99), out.Items[1].SubjectReviewsTotal)
				require.Equal(t, "Shared", out.Items[0].Subject.DisplayName())
			},
		},
		{
			name: "List errors when subject row missing",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				r1 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "a", "c", 1, "x", now)
				params := review.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 10}}
				pr := domain.NewPagedResult([]review.Review{*r1}, 1, params.PageParams)
				rev.On("FindAll", ctx, params).Return(pr, nil)
				sub.On("FindByIDs", ctx, mock.Anything).Return(map[uuid.UUID]*dsubject.Subject{}, nil)
				rev.On("CountBySubjectIDs", ctx, mock.Anything).Return(map[uuid.UUID]int64{sid: 5}, nil)

				_, err := svc.List(ctx, params)
				require.Error(t, err)
			},
		},
		{
			name: "ListByUser delegates and hydrates like List",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				r1 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "a", "c", 1, "x", now)
				pp := domain.PageParams{Page: 1, PerPage: 10}
				pr := domain.NewPagedResult([]review.Review{*r1}, 1, pp)
				rev.On("FindByUserID", ctx, uid, pp).Return(pr, nil)
				sub.On("FindByIDs", ctx, mock.Anything).Return(map[uuid.UUID]*dsubject.Subject{sid: mustPlaceSubject(t, sid, now, "U", "c", 0, 0, "")}, nil)
				rev.On("CountBySubjectIDs", ctx, mock.Anything).Return(map[uuid.UUID]int64{sid: 2}, nil)

				out, err := svc.ListByUser(ctx, uid, pp)
				require.NoError(t, err)
				require.Len(t, out.Items, 1)
				require.Equal(t, int64(2), out.Items[0].SubjectReviewsTotal)
				require.Equal(t, "U", out.Items[0].Subject.DisplayName())
			},
		},
		{
			name: "ListBySubject passes excludeReviewID to repository",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				ex := uuid.New()
				rOther := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "keep", "c", 4, "z", now)
				pp := domain.PageParams{Page: 1, PerPage: 5}
				pr := domain.NewPagedResult([]review.Review{*rOther}, 4, pp)
				rev.On("FindBySubjectID", ctx, sid, mock.MatchedBy(func(x *uuid.UUID) bool { return x != nil && *x == ex }), pp).Return(pr, nil)
				sub.On("FindByIDs", ctx, []uuid.UUID{sid}).Return(map[uuid.UUID]*dsubject.Subject{sid: mustPlaceSubject(t, sid, now, "P", "c", 0, 0, "")}, nil)
				rev.On("CountBySubjectIDs", ctx, []uuid.UUID{sid}).Return(map[uuid.UUID]int64{sid: 4}, nil)

				out, err := svc.ListBySubject(ctx, sid, &ex, pp)
				require.NoError(t, err)
				require.Len(t, out.Items, 1)
				require.NotEqual(t, ex, out.Items[0].Review.ID())
				require.Equal(t, int64(4), out.Items[0].SubjectReviewsTotal)
			},
		},
		{
			name: "ListBySubject with nil exclude passes nil to repository",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				r1 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "a", "c", 1, "x", now)
				pp := domain.PageParams{Page: 1, PerPage: 5}
				pr := domain.NewPagedResult([]review.Review{*r1}, 1, pp)
				rev.On("FindBySubjectID", ctx, sid, mock.MatchedBy(func(x *uuid.UUID) bool { return x == nil }), pp).Return(pr, nil)
				sub.On("FindByIDs", ctx, []uuid.UUID{sid}).Return(map[uuid.UUID]*dsubject.Subject{sid: mustPlaceSubject(t, sid, now, "P", "c", 0, 0, "")}, nil)
				rev.On("CountBySubjectIDs", ctx, []uuid.UUID{sid}).Return(map[uuid.UUID]int64{sid: 1}, nil)

				_, err := svc.ListBySubject(ctx, sid, nil, pp)
				require.NoError(t, err)
			},
		},
		{
			name: "compose propagates FindByIDs error",
			run: func(t *testing.T, svc ViewService, rev *review.MockRepository, sub *dsubject.MockRepository) {
				uid := uuid.New()
				sid := uuid.New()
				r1 := mustReviewWithSubject(t, uid, uuid.New(), sid, now, "a", "c", 1, "x", now)
				params := review.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 10}}
				pr := domain.NewPagedResult([]review.Review{*r1}, 1, params.PageParams)
				rev.On("FindAll", ctx, params).Return(pr, nil)
				sub.On("FindByIDs", ctx, mock.Anything).Return((map[uuid.UUID]*dsubject.Subject)(nil), errors.New("db down"))

				_, err := svc.List(ctx, params)
				require.Error(t, err)
				rev.AssertNotCalled(t, "CountBySubjectIDs")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rev := &review.MockRepository{}
			sub := &dsubject.MockRepository{}
			svc := NewViewService(rev, sub)
			tc.run(t, svc, rev, sub)
			rev.AssertExpectations(t)
			sub.AssertExpectations(t)
		})
	}
}

func mustReviewWithSubject(t *testing.T, userID, reviewID, subjectID uuid.UUID, createdAt time.Time, _subject, _category string, rating float64, comment string, now time.Time) *review.Review {
	t.Helper()
	rt, err := review.NewRating(rating)
	require.NoError(t, err)
	rev, err := review.NewBuilder().
		WithID(reviewID).
		WithTimestamps(createdAt, now).
		UserID(userID).
		SubjectID(subjectID).
		Rating(rt).
		Comment(comment).
		Build(now)
	require.NoError(t, err)
	return rev
}
