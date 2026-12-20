-- +goose Up
-- runtime names the session's harness. New built-in harnesses are added in code, so the column
-- accepts any harness id instead of a fixed list.
ALTER TABLE agent_sessions DROP CONSTRAINT agent_sessions_runtime_check;
ALTER TABLE agent_sessions ADD CONSTRAINT agent_sessions_runtime_check
    CHECK (runtime ~ '^[a-z][a-z0-9-]{0,39}$');

-- +goose Down
ALTER TABLE agent_sessions DROP CONSTRAINT agent_sessions_runtime_check;
ALTER TABLE agent_sessions ADD CONSTRAINT agent_sessions_runtime_check
    CHECK (runtime IN ('openhands', 'fake', 'opencode', 'claude-code', 'codex', 'gemini-cli', 'custom'));
