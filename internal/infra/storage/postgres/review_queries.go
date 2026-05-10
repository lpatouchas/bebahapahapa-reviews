package postgres

const (
	reviewInsertQuery = `
INSERT INTO reviews (id, user_id, subject_id, rating, comment, metadata, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	reviewFindByIDQuery = `
SELECT id, user_id, subject_id, rating, comment, metadata, created_at, updated_at
FROM reviews WHERE id = $1`

	reviewCountAllQuery = `SELECT COUNT(*) FROM reviews`

	reviewCountByCategoryQuery = `
SELECT COUNT(*) FROM reviews r
JOIN subjects s ON s.id = r.subject_id
WHERE s.category = $1`

	reviewFindAllQuery = `
SELECT r.id, r.user_id, r.subject_id, r.rating, r.comment, r.metadata, r.created_at, r.updated_at
FROM reviews r
ORDER BY r.created_at DESC
LIMIT $1 OFFSET $2`

	reviewFindAllByCategoryQuery = `
SELECT r.id, r.user_id, r.subject_id, r.rating, r.comment, r.metadata, r.created_at, r.updated_at
FROM reviews r
JOIN subjects s ON s.id = r.subject_id
WHERE s.category = $1
ORDER BY r.created_at DESC
LIMIT $2 OFFSET $3`

	reviewCountByUserIDQuery = `SELECT COUNT(*) FROM reviews WHERE user_id = $1`

	reviewFindByUserIDQuery = `
SELECT id, user_id, subject_id, rating, comment, metadata, created_at, updated_at
FROM reviews
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3`

	reviewCountBySubjectIDQuery = `
SELECT COUNT(*) FROM reviews
WHERE subject_id = $1
  AND ($2::uuid IS NULL OR id <> $2::uuid)`

	reviewFindBySubjectIDQuery = `
SELECT id, user_id, subject_id, rating, comment, metadata, created_at, updated_at
FROM reviews
WHERE subject_id = $1
  AND ($2::uuid IS NULL OR id <> $2::uuid)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4`

	reviewCountBySubjectIDsQuery = `
SELECT subject_id, COUNT(*)::bigint
FROM reviews
WHERE subject_id = ANY($1::uuid[])
GROUP BY subject_id`

	reviewUpdateQuery = `
UPDATE reviews
SET subject_id = $2, rating = $3, comment = $4, metadata = $5, updated_at = $6
WHERE id = $1`

	reviewDeleteQuery = `DELETE FROM reviews WHERE id = $1`
)
