package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/require"
)

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "migrations"))
}

func integrationDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		t.Skip("set INTEGRATION_DATABASE_URL for integration tests (see README)")
	}
	return dsn
}

func setupTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	dsn := integrationDSN(t)

	mig, err := migrate.New("file://"+filepath.ToSlash(migrationsDir(t)), dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = mig.Close() })
	if err := mig.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		require.NoError(t, err)
	}

	pool, err := NewPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return ctx, pool
}

func TestUserRepository_integration(t *testing.T) {
	ctx, pool := setupTestDB(t)
	repo := NewUserRepository(pool)

	sfx := uuid.NewString()[:8]
	now := time.Unix(1000, 0).UTC()
	u, err := user.NewUser("john_"+sfx, "john_"+sfx+"@example.com", "hash", "John", now)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, u))

	got, err := repo.FindByID(ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, u.Username, got.Username)

	got2, err := repo.FindByEmail(ctx, "JOHN_"+sfx+"@EXAMPLE.COM")
	require.NoError(t, err)
	require.Equal(t, u.ID, got2.ID)

	exists, err := repo.ExistsByUsername(ctx, "john_"+sfx)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.ExistsByEmail(ctx, "john_"+sfx+"@example.com")
	require.NoError(t, err)
	require.True(t, exists)

	page, err := repo.FindAll(ctx, domain.PageParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	require.GreaterOrEqual(t, page.Total, int64(1))
	require.NotEmpty(t, page.Items)

	err = repo.Create(ctx, u)
	require.ErrorIs(t, err, domain.ErrAlreadyExists)
}

func TestReviewRepository_integration(t *testing.T) {
	ctx, pool := setupTestDB(t)
	uRepo := NewUserRepository(pool)
	rRepo := NewReviewRepository(pool)

	sfx := uuid.NewString()[:8]
	now := time.Unix(2000, 0).UTC()
	u, err := user.NewUser("jane_"+sfx, "jane_"+sfx+"@example.com", "hash", "Jane", now)
	require.NoError(t, err)
	require.NoError(t, uRepo.Create(ctx, u))

	subjID := uuid.New()
	_, err = pool.Exec(ctx, `
INSERT INTO subjects (id, type, display_name, category, attributes, created_at, updated_at)
VALUES ($1, 'place', 'Central Park', 'Park', '{"latitude":40,"longitude":-73,"address":"CP"}'::jsonb, $2, $2)`, subjID, now)
	require.NoError(t, err)

	rt, err := review.NewRating(4.5)
	require.NoError(t, err)
	rev, err := review.NewBuilder().
		UserID(u.ID).
		SubjectID(subjID).
		Rating(rt).
		Comment("Lovely").
		Metadata([]byte(`{"k":"v"}`)).
		Build(now)
	require.NoError(t, err)
	require.NoError(t, rRepo.Create(ctx, rev))

	got, err := rRepo.FindByID(ctx, rev.ID())
	require.NoError(t, err)
	require.Equal(t, subjID, got.SubjectID())

	all, err := rRepo.FindAll(ctx, review.ListParams{PageParams: domain.PageParams{Page: 1, PerPage: 10}, Category: "Park"})
	require.NoError(t, err)
	require.GreaterOrEqual(t, all.Total, int64(1))

	byUser, err := rRepo.FindByUserID(ctx, u.ID, domain.PageParams{Page: 1, PerPage: 10})
	require.NoError(t, err)
	require.GreaterOrEqual(t, byUser.Total, int64(1))

	rt2, err := review.NewRating(3.0)
	require.NoError(t, err)
	updated, err := review.NewBuilder().
		WithID(rev.ID()).
		WithTimestamps(rev.CreatedAt(), now.Add(time.Hour)).
		UserID(u.ID).
		SubjectID(subjID).
		Rating(rt2).
		Comment("Still good").
		Build(now.Add(time.Hour))
	require.NoError(t, err)
	require.NoError(t, rRepo.Update(ctx, updated))

	require.NoError(t, rRepo.Delete(ctx, rev.ID()))
	_, err = rRepo.FindByID(ctx, rev.ID())
	require.ErrorIs(t, err, domain.ErrNotFound)

	err = rRepo.Update(ctx, updated)
	require.ErrorIs(t, err, domain.ErrNotFound)

	err = rRepo.Delete(ctx, uuid.New())
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestReviewRepository_subjectIDRequired(t *testing.T) {
	ctx, pool := setupTestDB(t)
	uRepo := NewUserRepository(pool)
	rRepo := NewReviewRepository(pool)

	sfx := uuid.NewString()[:8]
	now := time.Unix(3100, 0).UTC()
	u, err := user.NewUser("nilsid_"+sfx, "nilsid_"+sfx+"@example.com", "hash", "N", now)
	require.NoError(t, err)
	require.NoError(t, uRepo.Create(ctx, u))

	rt, err := review.NewRating(4.0)
	require.NoError(t, err)
	rev, err := review.NewBuilder().
		UserID(u.ID).
		SubjectID(uuid.Nil).
		Rating(rt).
		Comment("x").
		Build(now)
	require.NoError(t, err)
	require.Error(t, rRepo.Create(ctx, rev))
}
