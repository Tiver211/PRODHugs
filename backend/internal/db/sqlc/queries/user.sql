-- name: CreateUser :one
INSERT INTO users (username, password, role, telegram_id, created_at)
VALUES ($1, $2, 'user', sqlc.arg(telegram_id)::bigint, NOW())
RETURNING *;

-- name: GetUserByUsername :one
SELECT 
    u.*, 
    COALESCE(b.amount, 0)::int AS balance,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
LEFT JOIN balances b ON b.user_id = u.id
WHERE u.username = $1;

-- name: GetUserByID :one
SELECT 
    u.*, 
    COALESCE(b.amount, 0)::int AS balance,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
LEFT JOIN balances b ON b.user_id = u.id
WHERE u.id = $1;

-- name: SearchUsers :many
WITH search_input AS (
    SELECT @query::text AS needle, @username_only::boolean AS username_only,
           @pattern::text AS pattern, NULLIF(@layout::text, '') AS layout,
           (@query::text) COLLATE "C" ~ '[а-яё]' AS cyrillic
), typo_matches AS MATERIALIZED (
    -- Plan the GIN lookup independently of the substring scan. In a C
    -- database pg_trgm cannot use Cyrillic substrings to narrow that scan.
    SELECT candidate.id
    FROM users candidate
    WHERE NOT @username_only::boolean AND length(@query::text) >= 4
      AND (@query::text) COLLATE "C" ~ '[а-яё]'
      AND prodhugs_name_keys(candidate.display_name, false) && prodhugs_name_keys(@query::text, true)
)
SELECT
    u.id, u.username, u.role, u.gender, u.display_name, u.tag, u.special_tag,
    (u.telegram_id IS NOT NULL)::bool AS is_telegram_linked,
    u.promoted_until, u.promotion_message, u.promotion_bid,
    u.vip_remaining_seconds, u.vip_cooldown_until,
    (EXISTS (
        SELECT 1 FROM hugs 
        WHERE (receiver_id = u.id OR giver_id = u.id) AND status = 'completed' AND accepted_at > NOW() - interval '3 days'
    ))::bool AS is_recently_active,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
CROSS JOIN search_input s
-- The database default may only fold ASCII. Keep the original display name for the response.
CROSS JOIN LATERAL (SELECT u.display_name COLLATE pg_unicode_fast AS name) d
WHERE (
        u.username ILIKE s.pattern
        OR u.username ILIKE '%' || s.layout || '%'
        OR (length(s.needle) >= 4 AND NOT s.cyrillic AND u.username % s.needle)
        OR (NOT s.username_only AND (
            d.name ILIKE s.pattern
            OR d.name ILIKE '%' || s.layout || '%'
            OR (length(s.needle) >= 4 AND NOT s.cyrillic AND (d.name % s.needle OR d.name %> s.needle))
            OR (s.cyrillic AND u.id IN (SELECT id FROM typo_matches))
        ))
    )
  AND u.banned_at IS NULL
  AND u.id NOT IN (
    SELECT blocked_id FROM user_blocks WHERE blocker_id = @viewer_id::uuid
    UNION
    SELECT blocker_id FROM user_blocks WHERE blocked_id = @viewer_id::uuid
  )
ORDER BY
    CASE
        WHEN lower(u.username) = s.needle THEN 0
        WHEN NOT s.username_only AND lower(d.name) = s.needle THEN 1
        WHEN starts_with(lower(u.username), s.needle) THEN 2
        WHEN NOT s.username_only AND starts_with(lower(d.name), s.needle) THEN 3
        WHEN u.username ILIKE s.pattern THEN 4
        WHEN NOT s.username_only AND d.name ILIKE s.pattern THEN 5
        WHEN u.username ILIKE s.layout THEN 6
        WHEN NOT s.username_only AND d.name ILIKE s.layout THEN 7
        WHEN u.username ILIKE '%' || s.layout || '%' THEN 8
        WHEN NOT s.username_only AND d.name ILIKE '%' || s.layout || '%' THEN 9
        ELSE 10
    END,
    CASE WHEN s.cyrillic AND NOT s.username_only THEN length(d.name) END,
    GREATEST(
        word_similarity(s.needle, u.username),
        CASE WHEN NOT s.username_only THEN word_similarity(s.needle, d.name) END
    ) DESC,
    similarity(u.username, s.needle) DESC,
    length(u.username), u.id
LIMIT @lim::int OFFSET @off::int;

-- name: ListAllUsers :many
SELECT 
    u.id, u.username, u.role, u.gender, u.display_name, u.tag, u.special_tag,
    (u.telegram_id IS NOT NULL)::bool AS is_telegram_linked,
    u.promoted_until, u.promotion_message, u.promotion_bid,
    u.vip_remaining_seconds, u.vip_cooldown_until,
    (EXISTS (
        SELECT 1 FROM hugs 
        WHERE (receiver_id = u.id OR giver_id = u.id) AND status = 'completed' AND accepted_at > NOW() - interval '3 days'
    ))::bool AS is_recently_active,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
LEFT JOIN LATERAL (
    SELECT MAX(created_at) AS last_visit
    FROM refresh_tokens
    WHERE user_id = u.id
) rt ON true
WHERE u.banned_at IS NULL
  AND u.id NOT IN (
    SELECT blocked_id FROM user_blocks WHERE blocker_id = @viewer_id::uuid
    UNION
    SELECT blocker_id FROM user_blocks WHERE blocked_id = @viewer_id::uuid
  )
ORDER BY 
    (u.promoted_until > NOW()) DESC,
    u.promotion_bid DESC,
    (EXISTS (
        SELECT 1 FROM hugs 
        WHERE (receiver_id = u.id OR giver_id = u.id) AND status = 'completed' AND accepted_at > NOW() - interval '3 days'
    )) DESC,
    COALESCE(rt.last_visit, u.created_at) DESC NULLS LAST
LIMIT @lim::int OFFSET @off::int;

-- name: ListVIPUsers :many
SELECT 
    u.id, u.username, u.role, u.gender, u.display_name, u.tag, u.special_tag,
    (u.telegram_id IS NOT NULL)::bool AS is_telegram_linked,
    u.promoted_until, u.promotion_message, u.promotion_bid,
    u.vip_remaining_seconds, u.vip_cooldown_until,
    (EXISTS (
        SELECT 1 FROM hugs 
        WHERE receiver_id = u.id AND status = 'completed' AND accepted_at > NOW() - interval '3 days'
    ))::bool AS is_recently_active,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
WHERE u.promoted_until > NOW() AND u.banned_at IS NULL
ORDER BY u.promotion_bid DESC;

-- name: GetLeaderboard :many
SELECT
    u.id,
    u.username,
    u.role,
    u.gender,
    u.display_name,
    u.tag,
    u.special_tag,
    COALESCE(given.cnt, 0) + COALESCE(received.cnt, 0) AS total_hugs,
    COALESCE(given.cnt, 0) AS hugs_given,
    COALESCE(received.cnt, 0) AS hugs_received
FROM users u
LEFT JOIN (
    SELECT giver_id, COUNT(*) AS cnt FROM hugs WHERE status = 'completed' GROUP BY giver_id
) given ON given.giver_id = u.id
LEFT JOIN (
    SELECT receiver_id, COUNT(*) AS cnt FROM hugs WHERE status = 'completed' GROUP BY receiver_id
) received ON received.receiver_id = u.id
WHERE u.banned_at IS NULL
ORDER BY total_hugs DESC
LIMIT @lim::int OFFSET @off::int;

-- name: GetUserStats :one
SELECT
    COUNT(*) FILTER (WHERE giver_id = @user_id::uuid)::bigint AS hugs_given,
    COUNT(*) FILTER (WHERE receiver_id = @user_id::uuid)::bigint AS hugs_received,
    COUNT(*)::bigint AS total_hugs
FROM hugs
WHERE (giver_id = @user_id::uuid OR receiver_id = @user_id::uuid)
  AND status = 'completed';

-- name: GetRecentHugsFeed :many
SELECT
    h.id,
    h.giver_id,
    h.receiver_id,
    COALESCE(h.accepted_at, h.created_at) AS created_at,
    h.hug_type,
    (h.comment IS NOT NULL)::bool AS has_comment,
    h.streak_tier,
    g.username AS giver_username,
    r.username AS receiver_username,
    g.gender AS giver_gender,
    g.display_name AS giver_display_name,
    r.display_name AS receiver_display_name
FROM hugs h
JOIN users g ON g.id = h.giver_id
JOIN users r ON r.id = h.receiver_id
WHERE h.status = 'completed'
ORDER BY COALESCE(h.accepted_at, h.created_at) DESC
LIMIT @lim::int OFFSET @off::int;

-- name: UpdateUserSettings :one
UPDATE users
SET gender = $2, display_name = $3, tag = $4
WHERE id = $1
RETURNING *;

-- name: GetUserTelegramID :one
SELECT telegram_id FROM users WHERE id = $1;

-- name: SetUserTelegramID :one
UPDATE users
SET telegram_id = $2
WHERE id = $1 AND telegram_id IS NULL
RETURNING *;

-- name: ClearUserTelegramID :one
UPDATE users
SET telegram_id = NULL
WHERE id = $1 AND password = $2 AND telegram_id = $3
RETURNING *;

-- name: IsTelegramIDTaken :one
SELECT EXISTS(
    SELECT 1 FROM users WHERE telegram_id = $1 AND id != $2
) AS taken;

-- name: GetUserByTelegramID :one
SELECT 
    u.*, 
    COALESCE(b.amount, 0)::int AS balance,
    COALESCE((
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (h.accepted_at - h.created_at)))
        FROM (
            SELECT accepted_at, created_at
            FROM hugs
            WHERE receiver_id = u.id AND status = 'completed'
            ORDER BY created_at DESC
            LIMIT 30
        ) h
    ), -1)::float AS avg_response_time
FROM users u
LEFT JOIN balances b ON b.user_id = u.id
WHERE u.telegram_id = $1;

-- name: UpdateUserPassword :exec
UPDATE users
SET password = $2
WHERE id = $1;

-- name: BanUser :one
UPDATE users
SET banned_at = NOW()
WHERE id = $1 AND role != 'admin'
RETURNING *;

-- name: UnbanUser :one
UPDATE users
SET banned_at = NULL
WHERE id = $1
RETURNING *;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CountBannedUsers :one
SELECT COUNT(*) FROM users WHERE banned_at IS NOT NULL;

-- name: ListUsersAdmin :many
SELECT u.id, u.username, u.role, u.gender, u.display_name, u.tag, u.special_tag, u.banned_at, u.created_at, u.captcha_type, u.captcha_cooldown_until,
       u.promoted_until, u.promotion_message, u.promotion_bid,
    u.vip_remaining_seconds, u.vip_cooldown_until,
       COALESCE(b.amount, 0)::int AS balance,
       COALESCE(rt.last_visit, u.created_at)::timestamptz AS last_visit_at
FROM users u
LEFT JOIN balances b ON b.user_id = u.id
LEFT JOIN LATERAL (
    SELECT MAX(created_at) AS last_visit
    FROM refresh_tokens
    WHERE user_id = u.id
) rt ON true
ORDER BY last_visit_at DESC NULLS LAST
LIMIT @lim::int OFFSET @off::int;

-- name: SearchUsersAdmin :many
SELECT u.id, u.username, u.role, u.gender, u.display_name, u.tag, u.special_tag, u.banned_at, u.created_at, u.captcha_type, u.captcha_cooldown_until,
       u.promoted_until, u.promotion_message, u.promotion_bid,
    u.vip_remaining_seconds, u.vip_cooldown_until,
       COALESCE(b.amount, 0)::int AS balance,
       COALESCE(rt.last_visit, u.created_at)::timestamptz AS last_visit_at
FROM users u
LEFT JOIN balances b ON b.user_id = u.id
LEFT JOIN LATERAL (
    SELECT MAX(created_at) AS last_visit
    FROM refresh_tokens
    WHERE user_id = u.id
) rt ON true
WHERE (u.username ILIKE '%' || @query::text || '%' OR u.display_name ILIKE '%' || @query::text || '%')
ORDER BY last_visit_at DESC NULLS LAST
LIMIT @lim::int OFFSET @off::int;

-- name: AdminUpdateUsername :one
UPDATE users
SET username = $2
WHERE id = $1
RETURNING *;

-- name: AdminUpdateGender :one
UPDATE users
SET gender = $2
WHERE id = $1
RETURNING *;

-- name: AdminUpdatePassword :exec
UPDATE users
SET password = $2
WHERE id = $1;

-- name: GetUserSlots :one
SELECT hug_slots FROM users WHERE id = $1;

-- name: IncrementUserSlots :one
UPDATE users
SET hug_slots = hug_slots + 1
WHERE id = $1 AND hug_slots < 5
RETURNING hug_slots;

-- name: AdminUpdateDisplayName :one
UPDATE users
SET display_name = $2
WHERE id = $1
RETURNING *;

-- name: AdminUpdateTag :one
UPDATE users
SET tag = $2
WHERE id = $1
RETURNING *;

-- name: AdminUpdateSpecialTag :one
UPDATE users
SET special_tag = $2
WHERE id = $1
RETURNING *;

-- name: AdminUpdateCaptchaType :one
UPDATE users
SET captcha_type = $2
WHERE id = $1
RETURNING *;

-- name: SetVipCooldown :one
UPDATE users
SET vip_cooldown_until = $2, vip_remaining_seconds = $3
WHERE id = $1
RETURNING *;

-- name: UpdateVipBudget :one
UPDATE users
SET vip_remaining_seconds = $2
WHERE id = $1
RETURNING *;

-- name: AdminDeleteUser :execrows
DELETE FROM users
WHERE id = $1 AND role != 'admin';

-- name: ClearExpiredPromotions :execrows
UPDATE users
SET promoted_until = NULL, promotion_message = NULL, promotion_bid = 0
WHERE promoted_until < NOW();

-- name: AdminClearPromotion :one
UPDATE users
SET promoted_until = NULL, promotion_message = NULL, promotion_bid = 0
WHERE id = $1
RETURNING *;

-- name: SetCaptchaCooldown :exec
UPDATE users
SET captcha_cooldown_until = $2
WHERE id = $1;

-- name: PromoteUser :one
UPDATE users
SET promoted_until = $2, promotion_message = $3, promotion_bid = $4
WHERE id = $1
RETURNING *;

-- name: LockUserForUpdate :one
SELECT * FROM users WHERE id = $1 FOR UPDATE;

-- name: LockUsersForHug :many
SELECT id FROM users WHERE id IN ($1, $2) ORDER BY id FOR UPDATE;
