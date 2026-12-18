package user

import (
	"errors"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"go-service-template/internal/errorz"
	"go-service-template/internal/models"
	"go-service-template/pkg/crypto"
)

type testMessenger struct {
	chat int64
	code string
}

func (*testMessenger) Enabled() bool { return true }
func (m *testMessenger) SendMessage(chat int64, text string) error {
	m.chat = chat
	m.code = regexp.MustCompile("[0-9]{6}").FindString(text)
	return nil
}

// Run against the migrated database and Telegram-created user from the smoke test.
func checkPasswordCodes(t *testing.T, db *pgxpool.Pool, svc *service, u *models.User) {
	t.Helper()
	ctx := t.Context()
	messenger := &testMessenger{}
	svc.SetPasswordMessenger(messenger, "test-only-key")
	issue := func() {
		t.Helper()
		if _, err := db.Exec(ctx, "UPDATE password_codes SET issued_at=now()-interval '61 seconds' WHERE user_id=$1", u.ID); err != nil {
			t.Fatal(err)
		}
		if err := svc.RequestPasswordCode(ctx, u.ID); err != nil {
			t.Fatal(err)
		}
		if messenger.chat != *u.TelegramID || messenger.code == "" {
			t.Fatal("wrong code destination or format")
		}
	}
	const password = "Temporary-test-93"
	reject := func(code string) {
		t.Helper()
		if err := svc.ChangePasswordWithCode(ctx, u.ID, code, password); !errors.Is(err, errorz.ErrInvalidPasswordCode) {
			t.Fatal("expected invalid code", err)
		}
	}
	issue()
	if !errors.Is(svc.RequestPasswordCode(ctx, u.ID), errorz.ErrCodeLimit) {
		t.Fatal("resend limit missing")
	}
	wrong := "000000"
	if messenger.code == wrong {
		wrong = "000001"
	}
	for range 5 {
		reject(wrong)
	}
	reject(messenger.code)
	issue()
	if _, err := db.Exec(ctx, "UPDATE password_codes SET issued_at=now()-interval '6 minutes' WHERE user_id=$1", u.ID); err != nil {
		t.Fatal(err)
	}
	reject(messenger.code)
	issue()
	if _, err := db.Exec(ctx, "UPDATE users SET telegram_id=telegram_id+1 WHERE id=$1", u.ID); err != nil {
		t.Fatal(err)
	}
	reject(messenger.code)
	if _, err := db.Exec(ctx, "UPDATE users SET telegram_id=$2 WHERE id=$1", u.ID, *u.TelegramID); err != nil {
		t.Fatal(err)
	}
	issue()
	attempts := make(chan error, 2)
	for range 2 {
		go func() { attempts <- svc.ChangePasswordWithCode(ctx, u.ID, messenger.code, password) }()
	}
	wins := 0
	for range 2 {
		if err := <-attempts; err == nil {
			wins++
		} else if !errors.Is(err, errorz.ErrInvalidPasswordCode) {
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatal("code must work exactly once")
	}
	reject(messenger.code)
	saved, err := svc.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := crypto.ComparePasswordAndHash(ctx, password, saved.HashedPassword); !ok || err != nil {
		t.Fatal("new password not saved")
	}
	issue()
	if err := svc.ChangePassword(ctx, u.ID, password, "Other-test-128"); err != nil {
		t.Fatal(err)
	}
	reject(messenger.code)
}
