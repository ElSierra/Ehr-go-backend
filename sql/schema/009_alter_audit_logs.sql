-- +goose Up
ALTER TABLE audit_logs
ADD COLUMN created_by UUID NOT NULL;

-- Optional: if you have a users table
-- ALTER TABLE audit_logs
-- ADD CONSTRAINT fk_audit_logs_created_by
-- FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE audit_logs
DROP COLUMN IF EXISTS created_by;
