package token

import (
	"os"
	"testing"
	"time"

	"go-service-template/internal/db"
	"go-service-template/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// The first release writes session IDs before clients or replicas require them.
// Exercise both an old INSERT without metadata and the new writer.
func TestStableSessionOnRotation(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn := stdlib.OpenDBFromPool(pool)
	defer func() { _ = conn.Close() }()
	if err = db.Migrate(conn); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err = pool.Exec(ctx, `INSERT INTO users(id,username,password,role) VALUES($1,$2,'unused','user')`, id, "qa_"+id.String()[:10]); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", id) }()
	r := New(pool, nil)
	expiry := time.Now().Add(time.Hour).Unix()
	for _, legacy := range []bool{true, false} {
		old := uuid.NewString()
		s := models.AccountSession{ID: uuid.New()}
		if legacy {
			err = pool.QueryRow(ctx, `INSERT INTO refresh_tokens(jti,user_id,expires_at) VALUES($1,$2,to_timestamp($3)) RETURNING session_id`, old, id, expiry).Scan(&s.ID)
		} else {
			s.Device = "Chrome · Android"
			s.LoginMethod = "password"
			err = r.SaveRefreshToken(ctx, old, id, expiry, s)
		}
		if err != nil || s.ID == uuid.Nil {
			t.Fatalf("save: %v", err)
		}
		var started time.Time
		if err = pool.QueryRow(ctx, `SELECT created_at FROM refresh_tokens WHERE jti=$1`, old).Scan(&started); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			next := uuid.NewString()
			sid, err := r.RotateRefreshToken(ctx, old, next, id, expiry)
			if err != nil || sid != s.ID {
				t.Fatalf("rotation lost session identity: %v", err)
			}
			if replay, e := r.RotateRefreshToken(ctx, old, uuid.NewString(), id, expiry); e != nil || replay != uuid.Nil {
				t.Fatalf("rotation accepted replay: %v", e)
			}
			var valid bool
			if err = pool.QueryRow(ctx, `SELECT session_started_at=$2 AND device=$3 AND login_method=$4 AND revoked_at IS NULL FROM refresh_tokens WHERE jti=$1`, next, started, s.Device, s.LoginMethod).Scan(&valid); err != nil || !valid {
				t.Fatalf("rotation lost session metadata: %v", err)
			}
			old = next
		}
	}
}
