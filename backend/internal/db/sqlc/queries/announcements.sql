-- name: ListAnnouncements :many
SELECT * FROM announcements
ORDER BY active DESC, created_at DESC, id DESC;

-- name: GetActiveAnnouncementForUser :one
SELECT a.id, a.message, a.created_at, a.created_by
FROM announcements a
JOIN users u ON u.id = @user_id::uuid
WHERE a.active
  -- Legacy accounts predate the registration timestamp column.
  AND (u.created_at IS NULL OR u.created_at <= a.created_at)
  AND NOT EXISTS (
    SELECT 1 FROM announcement_dismissals ad
    WHERE ad.announcement_id = a.id AND ad.user_id = u.id
  )
ORDER BY a.created_at DESC, a.id DESC
LIMIT 1;

-- name: LockAnnouncementPublication :exec
SELECT pg_advisory_xact_lock(7148932601);

-- name: CreateAnnouncement :one
WITH deactivated AS (
    UPDATE announcements SET active = FALSE WHERE active = TRUE
)
INSERT INTO announcements (message, created_by, created_at)
VALUES (@message::text, @created_by::uuid, statement_timestamp())
RETURNING *;

-- name: UpdateAnnouncement :one
UPDATE announcements SET message = CASE WHEN @active::bool THEN @message::text ELSE message END,
    active = @active::bool
WHERE id = @id::uuid AND active
RETURNING *;

-- name: DeleteAnnouncement :exec
DELETE FROM announcements WHERE id = $1;

-- name: DismissAnnouncement :exec
INSERT INTO announcement_dismissals (announcement_id, user_id)
SELECT a.id, u.id FROM announcements a
JOIN users u ON u.id = @user_id::uuid
WHERE a.id = @announcement_id::uuid AND a.active
  AND (u.created_at IS NULL OR u.created_at <= a.created_at)
FOR KEY SHARE OF a
ON CONFLICT DO NOTHING;
