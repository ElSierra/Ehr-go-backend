-- name: GetAllPatients :many
SELECT id, full_name, date_of_birth, gender, phone, created_at, updated_at
FROM patients;
