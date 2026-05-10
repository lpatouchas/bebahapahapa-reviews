package postgres

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMigration000005_backfillAndDropLegacy(t *testing.T) {
	dsn := integrationDSN(t)

	mig, err := migrate.New("file://"+filepath.ToSlash(migrationsDir(t)), dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = mig.Close() })

	require.NoError(t, mig.Migrate(4))

	ctx := context.Background()
	pool, err := NewPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	sfx := uuid.NewString()[:8]
	now := time.Unix(9000, 0).UTC()
	userID := uuid.New()
	revLegacy := uuid.New()
	revWithSubj := uuid.New()
	existingSubj := uuid.New()

	_, err = pool.Exec(ctx, `
INSERT INTO users (id, username, email, password_hash, display_name, created_at, updated_at)
VALUES ($1, $2, $3, 'h', 'd', $4, $4)`, userID, "m_"+sfx, "m_"+sfx+"@e.com", now)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
INSERT INTO subjects (id, type, display_name, category, attributes, created_at, updated_at)
VALUES ($1, 'place', 'Existing', 'Food', '{}'::jsonb, $2, $2)`, existingSubj, now)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
INSERT INTO reviews (id, user_id, subject_id, subject_name, category, rating, comment, latitude, longitude, place_name, metadata, created_at, updated_at)
VALUES ($1, $2, NULL, 'Legacy row', 'Park', 4.5, 'c1', 10.0, 20.0, 'PN', '{}'::jsonb, $3, $3)`,
		revLegacy, userID, now)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
INSERT INTO reviews (id, user_id, subject_id, subject_name, category, rating, comment, latitude, longitude, place_name, metadata, created_at, updated_at)
VALUES ($1, $2, $3, 'Has subject', 'Food', 3.0, 'c2', NULL, NULL, NULL, '{}'::jsonb, $4, $4)`,
		revWithSubj, userID, existingSubj, now)
	require.NoError(t, err)

	require.NoError(t, mig.Migrate(5))

	var cnt int
	err = pool.QueryRow(ctx, `
SELECT COUNT(*) FROM information_schema.columns
WHERE table_name = 'reviews' AND column_name IN ('subject_name','category','latitude','longitude','place_name')`).Scan(&cnt)
	require.NoError(t, err)
	require.Equal(t, 0, cnt)

	var nullCount int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE subject_id IS NULL`).Scan(&nullCount)
	require.NoError(t, err)
	require.Equal(t, 0, nullCount)

	var sid uuid.UUID
	err = pool.QueryRow(ctx, `SELECT subject_id FROM reviews WHERE id = $1`, revLegacy).Scan(&sid)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, sid)

	var disp string
	err = pool.QueryRow(ctx, `SELECT display_name FROM subjects WHERE id = $1`, sid).Scan(&disp)
	require.NoError(t, err)
	require.Equal(t, "Legacy row", disp)

	var sid2 uuid.UUID
	err = pool.QueryRow(ctx, `SELECT subject_id FROM reviews WHERE id = $1`, revWithSubj).Scan(&sid2)
	require.NoError(t, err)
	require.Equal(t, existingSubj, sid2)

	_, err = pool.Exec(ctx, `DELETE FROM reviews WHERE id = ANY($1)`, []uuid.UUID{revLegacy, revWithSubj})
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `DELETE FROM subjects WHERE id = ANY($1)`, []uuid.UUID{sid, existingSubj})
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	require.NoError(t, err)

	if err := mig.Migrate(4); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		require.NoError(t, err)
	}
}
