-- name: GetPatient :one
SELECT *
FROM patients
WHERE id = $1;