-- +goose Up
ALTER TABLE refresh_tokens
    ADD COLUMN session_id uuid NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN session_started_at timestamptz,
    ADD COLUMN device text NOT NULL DEFAULT '',
    ADD COLUMN login_method text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX refresh_tokens_live_session ON refresh_tokens(session_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP INDEX refresh_tokens_live_session;
ALTER TABLE refresh_tokens DROP COLUMN session_id, DROP COLUMN session_started_at,
    DROP COLUMN device, DROP COLUMN login_method;
