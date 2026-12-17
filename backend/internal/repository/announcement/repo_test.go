package announcement

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go-service-template/internal/db/sqlc/storage"
)

func TestAnnouncementLifecycle(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("requires TEST_POSTGRES_URL")
	}
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := pgx.Connect(ctx, url)
	must(err)
	defer func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	tx, err := db.Begin(ctx)
	must(err)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Error(err)
		}
	}()
	_, err = tx.Exec(ctx, `
 CREATE TEMP TABLE users(id uuid PRIMARY KEY, created_at timestamptz);
 CREATE TEMP TABLE announcements(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),message text,created_at timestamptz,created_by uuid,active bool DEFAULT true);
 CREATE TEMP TABLE announcement_dismissals(announcement_id uuid REFERENCES announcements(id) ON DELETE CASCADE,user_id uuid,PRIMARY KEY(announcement_id,user_id));`)
	must(err)
	admin, legacy, newcomer := uuid.New(), uuid.New(), uuid.New()
	_, err = tx.Exec(ctx, "INSERT INTO users VALUES ($1,now()), ($2,NULL)", admin, legacy)
	must(err)
	r := repo{q: storage.New(tx)}
	visible := func(user uuid.UUID, want string) {
		t.Helper()
		a, err := r.GetActiveForUser(ctx, user)
		must(err)
		if want == "" {
			if a != nil {
				t.Fatal("unexpected banner")
			}
			return
		}
		if a == nil || a.Message != want {
			t.Fatalf("expected banner %q, got %+v", want, a)
		}
	}
	first, err := r.Create(ctx, "first", admin)
	must(err)
	_, err = tx.Exec(ctx, "INSERT INTO users VALUES ($1,statement_timestamp())", newcomer)
	must(err)
	visible(newcomer, "")
	visible(legacy, "first")
	visible(admin, "first")
	must(r.Dismiss(ctx, first.ID, admin))
	must(r.Dismiss(ctx, first.ID, admin))
	ok, err := r.Update(ctx, first.ID, "corrected", true)
	must(err)
	if !ok {
		t.Fatal("edit failed")
	}
	visible(admin, "")
	visible(newcomer, "")
	visible(legacy, "corrected")
	items, err := r.List(ctx)
	must(err)
	if len(items) != 1 || !items[0].Active || !items[0].CreatedAt.Equal(first.CreatedAt) {
		t.Fatal("edit changed publication or dismissal hid admin controls")
	}
	second, err := r.Create(ctx, "second", admin)
	must(err)
	visible(admin, "second")
	visible(newcomer, "second")
	must(r.Delete(ctx, first.ID))
	visible(legacy, "second")
	ok, err = r.Update(ctx, second.ID, "stale draft", false)
	must(err)
	if !ok {
		t.Fatal("withdraw failed")
	}
	visible(legacy, "")
	items, err = r.List(ctx)
	must(err)
	if len(items) != 1 || items[0].Active || items[0].Message != "second" {
		t.Fatal("invalid archive")
	}
	ok, err = r.Update(ctx, second.ID, "stale edit", true)
	must(err)
	if ok {
		t.Fatal("edit revived an archived announcement")
	}
	must(r.Delete(ctx, second.ID))
	items, err = r.List(ctx)
	must(err)
	if len(items) != 0 {
		t.Fatal("delete left announcement behind")
	}
}
