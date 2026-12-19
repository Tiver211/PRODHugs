-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS hugs_pending_pair_unique
ON hugs (giver_id, receiver_id)
WHERE status = 'pending';
-- +goose Down
DROP INDEX IF EXISTS hugs_pending_pair_unique;
