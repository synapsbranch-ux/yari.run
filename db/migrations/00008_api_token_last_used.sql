-- +goose Up
-- When each API token was last used, so people can spot and revoke unused tokens.
ALTER TABLE api_tokens ADD COLUMN last_used_at timestamptz;

-- +goose Down
ALTER TABLE api_tokens DROP COLUMN last_used_at;
