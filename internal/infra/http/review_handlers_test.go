package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	appreview "github.com/lpatouchas/bebahapahapa-reviews/internal/app/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	domainreview "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/middleware"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type reviewHandlerDeps struct {
	Rev   *appreview.MockService
	Views *appreview.MockViewService
}

func TestReviewHandlers_TableDriven(t *testing.T) {
	type tc struct {
		name           string
		method         string
		path           string
		body           string
		withUserID     bool
		routePattern   string
		handlerFactory func(reviewHandlerDeps) http.Handler
		setup          func(*testing.T, reviewHandlerDeps) string
		expectedStatus int
		assertBody     func(*testing.T, *httptest.ResponseRecorder)
	}

	tests := []tc{
		{
			name:   "listReviews ok",
			method: http.MethodGet,
			path:   "/reviews?page=2&per_page=5&category=Cafe",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviews(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				sid := uuid.New()
				rev := mustDomainReviewWithParams(t, uuid.New(), uuid.New(), sid, 4.5, "Nice")
				params := domainreview.ListParams{PageParams: domain.PageParams{Page: 2, PerPage: 5}, Category: "Cafe"}
				v := &appreview.ReviewView{Review: rev, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 0}
				d.Views.On("List", mock.Anything, params).Return(domain.NewPagedResult([]appreview.ReviewView{*v}, 1, params.PageParams), nil)
				return ""
			},
			expectedStatus: http.StatusOK,
			assertBody: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var got dto.PaginatedResponse[dto.ReviewResponse]
				require.NoError(t, json.NewDecoder(rr.Body).Decode(&got))
				require.Equal(t, int64(1), got.Total)
				require.Len(t, got.Items, 1)
			},
		},
		{
			name:   "listReviews by subject_id and exclude_review_id",
			method: http.MethodGet,
			path:   "",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviews(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				sid := uuid.New()
				ex := uuid.New()
				rev := mustDomainReviewWithParams(t, uuid.New(), uuid.New(), sid, 4.5, "Nice")
				pp := domain.PageParams{Page: 1, PerPage: 20}
				v := &appreview.ReviewView{Review: rev, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 2}
				d.Views.On("ListBySubject", mock.Anything, sid, &ex, pp).Return(domain.NewPagedResult([]appreview.ReviewView{*v}, 1, pp), nil)
				return "/reviews?subject_id=" + sid.String() + "&exclude_review_id=" + ex.String()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "listReviews invalid subject_id",
			method: http.MethodGet,
			path:   "/reviews?subject_id=not-a-uuid",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviews(d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "listReviews default paging",
			method: http.MethodGet,
			path:   "/reviews",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviews(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				expected := domainreview.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 20}, Category: ""}
				d.Views.On("List", mock.Anything, expected).Return(domain.PagedResult[appreview.ReviewView]{}, nil)
				return ""
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:         "listReviewsByUser invalid user id",
			method:       http.MethodGet,
			path:         "/users/not-uuid/reviews",
			routePattern: "/users/{id}/reviews",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviewsByUser(d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:         "listReviewsByUser ok",
			method:       http.MethodGet,
			routePattern: "/users/{id}/reviews",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return listReviewsByUser(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				uid := uuid.New()
				sid := uuid.New()
				rev := mustDomainReviewWithParams(t, uid, uuid.New(), sid, 4.5, "Nice")
				params := domain.PageParams{Page: 1, PerPage: 10}
				v := &appreview.ReviewView{Review: rev, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 0}
				d.Views.On("ListByUser", mock.Anything, uid, params).Return(domain.NewPagedResult([]appreview.ReviewView{*v}, 1, params), nil)
				return "/users/" + uid.String() + "/reviews?page=1&per_page=10"
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "createReview unauthorized",
			method:     http.MethodPost,
			path:       "/reviews",
			body:       `{}`,
			withUserID: false,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return createReview(d.Rev, d.Views)
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "createReview invalid json",
			method:     http.MethodPost,
			path:       "/reviews",
			body:       `{"subject_name":`,
			withUserID: true,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return createReview(d.Rev, d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "createReview missing subject",
			method:     http.MethodPost,
			path:       "/reviews",
			withUserID: true,
			body:       `{"rating": 4, "comment": "only"}`,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return createReview(d.Rev, d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "createReview ok",
			method:     http.MethodPost,
			path:       "/reviews",
			withUserID: true,
			body: `{
	  "rating": 5,
	  "comment": "Great",
	  "subject": {
	    "type": "place",
	    "display_name": "Mama Roux",
	    "category": "restaurant",
	    "external_ref": {"provider": "google_maps", "external_id": "ChIJx"},
	    "place": {"latitude": 37.98, "longitude": 23.72, "address": "Athens"}
	  }
	}`,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return createReview(d.Rev, d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				uid := uuid.New()
				sid := uuid.New()
				out := mustDomainReviewWithParams(t, uid, uuid.New(), sid, 5, "Great")
				d.Rev.On("CreateReview", mock.Anything, mock.MatchedBy(func(r *domainreview.Review) bool {
					return r.UserID() == uid && r.SubjectID() == uuid.Nil && r.Comment() == "Great"
				}), mock.Anything).Return(out, nil)
				d.Views.On("Get", mock.Anything, out.ID()).Return(&appreview.ReviewView{
					Review: out, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 3,
				}, nil)
				return uid.String()
			},
			expectedStatus: http.StatusCreated,
			assertBody: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var got dto.ReviewResponse
				require.NoError(t, json.NewDecoder(rr.Body).Decode(&got))
				require.NotNil(t, got.Subject)
				require.Equal(t, "place", got.Subject.Type)
				require.Equal(t, int64(3), got.SubjectReviewsTotal)
			},
		},
		{
			name:         "getReview invalid id",
			method:       http.MethodGet,
			path:         "/reviews/not-uuid",
			routePattern: "/reviews/{id}",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return getReview(d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:         "getReview not found",
			method:       http.MethodGet,
			routePattern: "/reviews/{id}",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return getReview(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				rid := uuid.New()
				d.Views.On("Get", mock.Anything, rid).Return((*appreview.ReviewView)(nil), domain.ErrNotFound)
				return "/reviews/" + rid.String()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:         "getReview ok",
			method:       http.MethodGet,
			routePattern: "/reviews/{id}",
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return getReview(d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				uid := uuid.New()
				sid := uuid.New()
				rev := mustDomainReviewWithParams(t, uid, uuid.New(), sid, 4.5, "Nice")
				d.Views.On("Get", mock.Anything, rev.ID()).Return(&appreview.ReviewView{Review: rev, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 0}, nil)
				return "/reviews/" + rev.ID().String()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "updateReview unauthorized",
			method:     http.MethodPut,
			path:       "/reviews/" + uuid.NewString(),
			body:       `{}`,
			withUserID: false,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return updateReview(d.Rev, d.Views)
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:         "updateReview invalid uuid",
			method:       http.MethodPut,
			routePattern: "/reviews/{id}",
			path:         "/reviews/not-uuid",
			body:         `{}`,
			withUserID:   true,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return updateReview(d.Rev, d.Views)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:         "updateReview ok",
			method:       http.MethodPut,
			routePattern: "/reviews/{id}",
			withUserID:   true,
			body: `{
	  "rating": 4.0,
	  "comment": "Updated comment",
	  "subject": {
	    "type": "place",
	    "display_name": "Updated",
	    "category": "Park",
	    "place": {"latitude": 40.0, "longitude": -73.0, "address": ""}
	  }
}`,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return updateReview(d.Rev, d.Views)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				uid := uuid.New()
				rid := uuid.New()
				sid := uuid.New()
				out := mustDomainReviewWithParams(t, uid, rid, sid, 4.0, "Updated comment")
				d.Rev.On("UpdateReview", mock.Anything, uid, mock.AnythingOfType("*review.Review"), mock.Anything).Return(out, nil)
				d.Views.On("Get", mock.Anything, out.ID()).Return(&appreview.ReviewView{Review: out, Subject: mustPlaceSubject(t, sid), SubjectReviewsTotal: 0}, nil)
				return uid.String() + ":/reviews/" + rid.String()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "deleteReview unauthorized",
			method:     http.MethodDelete,
			path:       "/reviews/" + uuid.NewString(),
			withUserID: false,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return deleteReview(d.Rev)
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:         "deleteReview invalid id",
			method:       http.MethodDelete,
			routePattern: "/reviews/{id}",
			path:         "/reviews/not-uuid",
			withUserID:   true,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return deleteReview(d.Rev)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:         "deleteReview ok",
			method:       http.MethodDelete,
			routePattern: "/reviews/{id}",
			withUserID:   true,
			handlerFactory: func(d reviewHandlerDeps) http.Handler {
				return deleteReview(d.Rev)
			},
			setup: func(t *testing.T, d reviewHandlerDeps) string {
				uid := uuid.New()
				rid := uuid.New()
				d.Rev.On("DeleteReview", mock.Anything, uid, rid).Return(nil)
				return uid.String() + ":/reviews/" + rid.String()
			},
			expectedStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := reviewHandlerDeps{Rev: &appreview.MockService{}, Views: &appreview.MockViewService{}}
			path := tt.path
			var testUID uuid.UUID

			if tt.setup != nil {
				setupOut := tt.setup(t, deps)
				if tt.name == "createReview ok" {
					testUID = uuid.MustParse(setupOut)
				}
				if tt.name == "updateReview ok" || tt.name == "deleteReview ok" {
					parts := bytes.Split([]byte(setupOut), []byte(":"))
					require.Len(t, parts, 2)
					testUID = uuid.MustParse(string(parts[0]))
					path = string(parts[1])
				}
				if path == "" && setupOut != "" && tt.name != "createReview ok" && tt.name != "updateReview ok" && tt.name != "deleteReview ok" {
					path = setupOut
				}
			}

			if path == "" {
				path = "/"
			}

			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, path, bytes.NewBufferString(tt.body))
			} else {
				req = httptest.NewRequest(tt.method, path, nil)
			}

			if tt.withUserID {
				if testUID == uuid.Nil {
					testUID = uuid.New()
				}
				req = req.WithContext(middleware.WithUserID(context.Background(), testUID))
			}

			rr := httptest.NewRecorder()
			h := tt.handlerFactory(deps)
			if tt.routePattern != "" {
				r := chi.NewRouter()
				switch tt.method {
				case http.MethodGet:
					r.Get(tt.routePattern, h.ServeHTTP)
				case http.MethodPost:
					r.Post(tt.routePattern, h.ServeHTTP)
				case http.MethodPut:
					r.Put(tt.routePattern, h.ServeHTTP)
				case http.MethodDelete:
					r.Delete(tt.routePattern, h.ServeHTTP)
				}
				r.ServeHTTP(rr, req)
			} else {
				h.ServeHTTP(rr, req)
			}

			require.Equal(t, tt.expectedStatus, rr.Code)
			if tt.assertBody != nil {
				tt.assertBody(t, rr)
			}
			deps.Rev.AssertExpectations(t)
			deps.Views.AssertExpectations(t)
		})
	}
}

func mustDomainReview(t *testing.T, userID uuid.UUID) *domainreview.Review {
	sid := uuid.New()
	return mustDomainReviewWithParams(t, userID, uuid.New(), sid, 4.5, "Nice")
}

func mustDomainReviewWithParams(
	t *testing.T,
	userID, reviewID, subjectID uuid.UUID,
	rating float64,
	comment string,
) *domainreview.Review {
	t.Helper()
	rt, err := domainreview.NewRating(rating)
	require.NoError(t, err)
	rev, err := domainreview.NewBuilder().
		WithID(reviewID).
		WithTimestamps(time.Now().UTC(), time.Now().UTC()).
		UserID(userID).
		SubjectID(subjectID).
		Rating(rt).
		Comment(comment).
		Build(time.Now().UTC())
	require.NoError(t, err)
	return rev
}

func mustPlaceSubject(t *testing.T, id uuid.UUID) *dsubject.Subject {
	t.Helper()
	attrs, err := dsubject.NewPlaceAttributes(ptrf(1.0), ptrf(2.0), "")
	require.NoError(t, err)
	ref, err := dsubject.NewExternalRef(dsubject.SubjectTypePlace, "google_maps", "ChIJx")
	require.NoError(t, err)
	cat, err := dsubject.NewCategory("")
	require.NoError(t, err)
	sub, err := dsubject.NewBuilder().
		WithID(id).
		WithTimestamps(time.Now().UTC(), time.Now().UTC()).
		Type(dsubject.SubjectTypePlace).
		DisplayName("Mama Roux").
		Category(cat).
		ExternalRef(&ref).
		Attributes(attrs).
		Build(time.Now().UTC())
	require.NoError(t, err)
	return sub
}

func ptrf(f float64) *float64 { return &f }
