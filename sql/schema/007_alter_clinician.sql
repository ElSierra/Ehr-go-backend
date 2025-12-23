-- +goose Up

ALTER TABLE encounters
DROP COLUMN clinician_role,
ADD COLUMN clinician_id UUID REFERENCES users(id) ON DELETE SET NULL;


-- +goose Down

ALTER TABLE encounters
DROP COLUMN clinician_id,
ADD COLUMN clinician_role user_role NOT NULL;
