package hug

import (
	"os"
	"testing"

	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Set TEST_POSTGRES_URL to a local test database. All tables are transaction-local.
func TestRecapQuery(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("set TEST_POSTGRES_URL for PostgreSQL integration test")
	}
	ctx := t.Context()
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Error(err)
		}
	}()

	_, err = tx.Exec(ctx, `
SET LOCAL TIME ZONE 'America/New_York';
CREATE TEMP TABLE users(id uuid PRIMARY KEY, username text, display_name text);
CREATE TEMP TABLE hugs(id serial, giver_id uuid, receiver_id uuid, status text, accepted_at timestamptz, hug_type text, comment text);
CREATE TEMP TABLE user_blocks(blocker_id uuid, blocked_id uuid);
`)
	if err != nil {
		t.Fatal(err)
	}
	me, other, third, blocked, blocker := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO users VALUES ($1,'me',NULL),($2,'nana','Нана'),($3,'tiver','  '),($4,'blocked',NULL),($5,'blocker',NULL)`, me, other, third, blocked, blocker)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO user_blocks VALUES ($1,$2),($3,$1)`, me, blocked, blocker)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
INSERT INTO hugs(giver_id,receiver_id,status,accepted_at,hug_type,comment) VALUES
($1,$2,'completed','2025-12-31 20:59:59.999999Z','warm',NULL),
($3,$1,'completed','2026-12-31 20:59:59.999999Z','agressive',NULL),
($1,$2,'completed','2025-12-31 21:00Z','warm','not public'),
($3,$1,'completed','2026-12-31 21:00Z','warm',NULL),
($4,$1,'completed','2026-01-01 12:00Z','warm',NULL),
($1,$5,'completed','2026-01-01 12:00Z','warm',NULL),
($2,$3,'completed','2026-01-01 12:00Z','warm',NULL),
($1,$2,'pending','2026-01-01 12:00Z','warm',NULL),
($1,$2,'completed',NULL,'warm',NULL)
`, me, other, third, blocked, blocker)
	if err != nil {
		t.Fatal(err)
	}
	r := repo{q: storage.New(tx)}
	got, err := r.ListRecapHugs2026(ctx, me)
	if err != nil {
		t.Fatal(err)
	}
	want := []models.RecapHug{
		{Day: "2026-01-01", Time: "00:00", Friend: "Нана", FriendID: other, Sent: true, Kind: "warm", HasComment: true},
		{Day: "2026-12-31", Time: "23:59", Friend: "tiver", FriendID: third, Kind: "agressive"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
