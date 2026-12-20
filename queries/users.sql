-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW())
RETURNING *;