-- name: CreateIncident :one
INSERT INTO incidents (title, description, severity, status)
VALUES ($1, $2, $3, $4)
RETURNING id, title, description, severity, status, created_at, updated_at;

-- name: GetIncident :one
SELECT id, title, description, severity, status, created_at, updated_at
FROM incidents
WHERE id = $1;

-- name: ListIncidentEvents :many
SELECT id, incident_id, event_type, message, metadata, occurred_at
FROM incident_events
WHERE incident_id = $1
ORDER BY occurred_at ASC;

-- name: CreateDocument :one
INSERT INTO documents (source, title, content, metadata)
VALUES ($1, $2, $3, $4)
RETURNING id, source, title, content, metadata, created_at;
