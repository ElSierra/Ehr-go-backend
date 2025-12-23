-- name: CreateUser :one
INSERT INTO users (email, password_hash, role, gender)
VALUES ($1, $2, $3, $4)
RETURNING id;

