-- name: CreateEncounters :one
INSERT INTO encounters (patient_id, notes, clinician_id, clinician_role)
VALUES ($1, $2, $3, $4)
RETURNING *;