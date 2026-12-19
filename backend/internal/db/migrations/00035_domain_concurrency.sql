-- +goose Up
-- Keep the newest pending suggestion for each directed pair before adding
-- the invariant. Older duplicates can no longer be actionable and are
-- retained as cancelled history instead of being deleted.
WITH ranked AS (
    SELECT id,
           ROW_NUMBER() OVER (
               PARTITION BY giver_id, receiver_id
               ORDER BY created_at DESC, id DESC
           ) AS position
    FROM hugs
    WHERE status = 'pending'
)
UPDATE hugs AS h
SET status = 'cancelled'
FROM ranked AS r
WHERE h.id = r.id
  AND r.position > 1;

CREATE UNIQUE INDEX IF NOT EXISTS hugs_pending_pair_unique
ON hugs (giver_id, receiver_id)
WHERE status = 'pending';
-- +goose Down
DROP INDEX IF EXISTS hugs_pending_pair_unique;
