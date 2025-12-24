-- +goose Up

ALTER TABLE encounters
ADD COLUMN clinician_role user_role;



-- +goose Down

ALTER TABLE encounters
DROP COLUMN clinician_role;
