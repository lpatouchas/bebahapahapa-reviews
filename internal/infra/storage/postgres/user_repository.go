package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/storage/postgres/model"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	_, err := r.pool.Exec(ctx, userInsertQuery,
		u.ID, u.Username, u.Email, u.PasswordHash, u.DisplayName, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	row, err := r.pool.Query(ctx, userFindByIDQuery, id)
	if err != nil {
		return nil, err
	}
	u, err := pgx.CollectOneRow(row, pgx.RowToAddrOfStructByName[model.UserRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return rowToUser(u), nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	row, err := r.pool.Query(ctx, userFindByEmailQuery, strings.TrimSpace(email))
	if err != nil {
		return nil, err
	}
	u, err := pgx.CollectOneRow(row, pgx.RowToAddrOfStructByName[model.UserRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return rowToUser(u), nil
}

func (r *UserRepository) FindAll(ctx context.Context, params domain.PageParams) (domain.PagedResult[user.User], error) {
	params = domain.NormalizePageParams(params)
	var total int64
	if err := r.pool.QueryRow(ctx, userCountAllQuery).Scan(&total); err != nil {
		return domain.PagedResult[user.User]{}, err
	}
	rows, err := r.pool.Query(ctx, userFindAllQuery, params.Limit(), params.Offset())
	if err != nil {
		return domain.PagedResult[user.User]{}, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.UserRow])
	if err != nil {
		return domain.PagedResult[user.User]{}, err
	}
	out := make([]user.User, 0, len(list))
	for _, row := range list {
		out = append(out, *rowToUser(row))
	}
	return domain.NewPagedResult(out, total, params), nil
}

func (r *UserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var n int
	err := r.pool.QueryRow(ctx, userExistsByUsernameQuery, strings.TrimSpace(username)).Scan(&n)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var n int
	err := r.pool.QueryRow(ctx, userExistsByEmailQuery, strings.TrimSpace(email)).Scan(&n)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func rowToUser(row *model.UserRow) *user.User {
	return &user.User{
		ID:           row.ID,
		Username:     row.Username,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		DisplayName:  row.DisplayName,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "23505")
}
