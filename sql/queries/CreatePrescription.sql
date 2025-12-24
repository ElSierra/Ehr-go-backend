
-- name: CreatePrescription :one
INSERT INTO prescriptions (encounter_id,drug_name,dosage,frequency,duration,created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, encounter_id, drug_name, dosage, frequency, duration, created_by, created_at;