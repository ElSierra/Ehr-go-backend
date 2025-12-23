-- name: InsertAccessToken :one
INSERT INTO tokens ( user_id, token, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token, expires_at, created_at;