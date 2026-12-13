-- Connections and credential leases.
-- Queries that touch ciphertext, wrapped_data_key or credential_leases.secret_hash only succeed for
-- the yari_broker role (column privileges, migration 00006). The rest also work for yari_app.

-- name: ListConnections :many
SELECT id, organization_id, workspace_id, provider, name, auth_method, kms_key_ref, created_at, rotated_at
FROM connections
ORDER BY provider, name;

-- name: GetConnectionInfo :one
SELECT id, organization_id, workspace_id, provider, name, auth_method, kms_key_ref, created_at, rotated_at
FROM connections
WHERE id = $1;

-- name: DeleteConnection :execrows
DELETE FROM connections WHERE id = $1;

-- name: InsertConnection :one
INSERT INTO connections (id, organization_id, workspace_id, provider, name, auth_method,
                         ciphertext, wrapped_data_key, kms_key_ref)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, organization_id, workspace_id, provider, name, auth_method, kms_key_ref, created_at, rotated_at;

-- name: RotateConnectionSecret :execrows
UPDATE connections
SET ciphertext = $2, wrapped_data_key = $3, kms_key_ref = $4, rotated_at = now()
WHERE id = $1;

-- name: GetConnectionSecret :one
SELECT id, organization_id, workspace_id, provider, ciphertext, wrapped_data_key, kms_key_ref
FROM connections
WHERE id = $1;

-- name: ListConnectionWrappedKeys :many
SELECT id, wrapped_data_key, kms_key_ref FROM connections ORDER BY id;

-- name: SetConnectionWrappedKey :execrows
UPDATE connections SET wrapped_data_key = $2 WHERE id = $1 AND kms_key_ref = $3;

-- name: ConnectionOrganizations :many
SELECT connection_organizations()::uuid AS organization_id;

-- The Connection a workspace uses for a provider: its own if it has one, else the organization's.
-- name: ResolveConnection :one
SELECT id, organization_id, workspace_id, provider, name, auth_method, kms_key_ref, created_at, rotated_at
FROM connections
WHERE provider = sqlc.arg(provider)
  AND (workspace_id = sqlc.arg(workspace_id) OR workspace_id IS NULL)
ORDER BY workspace_id NULLS LAST
LIMIT 1;

-- name: GetPlanScope :one
SELECT pl.id, pl.organization_id, pl.status, pl.created_by, pl.environment_id, p.workspace_id
FROM plans pl
JOIN environments e ON e.id = pl.environment_id
JOIN projects p ON p.id = e.project_id
WHERE pl.id = $1;

-- name: InsertCredentialLease :one
INSERT INTO credential_leases (id, organization_id, connection_id, plan_id, principal_id, provider,
                               operation, caller, secret_hash, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, organization_id, connection_id, plan_id, principal_id, provider, operation, caller, expires_at, revoked_at, created_at;

-- name: GetCredentialLeaseBySecret :one
SELECT id, organization_id, connection_id, plan_id, principal_id, provider, operation, caller, expires_at, revoked_at, created_at
FROM credential_leases
WHERE secret_hash = $1;

-- name: RevokeCredentialLeasesForPlan :execrows
UPDATE credential_leases SET revoked_at = now()
WHERE plan_id = $1 AND revoked_at IS NULL;

-- name: CredentialLeaseOrganization :one
SELECT credential_lease_organization($1)::uuid;
