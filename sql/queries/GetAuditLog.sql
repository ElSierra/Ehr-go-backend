-- name: GetAuditLog :many
SELECT action,
entity_type,
entity_id,
timestamp,
created_at
FROM audit_logs
WHERE created_by = $1
ORDER BY timestamp DESC;
