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
	"github.com/redis/go-redis/v9"
)

func TestSessionLease(t *testing.T) {
	url, addr := os.Getenv("TEST_POSTGRES_URL"), os.Getenv("TEST_VALKEY_ADDR")
	if url == "" || addr == "" {
		t.Skip("requires disposable PostgreSQL and Valkey")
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
	cache := redis.NewClient(&redis.Options{Addr: addr})
	defer func() { _ = cache.Close() }()
	id, sid := uuid.New(), uuid.New()
	if _, err = pool.Exec(ctx, `INSERT INTO users(id,username,password,role) VALUES($1,$2,'unused','user')`, id, "qa_"+id.String()[:10]); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", id) }()
	a, b := New(pool, cache), New(pool, cache)
	if err = a.SaveRefreshToken(ctx, uuid.NewString(), id, time.Now().Add(time.Hour).Unix(), models.AccountSession{ID: sid}); err != nil {
		t.Fatal(err)
	}
	check := func(r *repo, want bool) {
		t.Helper()
		got, e := r.IsSessionActive(ctx, id, sid)
		if e != nil || got != want {
			t.Fatalf("active=%v want=%v err=%v", got, want, e)
		}
	}
	check(a, true)
	before := pool.Stat().AcquireCount()
	for range 20 {
		check(b, true)
	}
	if got := pool.Stat().AcquireCount() - before; got != 0 {
		t.Fatalf("cache hits required %d SQL acquisitions", got)
	}
	unavailable := redis.NewClient(&redis.Options{Addr: addr})
	_ = unavailable.Close()
	fallback := New(pool, unavailable)
	check(fallback, true)
	if err = a.RevokeSession(ctx, id, sid); err != nil {
		t.Fatal(err)
	}
	check(b, false)
	check(fallback, false)
	key := sessionKey(id, sid)
	if err = cache.SetArgs(ctx, key, "active", redis.SetArgs{Mode: "NX", TTL: activeTTL}).Err(); err != redis.Nil {
		t.Fatalf("stale fill: %v", err)
	}
	check(b, false)
	if err = cache.Del(ctx, key).Err(); err != nil {
		t.Fatal(err)
	}
	check(b, false)
}
