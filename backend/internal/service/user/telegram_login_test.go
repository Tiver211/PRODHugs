package user

import (
	"context"
	"errors"
	"go-service-template/internal/errorz"
	"os"
	"testing"
	"time"

	userrepo "go-service-template/internal/repository/user"
	"go-service-template/internal/telegram"
	"go-service-template/pkg/crypto"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The smoke script supplies a disposable, migrated database and unique names.
func TestTelegramRegistration(t *testing.T) {
	url := os.Getenv("SMOKE_DATABASE_URL")
	if url == "" {
		t.Skip("requires smoke database")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	name := os.Getenv("SMOKE_USERNAME")
	hash, err := crypto.GenerateHash(ctx, os.Getenv("SMOKE_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "INSERT INTO users (username,password,role) VALUES ($1,$2,'user')", name, hash); err != nil {
		t.Fatal(err)
	}

	svc := New(userrepo.New(db), nil)
	// A matching Telegram username must not take over a password account.
	info := &telegram.TelegramUserInfo{TelegramID: time.Now().UnixMicro(), Username: name}
	u, err := svc.LoginViaTelegram(ctx, info)
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != name+"_1" || u.TelegramID == nil || *u.TelegramID != info.TelegramID {
		t.Fatal("expected a separate, linked account")
	}
	again, err := svc.LoginViaTelegram(ctx, info)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != u.ID {
		t.Fatal("Telegram login created a duplicate account")
	}
	for _, password := range []string{"", "Not-the-password-123"} {
		if _, err := svc.UnlinkTelegram(ctx, u.ID, password); !errors.Is(err, errorz.ErrWrongPassword) {
			t.Fatal("unexpected unlink result", err)
		}
	}
	if _, err := svc.repo.SetTelegramID(ctx, u.ID, info.TelegramID+1); err == nil {
		t.Fatal("link must not replace an existing Telegram account")
	}
	checkPasswordCodes(t, db, svc, u)
	if _, err := svc.repo.ClearTelegramID(ctx, u.ID, u.HashedPassword, info.TelegramID); !errors.Is(err, errorz.ErrWrongPassword) {
		t.Fatal("stale password accepted", err)
	}
	unlinked, err := svc.UnlinkTelegram(ctx, u.ID, "Other-test-128")
	if err != nil || unlinked.TelegramID != nil {
		t.Fatal("expected password-confirmed unlink", err)
	}
}
