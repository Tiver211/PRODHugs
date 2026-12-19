package token

import (
	"context"
	"errors"

	"go-service-template/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type repo struct {
	db    *pgxpool.Pool
	cache *redis.Client
}

func New(db *pgxpool.Pool, cache *redis.Client) *repo { return &repo{db: db, cache: cache} }

// Lock the same account before rotation and revocation. A concurrent logout
// must see any replacement inserted by the transaction it waited for.
func (r *repo) withAccount(ctx context.Context, id uuid.UUID, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var locked uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *repo) SaveRefreshToken(ctx context.Context, jti string, id uuid.UUID, exp int64, session models.AccountSession) error {
	return r.withAccount(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
            INSERT INTO refresh_tokens (jti, user_id, expires_at, session_id, device, login_method)
            VALUES ($1, $2, to_timestamp($3), $4, $5, $6)
        `, jti, id, exp, session.ID, session.Device, session.LoginMethod)
		return err
	})
}

func (r *repo) RotateRefreshToken(ctx context.Context, old, next string, id uuid.UUID, exp int64) (uuid.UUID, error) {
	var sid uuid.UUID
	err := r.withAccount(ctx, id, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
            WITH previous AS (
                UPDATE refresh_tokens SET revoked_at = now()
                WHERE jti = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > now()
                RETURNING session_id, COALESCE(session_started_at, created_at) AS started, device, login_method
            )
            INSERT INTO refresh_tokens (jti, user_id, expires_at, session_id, session_started_at, device, login_method)
            SELECT $3, $2, to_timestamp($4), session_id, started, device, login_method FROM previous
            RETURNING session_id
        `, old, id, next, exp).Scan(&sid)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return sid, err
}

func (r *repo) ListSessions(ctx context.Context, id uuid.UUID) ([]models.AccountSession, error) {
	rows, err := r.db.Query(ctx, `
        SELECT session_id, COALESCE(session_started_at, created_at), created_at, expires_at, device, login_method
        FROM refresh_tokens
        WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
        ORDER BY created_at DESC
    `, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AccountSession])
}

func (r *repo) RevokeSession(ctx context.Context, id, sid uuid.UUID) error {
	return r.revoke(ctx, id, &sid)
}

func (r *repo) RevokeRefreshToken(ctx context.Context, jti string) error {
	var id, sid uuid.UUID
	err := r.db.QueryRow(ctx, "SELECT user_id,session_id FROM refresh_tokens WHERE jti=$1", jti).Scan(&id, &sid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return r.RevokeSession(ctx, id, sid)
}

func (r *repo) RevokeAllUserRefreshTokens(ctx context.Context, id uuid.UUID) error {
	return r.revoke(ctx, id, nil)
}

func (r *repo) revoke(ctx context.Context, id uuid.UUID, sid *uuid.UUID) error {
	var revoked []uuid.UUID
	err := r.withAccount(ctx, id, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
            UPDATE refresh_tokens SET revoked_at = now()
            WHERE user_id = $1 AND ($2::uuid IS NULL OR session_id = $2)
              AND revoked_at IS NULL AND expires_at > now()
            RETURNING session_id
        `, id, sid)
		if err != nil {
			return err
		}
		revoked, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err == nil {
		r.invalidate(ctx, id, revoked)
	}
	return err
}
