-- name: CreateAuditLog :exec
INSERT INTO audit_logs (user_role, action, entity_type, entity_id, created_by)
VALUES ($1, $2, $3, $4, $5);