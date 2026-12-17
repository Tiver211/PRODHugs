-- +goose Up
CREATE TABLE password_codes (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    digest BYTEA NOT NULL,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    attempts_left INTEGER NOT NULL DEFAULT 5
);

-- +goose Down
DROP TABLE password_codes;
