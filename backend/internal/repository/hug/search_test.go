package hug

import (
	"os"
	"slices"
	"testing"

	"go-service-template/internal/db"
	"go-service-template/internal/db/sqlc/storage"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestSwitchSearchLayout(t *testing.T) {
	for in, want := range map[string]string{
		"ьшырфтнф": "mishanya", "vbit": "мише", "ф_123": "a_123",
		"я": "", "ab": "", "мix": "", "123": "",
	} {
		if got := switchSearchLayout(in); got != want {
			t.Errorf("layout(%q) = %q, want %q", in, got, want)
		}
	}
}

// Use a disposable, migrated test database and roll back all fixture data.
func TestSearchUsers(t *testing.T) {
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
	if err := db.Migrate(conn); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
CREATE TEMP TABLE users (LIKE public.users INCLUDING DEFAULTS);
CREATE TEMP TABLE user_blocks (LIKE public.user_blocks INCLUDING DEFAULTS);
INSERT INTO users (username,display_name,password,role) VALUES
 ('viewer',NULL,'unused','user'),
 ('mishanya','Мишаня','unused','user'),
 ('mishanya_fan',NULL,'unused','user'),
 ('iam_mishanya',NULL,'unused','user'),
 ('other','Mishanya','unused','user'),
 ('pilot','Александр Петров','unused','user'),
 ('mishanya1',NULL,'unused','user'),
 ('mishanya2',NULL,'unused','user'),
 ('mishanya3',NULL,'unused','user');
UPDATE users SET banned_at=now() WHERE username='mishanya1';
UPDATE users SET promoted_until=now()+interval '1 hour', promotion_bid=100 WHERE username='iam_mishanya';
INSERT INTO user_blocks (blocker_id,blocked_id)
SELECT a.id,b.id FROM users a,users b WHERE (a.username,b.username) IN (('viewer','mishanya2'),('mishanya3','viewer'));
`)
	if err != nil {
		t.Fatal(err)
	}
	var viewer uuid.UUID
	if err := tx.QueryRow(ctx, "SELECT id FROM users WHERE username='viewer'").Scan(&viewer); err != nil {
		t.Fatal(err)
	}
	r := &repo{q: storage.New(tx)}
	for _, tc := range []struct {
		query         string
		limit, offset int32
		want          []string
	}{
		{"  Mishanya  ", 20, 0, []string{"mishanya", "other", "mishanya_fan", "iam_mishanya"}},
		{" @MISHANYA ", 20, 0, []string{"mishanya", "mishanya_fan", "iam_mishanya"}},
		{"@mishanya", 1, 1, []string{"mishanya_fan"}},
		{"mishnya", 1, 0, []string{"mishanya"}},
		{"@mishnya", 1, 0, []string{"mishanya"}},
		{"ьшырфтнф", 1, 0, []string{"mishanya"}},
		{"vbi", 1, 0, []string{"mishanya"}},
		{"петро", 1, 0, []string{"pilot"}},
		{"@петро", 1, 0, nil},
		{"@_f", 10, 0, []string{"mishanya_fan"}},
		{"%", 10, 0, nil},
		{"\\", 10, 0, nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			rows, err := r.SearchUsers(ctx, tc.query, viewer, tc.limit, tc.offset)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, row := range rows {
				got = append(got, row.Username)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
