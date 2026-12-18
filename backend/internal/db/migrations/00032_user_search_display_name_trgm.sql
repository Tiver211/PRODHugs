-- +goose Up
CREATE INDEX IF NOT EXISTS idx_users_display_name_trgm
    ON users USING GIN (display_name gin_trgm_ops);

-- +goose Down
DROP INDEX IF EXISTS idx_users_display_name_trgm;
