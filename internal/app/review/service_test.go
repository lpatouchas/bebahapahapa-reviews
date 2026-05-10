package review

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestReviewService_TableDriven(t *testing.T) {
	type testCase struct {
		name string
		run  func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService)
	}

	now := time.Unix(100, 0).UTC()

	tests := []testCase{
		{
			name: "create review rejects missing subject input",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				uid := uuid.New()
				rt, err := review.NewRating(2)
				require.NoError(t, err)
				rev, err := review.NewBuilder().UserID(uid).Rating(rt).Comment("y").Build(time.Now().UTC())
				require.NoError(t, err)

				ctx := context.Background()
				_, err = svc.CreateReview(ctx, rev, nil)
				require.Error(t, err)
				var ve *domain.ValidationError
				require.True(t, errors.As(err, &ve))
				repo.AssertNotCalled(t, "Create")
				sub.AssertNotCalled(t, "FindOrCreate")
			},
		},
		{
			name: "create review with SubjectInput calls FindOrCreate",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				uid := uuid.New()
				subjectRowID := uuid.New()
				lat, lng := 40.7, -74.0
				resolved := mustPlaceSubject(t, subjectRowID, now, "Resolved Cafe", "CafeCat", lat, lng, "1 Main St")

				rt, err := review.NewRating(3)
				require.NoError(t, err)
				rev, err := review.NewBuilder().UserID(uid).Rating(rt).Comment("body text").Build(now)
				require.NoError(t, err)

				subIn := appsubject.SubjectInput{
					Type:        "place",
					DisplayName: "Pick label",
					Category:    "CafeCat",
					Place:       &appsubject.PlaceAttributesInput{Latitude: &lat, Longitude: &lng, Address: "1 Main St"},
				}
				sub.On("FindOrCreate", ctx, subIn).Return(resolved, nil)

				repo.On("Create", ctx, mock.MatchedBy(func(r *review.Review) bool {
					return r.SubjectID() == subjectRowID && r.Comment() == "body text"
				})).Return(nil)

				_, err = svc.CreateReview(ctx, rev, &subIn)
				require.NoError(t, err)
			},
		},
		{
			name: "create review propagates FindOrCreate error",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				uid := uuid.New()
				rt, err := review.NewRating(3)
				require.NoError(t, err)
				rev, err := review.NewBuilder().UserID(uid).Rating(rt).Comment("body").Build(now)
				require.NoError(t, err)

				subIn := appsubject.SubjectInput{Type: "place", DisplayName: "X", Category: "Y"}
				want := errors.New("subject boom")
				sub.On("FindOrCreate", ctx, subIn).Return((*dsubject.Subject)(nil), want)

				_, err = svc.CreateReview(ctx, rev, &subIn)
				require.ErrorIs(t, err, want)
				repo.AssertNotCalled(t, "Create")
			},
		},
		{
			name: "get review delegates to repository",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				rev := mustReview(t, uuid.New())
				repo.On("FindByID", ctx, rev.ID()).Return(rev, nil)

				out, err := svc.GetReview(ctx, rev.ID())
				require.NoError(t, err)
				require.Equal(t, rev.ID(), out.ID())
			},
		},
		{
			name: "list all reviews sanitizes category",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				params := review.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 10}, Category: "<b>Cafe</b>"}
				repo.On("FindAll", ctx, review.ListParams{PageParams: params.PageParams, Category: "Cafe"}).Return(domain.PagedResult[review.Review]{}, nil)

				_, err := svc.GetAllReviews(ctx, params)
				require.NoError(t, err)
			},
		},
		{
			name: "list reviews by user delegates",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				uid := uuid.New()
				params := domain.PageParams{Page: 1, PerPage: 20}
				repo.On("FindByUserID", ctx, uid, params).Return(domain.PagedResult[review.Review]{}, nil)

				_, err := svc.GetReviewsByUser(ctx, uid, params)
				require.NoError(t, err)
			},
		},
		{
			name: "update review rejects missing subject input",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				owner := uuid.New()
				rid := uuid.New()
				sid := uuid.New()
				created := now.Add(-time.Minute)
				upd := mustReviewWithParams(t, owner, rid, created, 4.5, "x", now, sid)

				_, err := svc.UpdateReview(ctx, owner, upd, nil)
				require.Error(t, err)
				repo.AssertNotCalled(t, "FindByID")
				sub.AssertNotCalled(t, "FindOrCreate")
			},
		},
		{
			name: "update review with SubjectInput replaces subject_id",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				owner := uuid.New()
				oldSid := uuid.New()
				newSid := uuid.New()
				lat, lng := 41.0, -75.0

				rt, err := review.NewRating(4)
				require.NoError(t, err)
				existing, err := review.NewBuilder().
					WithID(uuid.New()).
					WithTimestamps(now.Add(-time.Hour), now.Add(-time.Hour)).
					UserID(owner).
					SubjectID(oldSid).
					Rating(rt).
					Comment("was").
					Build(now.Add(-time.Hour))
				require.NoError(t, err)

				upd, err := review.NewBuilder().
					WithID(existing.ID()).
					UserID(owner).
					Rating(rt).
					Comment("new body").
					Build(now)
				require.NoError(t, err)

				resolved := mustPlaceSubject(t, newSid, now, "New Place Name", "NewCat", lat, lng, "9 Oak Ave")
				subIn := appsubject.SubjectInput{
					Type:        "place",
					DisplayName: "picker",
					Category:    "NewCat",
					Place:       &appsubject.PlaceAttributesInput{Latitude: &lat, Longitude: &lng, Address: "9 Oak Ave"},
				}
				sub.On("FindOrCreate", ctx, subIn).Return(resolved, nil)

				repo.On("FindByID", ctx, upd.ID()).Return(existing, nil)
				repo.On("Update", ctx, mock.MatchedBy(func(r *review.Review) bool {
					return r.SubjectID() == newSid && r.Comment() == "new body"
				})).Return(nil)

				out, err := svc.UpdateReview(ctx, owner, upd, &subIn)
				require.NoError(t, err)
				require.Equal(t, newSid, out.SubjectID())
			},
		},
		{
			name: "update review forbidden for non-owner",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				owner := uuid.New()
				other := uuid.New()
				existing := mustReview(t, owner)
				subIn := appsubject.SubjectInput{Type: "place", DisplayName: "S", Category: "c"}
				upd := mustReviewWithParams(t, owner, existing.ID(), existing.CreatedAt(), 4.5, "comment", now, existing.SubjectID())

				repo.On("FindByID", ctx, upd.ID()).Return(existing, nil)

				_, err := svc.UpdateReview(ctx, other, upd, &subIn)
				require.ErrorIs(t, err, domain.ErrForbidden)
				sub.AssertNotCalled(t, "FindOrCreate")
			},
		},
		{
			name: "delete review success",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				owner := uuid.New()
				rev := mustReview(t, owner)

				repo.On("FindByID", ctx, rev.ID()).Return(rev, nil)
				repo.On("Delete", ctx, rev.ID()).Return(nil)

				err := svc.DeleteReview(ctx, owner, rev.ID())
				require.NoError(t, err)
			},
		},
		{
			name: "delete review forbidden for non-owner",
			run: func(t *testing.T, svc *service, repo *review.MockRepository, sub *appsubject.MockService) {
				ctx := context.Background()
				owner := uuid.New()
				other := uuid.New()
				rev := mustReview(t, owner)

				repo.On("FindByID", ctx, rev.ID()).Return(rev, nil)

				err := svc.DeleteReview(ctx, other, rev.ID())
				require.ErrorIs(t, err, domain.ErrForbidden)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &review.MockRepository{}
			sub := &appsubject.MockService{}
			svc := NewService(repo, sub).(*service)
			svc.now = func() time.Time { return now }
			tc.run(t, svc, repo, sub)
			repo.AssertExpectations(t)
			sub.AssertExpectations(t)
		})
	}
}

func Test_reviewFromSubject(t *testing.T) {
	now := time.Unix(200, 0).UTC()
	uid := uuid.New()
	rid := uuid.New()
	subID := uuid.New()

	rt, err := review.NewRating(4)
	require.NoError(t, err)
	base, err := review.NewBuilder().
		WithID(rid).
		WithTimestamps(now.Add(-time.Minute), now).
		UserID(uid).
		Rating(rt).
		Comment("  hi  ").
		Build(now)
	require.NoError(t, err)

	subj := mustPlaceSubject(t, subID, now, "Display", "SubCat", 1, 2, "Addr")

	out, err := reviewFromSubject(base, subj)
	require.NoError(t, err)
	require.Equal(t, subID, out.SubjectID())
	require.Equal(t, "hi", out.Comment())
}

func mustPlaceSubject(t *testing.T, id uuid.UUID, when time.Time, displayName, category string, lat, lng float64, address string) *dsubject.Subject {
	t.Helper()
	cat, err := dsubject.NewCategory(category)
	require.NoError(t, err)
	la, lo := lat, lng
	attrs, err := dsubject.NewPlaceAttributes(&la, &lo, address)
	require.NoError(t, err)
	s, err := dsubject.NewBuilder().
		Type(dsubject.SubjectTypePlace).
		DisplayName(displayName).
		Category(cat).
		Attributes(attrs).
		WithID(id).
		WithTimestamps(when, when).
		Build(when)
	require.NoError(t, err)
	return s
}

func mustReview(t *testing.T, userID uuid.UUID) *review.Review {
	sid := uuid.New()
	now := time.Now().UTC()
	return mustReviewWithParams(t, userID, uuid.New(), now, 4.5, "comment", now, sid)
}

func mustReviewWithParams(
	t *testing.T,
	userID, reviewID uuid.UUID,
	createdAt time.Time,
	rating float64,
	comment string,
	now time.Time,
	subjectID uuid.UUID,
) *review.Review {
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
