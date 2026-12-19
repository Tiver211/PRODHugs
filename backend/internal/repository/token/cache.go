package token

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

const activeTTL = 15 * time.Second

func sessionKey(id, sid uuid.UUID) string {
	return "prodhugs:session:v1:" + id.String() + ":" + sid.String()
}

// A cache hit never extends the lease. A miss or unavailable Valkey falls
// through to PostgreSQL. Do not copy tokens or device details into Valkey.
func (r *repo) IsSessionActive(ctx context.Context, id, sid uuid.UUID) (bool, error) {
	key := sessionKey(id, sid)
	cacheable := false
	if r.cache != nil {
		lookup, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		v, err := r.cache.Get(lookup, key).Result()
		cancel()
		switch {
		case err == nil && v == "active":
			return true, nil
		case err == nil && v == "revoked":
			return false, nil
		case errors.Is(err, redis.Nil):
			cacheable = true
		}
	}
	until := time.Now().Add(activeTTL)
	var expiry time.Time
	err := r.db.QueryRow(ctx, `SELECT expires_at FROM refresh_tokens WHERE user_id=$1 AND session_id=$2 AND revoked_at IS NULL AND expires_at>now()`, id, sid).Scan(&expiry)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if expiry.Before(until) {
		until = expiry
	}
	if cacheable && time.Now().Before(until) {
		// Absolute deadline from before the SQL read, never overwrite a revocation
		// written by another replica while this lookup was in flight.
		write, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		defer cancel()
		err = r.cache.SetArgs(write, key, "active", redis.SetArgs{Mode: "NX", ExpireAt: until}).Err()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return r.checkAfterConflict(ctx, key, id, sid)
			}
			// An ambiguous write may have lost to a revocation. Check the
			// authoritative record again rather than trusting the old read.
			return (&repo{db: r.db}).IsSessionActive(ctx, id, sid)
		}
	}
	return time.Now().Before(expiry), nil
}

func (r *repo) checkAfterConflict(ctx context.Context, key string, id, sid uuid.UUID) (bool, error) {
	lookup, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	v, err := r.cache.Get(lookup, key).Result()
	if err == nil {
		return v == "active", nil
	}
	return (&repo{db: r.db}).IsSessionActive(ctx, id, sid)
}

// Fence late cache fills after commit. If invalidation fails, wait out the
// longest existing lease before acknowledging logout. SQL is already revoked.
func (r *repo) invalidate(ctx context.Context, id uuid.UUID, sessions []uuid.UUID) {
	if r.cache == nil || len(sessions) == 0 {
		return
	}
	until := time.Now().Add(activeTTL)
	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	_, err := r.cache.Pipelined(write, func(p redis.Pipeliner) error {
		for _, sid := range sessions {
			p.Set(write, sessionKey(id, sid), "revoked", 2*activeTTL)
		}
		return nil
	})
	if err != nil {
		slog.Warn("session invalidation delayed", "component", "auth")
		select {
		case <-ctx.Done():
		case <-time.After(time.Until(until)):
		}
	}
}
