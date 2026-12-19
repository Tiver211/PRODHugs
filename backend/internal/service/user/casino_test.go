package user

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"go-service-template/internal/errorz"
	"go-service-template/internal/models"
)

type casinoTestRepo struct {
	repo
	user models.User
}

func (r *casinoTestRepo) LockForUpdate(context.Context, uuid.UUID) (*models.User, error) {
	return &r.user, nil
}
func (r *casinoTestRepo) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestCasinoCooldown(t *testing.T) {
	ctx := t.Context()
	id := uuid.New()
	until := time.Now().Add(time.Minute)
	r := &casinoTestRepo{user: models.User{ID: id, CaptchaType: "casino", CaptchaCooldownUntil: &until}}
	s := service{repo: r, tx: r}
	if _, _, err := s.GenerateCasinoCaptcha(ctx, id); err != errorz.ErrCaptchaCooldown {
		t.Fatal("new session", err)
	}
	if _, err := s.SpinCasino(ctx, uuid.New(), id); err != errorz.ErrCaptchaCooldown {
		t.Fatal("existing session", err)
	}
	until = time.Now().Add(-time.Second)
	allowed := false
	if err := s.withCasino(ctx, id, func(context.Context) error { allowed = true; return nil }); err != nil || !allowed {
		t.Fatal("expired penalty", err)
	}
}
