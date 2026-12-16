-- name: ListRecapHugs2026 :many
SELECT
    to_char(h.accepted_at AT TIME ZONE 'Europe/Moscow', 'YYYY-MM-DD')::text AS day,
    to_char(h.accepted_at AT TIME ZONE 'Europe/Moscow', 'HH24:MI')::text AS local_time,
    u.id AS friend_id,
    COALESCE(NULLIF(btrim(u.display_name), ''), u.username)::text AS friend,
    (h.giver_id = @user_id::uuid)::bool AS sent,
    h.hug_type,
    (h.comment IS NOT NULL)::bool AS has_comment
FROM hugs h
JOIN users u ON u.id = CASE WHEN h.giver_id = @user_id::uuid THEN h.receiver_id ELSE h.giver_id END
WHERE (h.giver_id = @user_id::uuid OR h.receiver_id = @user_id::uuid)
  AND h.status = 'completed'
  AND h.accepted_at >= TIMESTAMPTZ '2026-01-01 00:00:00 Europe/Moscow'
  AND h.accepted_at < TIMESTAMPTZ '2027-01-01 00:00:00 Europe/Moscow'
  AND NOT EXISTS (
      SELECT 1 FROM user_blocks b
      WHERE (b.blocker_id = @user_id::uuid AND b.blocked_id = u.id)
         OR (b.blocker_id = u.id AND b.blocked_id = @user_id::uuid)
  )
ORDER BY h.accepted_at, h.id;
