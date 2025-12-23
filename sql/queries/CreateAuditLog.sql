-- name: CreateAuditLog :exec
INSERT INTO audit_logs (user_role, action, entity_type, entity_id)
VALUES ($1, $2, $3, $4);