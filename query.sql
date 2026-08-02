-- name: CreateUser :one
INSERT INTO USERS (email, password_hash)
VALUES ($1, $2)
RETURNING user_id, email, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT user_id, email, password_hash, created_at, updated_at
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT user_id, email, created_at, updated_at
FROM users
WHERE user_id = $1;

-- name: ListNotesByUserID :many
SELECT note_id, user_id, title, body, created_at, updated_at
FROM notes
WHERE user_id = $1
ORDER BY updated_at DESC;

-- name: CreateNote :one
INSERT INTO notes (user_id, title, body)
VALUES ($1, $2, $3)
RETURNING note_id, user_id, title, body, created_at, updated_at;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (user_id, token, user_agent, ip_address, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING token_id, user_id, expires_at, created_at;

-- name: GetRefreshToken :one
SELECT token_id, user_id, expires_at, revoked_at
FROM refresh_tokens
WHERE token = $1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token = $1;
