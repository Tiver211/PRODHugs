package repository

import (
	"os"
	"testing"

	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestWithHugStates(t *testing.T) {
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
	_, err = db.Exec(ctx, `
 CREATE TEMP TABLE hug_cooldowns(user_a_id uuid,user_b_id uuid,last_hug_at timestamptz,cooldown_seconds integer,decline_cooldown_until timestamptz);
 CREATE TEMP TABLE pair_intimacy(user_a_id uuid,user_b_id uuid,raw_score integer);
 `)
	if err != nil {
		t.Fatal(err)
	}
	low, viewer, high, stranger := uuid.UUID{1}, uuid.UUID{2}, uuid.UUID{3}, uuid.UUID{4}
	_, err = db.Exec(ctx, `INSERT INTO hug_cooldowns VALUES
 ($1,$2,now()-interval '1 minute',600,NULL),
 ($2,$3,now(),300,now()+interval '10 minutes'),
 ($3,$4,now(),3600,NULL)`, low, viewer, high, stranger)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO pair_intimacy VALUES ($1,$2,80),($3,$4,50)`, low, viewer, high, stranger)
	if err != nil {
		t.Fatal(err)
	}
	users, err := WithHugStates(ctx, storage.New(db), viewer, []*models.User{{ID: high}, {ID: stranger}, {ID: low}})
	if err != nil {
		t.Fatal(err)
	}
	if s := users[0].HugState; s == nil || s.CanHug || s.RemainingSeconds < 595 || s.RemainingSeconds > 600 {
		t.Fatalf("decline should dominate: %+v", s)
	}
	if s := users[1].HugState; s == nil || !s.CanHug || s.RemainingSeconds != 0 || s.BonusCoins != 0 || len(s.AvailableHugTypes) != 1 {
		t.Fatalf("unrelated pair data: %+v", s)
	}
	if s := users[2].HugState; s == nil || s.CanHug || s.RemainingSeconds < 235 || s.RemainingSeconds > 240 || s.BonusCoins != 2 || len(s.AvailableHugTypes) != 6 {
		t.Fatalf("intimacy reduction and unlocks: %+v", s)
	}
}
