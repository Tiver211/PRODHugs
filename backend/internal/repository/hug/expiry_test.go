package hug

import (
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go-service-template/internal/db"
	"go-service-template/internal/db/sqlc/storage"
)

func TestPendingExpiryAndFirstUpgrade(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("requires TEST_POSTGRES_URL")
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
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, b := uuid.New(), uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO users(id,username,password,role) VALUES ($1,'qa_'||left($1::uuid::text,12),'unused','user'),($2,'qa_'||left($2::uuid::text,12),'unused','user')`, a, b)
	if err != nil {
		t.Fatal(err)
	}
	r := &repo{q: storage.New(tx)}
	cd, err := r.LockUpgradeCooldown(ctx, a, b, 3600)
	if err != nil || time.Since(cd.LastHugAt) < time.Hour {
		t.Fatalf("first upgrade blocked a hug: %v", err)
	}
	old, err := r.InsertHug(ctx, a, b, "pending", "standard", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE hugs SET created_at=now()-interval '24 hours' WHERE id=$1`, old.ID); err != nil {
		t.Fatal(err)
	}
	if accepted, err := r.AcceptHug(ctx, old.ID, b, ""); err != nil || accepted != nil {
		t.Fatalf("expired accept: %v %v", accepted, err)
	}
	if _, err = r.InsertHug(ctx, a, b, "pending", "standard", nil); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = tx.QueryRow(ctx, "SELECT status FROM hugs WHERE id=$1", old.ID).Scan(&status); err != nil || status != "expired" {
		t.Fatalf("status %q: %v", status, err)
	}
}
