-- name: IssuePasswordCode :execrows
INSERT INTO password_codes (user_id, digest) VALUES (@user_id, @digest)
ON CONFLICT (user_id) DO UPDATE
SET digest = EXCLUDED.digest, issued_at = now(), attempts_left = 5
WHERE password_codes.issued_at <= now() - interval '1 minute';

-- name: AttemptPasswordCode :one
UPDATE password_codes
SET attempts_left = CASE WHEN digest = @candidate::bytea THEN 0 ELSE attempts_left - 1 END
WHERE user_id = @user_id AND attempts_left > 0 AND issued_at > now() - interval '5 minutes'
RETURNING (digest = @candidate::bytea)::boolean AS matched;

-- name: ReplacePasswordByTelegram :execrows
UPDATE users SET password = @new_hash
WHERE id = @user_id AND telegram_id = @chat_id::bigint
  AND password = @old_hash AND banned_at IS NULL;
