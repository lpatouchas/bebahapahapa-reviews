package postgres

const (
	subjectInsertPlainQuery = `
INSERT INTO subjects (id, type, provider, external_id, display_name, category, attributes, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
RETURNING id, type, provider, external_id, display_name, category, attributes, created_at, updated_at`

	subjectInsertOnConflictNothingQuery = `
INSERT INTO subjects (id, type, provider, external_id, display_name, category, attributes, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
ON CONFLICT (type, provider, external_id) WHERE (provider IS NOT NULL AND external_id IS NOT NULL) DO NOTHING
RETURNING id, type, provider, external_id, display_name, category, attributes, created_at, updated_at`

	subjectSelectByIDQuery = `
SELECT id, type, provider, external_id, display_name, category, attributes, created_at, updated_at
FROM subjects WHERE id = $1`

	subjectSelectByExternalRefQuery = `
SELECT id, type, provider, external_id, display_name, category, attributes, created_at, updated_at
FROM subjects WHERE type = $1 AND provider = $2 AND external_id = $3`

	subjectSelectByIDsQuery = `
SELECT id, type, provider, external_id, display_name, category, attributes, created_at, updated_at
FROM subjects WHERE id = ANY($1::uuid[])`
)
