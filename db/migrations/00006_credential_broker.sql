-- +goose Up
-- The credential broker (cmd/broker) is the only process that may read Connection secrets.
-- It connects as its own login role, yari_broker. The application role keeps read access to the
-- descriptive columns of a Connection only (column privileges), so the API, the worker and the
-- MCP server cannot read ciphertext or wrapped data keys even with a SQL injection.
-- See docs/threat-model-broker.md, threats I2, S1, S2 and R1.

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'yari_broker') THEN
        RAISE EXCEPTION 'role yari_broker must exist before migrating (see db/init/01-roles.sql)';
    END IF;
END
$$;
-- +goose StatementEnd

-- One Connection per provider per scope: an organization-wide one (workspace_id NULL) and at most
-- one per workspace. A workspace Connection wins over the organization-wide one.
CREATE UNIQUE INDEX connections_scope_provider_idx
    ON connections (organization_id, coalesce(workspace_id, '00000000-0000-0000-0000-000000000000'::uuid), provider);
ALTER TABLE connections ADD COLUMN rotated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE connections ADD CONSTRAINT connections_id_org_key UNIQUE (id, organization_id);

-- Operation-scoped leases. The lease secret is a random 256-bit value given to the caller once;
-- only its SHA-256 is stored.
CREATE TABLE credential_leases (
    id                uuid PRIMARY KEY,
    organization_id   uuid NOT NULL REFERENCES organizations (id),
    connection_id     uuid NOT NULL,
    plan_id           uuid,
    principal_id      uuid NOT NULL, -- on whose behalf, for the audit log
    provider          text NOT NULL,
    operation         text NOT NULL CHECK (operation IN ('apply', 'validate', 'observe', 'logs', 'metrics')),
    caller            text NOT NULL,
    secret_hash       bytea NOT NULL UNIQUE,
    expires_at        timestamptz NOT NULL,
    revoked_at        timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (connection_id, organization_id) REFERENCES connections (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (plan_id, organization_id) REFERENCES plans (id, organization_id),
    FOREIGN KEY (principal_id, organization_id) REFERENCES principals (id, organization_id),
    CHECK (operation <> 'apply' OR plan_id IS NOT NULL)
);
CREATE INDEX credential_leases_plan_idx ON credential_leases (organization_id, plan_id);

ALTER TABLE credential_leases ENABLE ROW LEVEL SECURITY;
ALTER TABLE credential_leases FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON credential_leases
    USING (organization_id = nullif(current_setting('yari.organization_id', true), '')::uuid)
    WITH CHECK (organization_id = nullif(current_setting('yari.organization_id', true), '')::uuid);

-- A forwarded request carries only its lease secret, before the organization is known. This
-- function resolves it and nothing else, in the style of 00004_lookup_functions.sql.
GRANT SELECT ON credential_leases TO yari_lookup;
CREATE POLICY lookup_read ON credential_leases FOR SELECT TO yari_lookup USING (true);

-- +goose StatementBegin
CREATE FUNCTION credential_lease_organization(p_secret_hash bytea) RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
    SELECT l.organization_id FROM public.credential_leases l WHERE l.secret_hash = p_secret_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION credential_lease_organization(bytea) OWNER TO yari_lookup;
REVOKE ALL ON FUNCTION credential_lease_organization(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION credential_lease_organization(bytea) TO yari_broker;

-- The application role: descriptive columns only, and it may delete a Connection (leases cascade).
REVOKE SELECT, INSERT, UPDATE ON connections FROM yari_app;
GRANT SELECT (id, organization_id, workspace_id, provider, name, auth_method, kms_key_ref, created_at, rotated_at)
    ON connections TO yari_app;
GRANT DELETE ON connections TO yari_app;
GRANT SELECT (id, organization_id, connection_id, plan_id, principal_id, provider, operation, caller, expires_at, revoked_at, created_at)
    ON credential_leases TO yari_app;
GRANT DELETE ON credential_leases TO yari_app;

-- The broker role: Connections and leases, and the rows it must check or audit.
GRANT USAGE ON SCHEMA public TO yari_broker;
GRANT SELECT, INSERT, UPDATE, DELETE ON connections, credential_leases TO yari_broker;
GRANT SELECT ON organizations, workspaces, projects, environments, plans, principals TO yari_broker;
GRANT SELECT, INSERT ON audit_events TO yari_broker;
GRANT USAGE ON SEQUENCE audit_events_id_seq TO yari_broker;

-- +goose Down
REVOKE ALL ON connections, credential_leases, organizations, workspaces, projects, environments,
    plans, principals, audit_events FROM yari_broker;
REVOKE USAGE ON SEQUENCE audit_events_id_seq FROM yari_broker;
REVOKE USAGE ON SCHEMA public FROM yari_broker;
REVOKE ALL ON connections FROM yari_app;
GRANT SELECT, INSERT, UPDATE ON connections TO yari_app;
DROP FUNCTION credential_lease_organization(bytea);
DROP POLICY lookup_read ON credential_leases;
DROP TABLE credential_leases;
ALTER TABLE connections DROP CONSTRAINT connections_id_org_key;
ALTER TABLE connections DROP COLUMN rotated_at;
DROP INDEX connections_scope_provider_idx;
