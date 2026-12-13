-- name: CreateOrganization :one
INSERT INTO organizations (id, slug, name) VALUES (@id, @slug, @name) RETURNING *;

-- name: GetOrganization :one
SELECT * FROM organizations WHERE id = @id;

-- name: ListOrganizations :many
-- Row-level security limits this to the current tenant.
SELECT * FROM organizations ORDER BY created_at;

-- name: CreatePrincipal :one
INSERT INTO principals (id, organization_id, kind, user_id, display_name)
VALUES (@id, @organization_id, @kind, sqlc.narg('user_id'), @display_name)
RETURNING *;

-- name: GetPrincipal :one
SELECT * FROM principals WHERE id = @id;

-- name: GetHumanPrincipal :one
SELECT * FROM principals WHERE user_id = @user_id;

-- name: GetAgentPrincipalByName :one
SELECT * FROM principals WHERE kind = 'agent' AND display_name = @display_name;

-- name: ListPrincipals :many
SELECT * FROM principals ORDER BY created_at;

-- name: CreateAPIToken :one
INSERT INTO api_tokens (id, organization_id, principal_id, token_hash, prefix, label, expires_at)
VALUES (@id, @organization_id, @principal_id, @token_hash, @prefix, @label, @expires_at)
RETURNING *;

-- name: RevokeAPIToken :execrows
UPDATE api_tokens SET revoked_at = now() WHERE id = @id AND revoked_at IS NULL;

-- name: RevokeAPITokensForPrincipal :execrows
UPDATE api_tokens SET revoked_at = now() WHERE principal_id = @principal_id AND revoked_at IS NULL;

-- name: GetAPIToken :one
SELECT * FROM api_tokens WHERE id = @id;

-- name: RevokeAPITokensByLabel :execrows
UPDATE api_tokens SET revoked_at = now() WHERE label = @label AND revoked_at IS NULL;

-- name: GetServiceByName :one
SELECT * FROM services WHERE project_id = @project_id AND name = @name;

-- name: ListPrincipalsWithUsers :many
-- Principals of the current Organization (row-level security), with the user's email for humans.
SELECT p.id, p.organization_id, p.kind, p.display_name, p.created_at,
       COALESCE(u.email, '')::text AS email,
       COALESCE(NULLIF(u.display_name, ''), p.display_name)::text AS user_display_name
FROM principals p
LEFT JOIN users u ON u.id = p.user_id
ORDER BY p.kind, p.created_at;

-- name: ListAPITokens :many
-- Every token of the current Organization (row-level security), newest first. No hashes.
SELECT id, principal_id, prefix, label, created_at, expires_at, revoked_at, last_used_at
FROM api_tokens ORDER BY created_at DESC;

-- name: ListAPITokensForPrincipal :many
SELECT id, principal_id, prefix, label, created_at, expires_at, revoked_at, last_used_at
FROM api_tokens WHERE principal_id = @principal_id ORDER BY created_at DESC;

-- name: TouchAPIToken :exec
-- Records a use, at most once a minute per token.
UPDATE api_tokens SET last_used_at = now()
WHERE token_hash = @token_hash
  AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute');
