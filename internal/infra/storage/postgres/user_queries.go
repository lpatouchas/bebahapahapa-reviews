package postgres

const (
	userInsertQuery = `
INSERT INTO users (id, username, email, password_hash, display_name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

	userFindByIDQuery = `
SELECT id, username, email, password_hash, display_name, created_at, updated_at
FROM users WHERE id = $1`

	userFindByEmailQuery = `
SELECT id, username, email, password_hash, display_name, created_at, updated_at
FROM users WHERE lower(email) = lower($1)`

	userCountAllQuery = `SELECT COUNT(*) FROM users`

	userFindAllQuery = `
SELECT id, username, email, password_hash, display_name, created_at, updated_at
FROM users
ORDER BY created_at ASC
LIMIT $1 OFFSET $2`

	userExistsByUsernameQuery = `SELECT 1 FROM users WHERE lower(username) = lower($1) LIMIT 1`
	userExistsByEmailQuery    = `SELECT 1 FROM users WHERE lower(email) = lower($1) LIMIT 1`
)
