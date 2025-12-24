-- +goose Up
-- We give the constraint a name (uq_patients_phone) for easier management later
ALTER TABLE patients 
ADD CONSTRAINT uq_patients_phone UNIQUE (phone);

-- +goose Down
ALTER TABLE patients 
DROP CONSTRAINT uq_patients_phone;