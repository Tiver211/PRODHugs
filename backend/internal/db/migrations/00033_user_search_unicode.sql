-- +goose Up
-- Match the explicit Unicode collation used by the people search query.
CREATE INDEX idx_users_display_name_unicode_trgm
    ON users USING GIN (display_name COLLATE pg_unicode_fast gin_trgm_ops);
DROP INDEX IF EXISTS idx_users_display_name_trgm;

-- +goose Down
CREATE INDEX idx_users_display_name_trgm
    ON users USING GIN (display_name gin_trgm_ops);
DROP INDEX idx_users_display_name_unicode_trgm;
