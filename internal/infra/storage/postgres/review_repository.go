package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/storage/postgres/model"
)

type ReviewRepository struct {
	pool *pgxpool.Pool
}

func NewReviewRepository(pool *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{pool: pool}
}

func (r *ReviewRepository) Create(ctx context.Context, rev *review.Review) error {
	if rev.SubjectID() == uuid.Nil {
		return fmt.Errorf("subject_id is required")
	}
	meta := rev.Metadata()
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	_, err := r.pool.Exec(ctx, reviewInsertQuery,
		rev.ID(), rev.UserID(), rev.SubjectID(), rev.Rating().Float64(), rev.Comment(), meta, rev.CreatedAt(), rev.UpdatedAt(),
	)
	return err
}

func (r *ReviewRepository) FindByID(ctx context.Context, id uuid.UUID) (*review.Review, error) {
	rows, err := r.pool.Query(ctx, reviewFindByIDQuery, id)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.ReviewRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return rowToReview(row)
}

func (r *ReviewRepository) FindAll(ctx context.Context, params review.ListParams) (domain.PagedResult[review.Review], error) {
	params.PageParams = domain.NormalizePageParams(params.PageParams)
	category := strings.TrimSpace(params.Category)

	var total int64
	var err error
	if category == "" {
		err = r.pool.QueryRow(ctx, reviewCountAllQuery).Scan(&total)
	} else {
		err = r.pool.QueryRow(ctx, reviewCountByCategoryQuery, category).Scan(&total)
	}
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}

	var rows pgx.Rows
	if category == "" {
		rows, err = r.pool.Query(ctx, reviewFindAllQuery, params.Limit(), params.Offset())
	} else {
		rows, err = r.pool.Query(ctx, reviewFindAllByCategoryQuery, category, params.Limit(), params.Offset())
	}
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	listRows, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.ReviewRow])
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	out := make([]review.Review, 0, len(listRows))
	for _, row := range listRows {
		rev, err := rowToReview(row)
		if err != nil {
			return domain.PagedResult[review.Review]{}, err
		}
		out = append(out, *rev)
	}
	return domain.NewPagedResult(out, total, params.PageParams), nil
}

func (r *ReviewRepository) FindByUserID(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	params = domain.NormalizePageParams(params)
	var total int64
	if err := r.pool.QueryRow(ctx, reviewCountByUserIDQuery, userID).Scan(&total); err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	rows, err := r.pool.Query(ctx, reviewFindByUserIDQuery, userID, params.Limit(), params.Offset())
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	listRows, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.ReviewRow])
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	out := make([]review.Review, 0, len(listRows))
	for _, row := range listRows {
		rev, err := rowToReview(row)
		if err != nil {
			return domain.PagedResult[review.Review]{}, err
		}
		out = append(out, *rev)
	}
	return domain.NewPagedResult(out, total, params), nil
}

func (r *ReviewRepository) FindBySubjectID(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	params = domain.NormalizePageParams(params)
	var excl any
	if excludeReviewID != nil {
		excl = *excludeReviewID
	} else {
		excl = nil
	}
	var total int64
	if err := r.pool.QueryRow(ctx, reviewCountBySubjectIDQuery, subjectID, excl).Scan(&total); err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	rows, err := r.pool.Query(ctx, reviewFindBySubjectIDQuery, subjectID, excl, params.Limit(), params.Offset())
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	listRows, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.ReviewRow])
	if err != nil {
		return domain.PagedResult[review.Review]{}, err
	}
	out := make([]review.Review, 0, len(listRows))
	for _, row := range listRows {
		rev, err := rowToReview(row)
		if err != nil {
			return domain.PagedResult[review.Review]{}, err
		}
		out = append(out, *rev)
	}
	return domain.NewPagedResult(out, total, params), nil
}

func (r *ReviewRepository) CountBySubjectIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]int64{}, nil
	}
	rows, err := r.pool.Query(ctx, reviewCountBySubjectIDsQuery, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[uuid.UUID]int64)
	for rows.Next() {
		var sid uuid.UUID
		var cnt int64
		if err := rows.Scan(&sid, &cnt); err != nil {
			return nil, err
		}
		out[sid] = cnt
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *ReviewRepository) Update(ctx context.Context, rev *review.Review) error {
	if rev.SubjectID() == uuid.Nil {
		return fmt.Errorf("subject_id is required")
	}
	meta := rev.Metadata()
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	tag, err := r.pool.Exec(ctx, reviewUpdateQuery,
		rev.ID(), rev.SubjectID(), rev.Rating().Float64(), rev.Comment(), meta, rev.UpdatedAt(),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, reviewDeleteQuery, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func rowToReview(row *model.ReviewRow) (*review.Review, error) {
	rt, err := review.NewRating(row.Rating)
	if err != nil {
		return nil, fmt.Errorf("rating: %w", err)
	}
	b := review.NewBuilder().
		WithID(row.ID).
		WithTimestamps(row.CreatedAt, row.UpdatedAt).
		UserID(row.UserID).
		SubjectID(row.SubjectID).
		Rating(rt).
		Comment(row.Comment).
		Metadata(row.Metadata)
	return b.Build(row.UpdatedAt)
}
