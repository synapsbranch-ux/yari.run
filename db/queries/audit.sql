-- name: InsertAuditEvent :one
INSERT INTO audit_events (organization_id, principal_id, action, scope_type, scope_id, target, plan_id, agent_session_id, metadata)
VALUES (@organization_id, @principal_id, @action, @scope_type, @scope_id, @target, sqlc.narg('plan_id'), sqlc.narg('agent_session_id'), @metadata)
RETURNING *;

-- name: ListAuditEvents :many
-- Keyset pagination, newest first. before_id of 0 means the first page.
SELECT * FROM audit_events
WHERE (@before_id::bigint = 0 OR id < @before_id)
  AND (sqlc.narg('scope_type')::text IS NULL OR (scope_type = sqlc.narg('scope_type') AND scope_id = sqlc.narg('scope_id')::uuid))
  AND (@action_prefix::text = '' OR starts_with(action, @action_prefix::text))
  AND (sqlc.narg('principal_id')::uuid IS NULL OR principal_id = sqlc.narg('principal_id')::uuid)
  AND (@principal_kind::text = '' OR principal_id IN (
    SELECT p.id FROM principals p WHERE p.kind = @principal_kind::text))
  AND (sqlc.narg('since')::timestamptz IS NULL OR occurred_at >= sqlc.narg('since')::timestamptz)
  AND (sqlc.narg('until')::timestamptz IS NULL OR occurred_at < sqlc.narg('until')::timestamptz)
ORDER BY id DESC
LIMIT @page_size;

-- name: AuditCursor :one
-- The newest event id and the database clock, where a notification stream starts.
SELECT coalesce(max(id), 0)::bigint AS id, now()::timestamptz AS at FROM audit_events;

-- name: ListNotifiableEventsAfter :many
-- Oldest first after a cursor, only the actions that can become notifications.
SELECT * FROM audit_events
WHERE id > @after_id
  AND action = ANY(@actions::text[])
ORDER BY id
LIMIT @page_size;

-- name: ListLateNotifiableEvents :many
-- Events at or below the cursor that are recent. Ids are taken at insert and transactions commit
-- in any order, so a lower id can become visible after a higher one was already read.
SELECT * FROM audit_events
WHERE id <= @after_id
  AND occurred_at >= greatest(@since::timestamptz, now() - make_interval(secs => @window_seconds::int))
  AND action = ANY(@actions::text[])
ORDER BY id
LIMIT 500;
