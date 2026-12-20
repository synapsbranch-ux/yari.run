-- +goose Up
-- Agent Sessions run a harness in a real terminal (D-030). The built-in harnesses ship in the agent
-- image; an organization can add its own harness: any container image with a non-root user and a
-- shell, the command that starts its terminal UI, and the model API it speaks.
CREATE TABLE harnesses (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    name            text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    image           text NOT NULL CHECK (char_length(image) BETWEEN 1 AND 300),
    command         text[] NOT NULL CHECK (cardinality(command) BETWEEN 1 AND 32),
    protocol        text NOT NULL CHECK (protocol IN ('openai', 'anthropic', 'gemini')),
    created_by      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, organization_id),
    UNIQUE (organization_id, name),
    FOREIGN KEY (created_by, organization_id) REFERENCES principals (id, organization_id)
);
ALTER TABLE harnesses ENABLE ROW LEVEL SECURITY;
ALTER TABLE harnesses FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON harnesses
    USING (organization_id = nullif(current_setting('yari.organization_id', true), '')::uuid)
    WITH CHECK (organization_id = nullif(current_setting('yari.organization_id', true), '')::uuid);
GRANT SELECT, INSERT, DELETE ON harnesses TO yari_app;

-- runtime now names the harness. Old rows keep their value.
ALTER TABLE agent_sessions DROP CONSTRAINT agent_sessions_runtime_check;
ALTER TABLE agent_sessions ADD CONSTRAINT agent_sessions_runtime_check
    CHECK (runtime IN ('openhands', 'fake', 'opencode', 'claude-code', 'codex', 'gemini-cli', 'custom'));
ALTER TABLE agent_sessions
    -- The organization's own harness, when runtime is custom. Its name is kept for the record.
    ADD COLUMN harness_id uuid,
    ADD COLUMN harness_name text NOT NULL DEFAULT '',
    -- Where the terminal server of the session's sandbox listens, on the sandbox network.
    ADD COLUMN sandbox_endpoint text,
    ADD CONSTRAINT agent_sessions_custom_harness CHECK ((runtime <> 'custom' OR harness_name <> '') AND (harness_id IS NULL OR runtime = 'custom')),
    ADD FOREIGN KEY (harness_id, organization_id) REFERENCES harnesses (id, organization_id) ON DELETE SET NULL (harness_id);

-- +goose Down
ALTER TABLE agent_sessions DROP CONSTRAINT agent_sessions_custom_harness;
ALTER TABLE agent_sessions DROP COLUMN sandbox_endpoint, DROP COLUMN harness_name, DROP COLUMN harness_id;
ALTER TABLE agent_sessions DROP CONSTRAINT agent_sessions_runtime_check;
ALTER TABLE agent_sessions ADD CONSTRAINT agent_sessions_runtime_check CHECK (runtime IN ('openhands', 'fake'));
DROP TABLE harnesses;
