-- +goose Up
CREATE INDEX idx_encounters_patient_id ON encounters(patient_id);
CREATE INDEX idx_prescriptions_encounter_id ON prescriptions(encounter_id);
CREATE INDEX idx_audit_entity ON audit_logs(entity_type, entity_id);
-- +goose Down
DROP INDEX IF EXISTS idx_encounters_patient_id;
DROP INDEX IF EXISTS idx_prescriptions_encounter_id;
DROP INDEX IF EXISTS idx_audit_entity;