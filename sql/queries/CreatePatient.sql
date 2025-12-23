-- name: CreatePatient :one
INSERT INTO patients (full_name, date_of_birth, gender, phone)
VALUES ($1, $2, $3, $4)
RETURNING *;