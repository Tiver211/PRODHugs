package user

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"
	"regexp"

	"github.com/google/uuid"
	"go-service-template/internal/errorz"
	"go-service-template/internal/models"
	"go-service-template/pkg/crypto"
)

type codeMessenger interface {
	Enabled() bool
	SendMessage(int64, string) error
}

func (s *service) SetPasswordMessenger(client codeMessenger, secret string) {
	s.codeMessenger = client
	s.codeKey = []byte(secret)
}

// Bind the proof to both credentials. Changing the password or Telegram
// account invalidates an outstanding code without storing either in plaintext.
func (s *service) codeDigest(u *models.User, code string) []byte {
	mac := hmac.New(sha256.New, s.codeKey)
	_, _ = fmt.Fprintf(mac, "prodhugs:password:v1:%s:%d:%s:%s", u.ID, *u.TelegramID, u.HashedPassword, code)
	return mac.Sum(nil)
}

func (s *service) passwordAccount(ctx context.Context, id uuid.UUID) (*models.User, error) {
	if s.codeMessenger == nil || !s.codeMessenger.Enabled() || len(s.codeKey) == 0 {
		return nil, errorz.ErrCodeUnavailable
	}
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u.TelegramID == nil || *u.TelegramID <= 0 || u.BannedAt != nil {
		return nil, errorz.ErrInvalidTelegramID
	}
	return u, nil
}

func (s *service) RequestPasswordCode(ctx context.Context, id uuid.UUID) error {
	u, err := s.passwordAccount(ctx, id)
	if err != nil {
		return err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	issued, err := s.repo.IssuePasswordCode(ctx, id, s.codeDigest(u, code))
	if err != nil {
		return err
	}
	if !issued {
		return errorz.ErrCodeLimit
	}
	if err = s.codeMessenger.SendMessage(*u.TelegramID, "Код для установки пароля в Проднимашках: <code>"+code+"</code>\n\nДействует 5 минут. Не сообщай его никому. Если ты не запрашивал код, проверь доступ к аккаунту."); err != nil {
		// Transport errors may contain the bot URL. Never return or log them here.
		return errorz.ErrCodeUnavailable
	}
	return nil
}

var codePattern = regexp.MustCompile("^[0-9]{6}$")

func (s *service) ChangePasswordWithCode(ctx context.Context, id uuid.UUID, code, password string) error {
	if !codePattern.MatchString(code) {
		return errorz.ErrInvalidPasswordCode
	}
	u, err := s.passwordAccount(ctx, id)
	if err != nil {
		return err
	}
	hash, err := crypto.GenerateHashAfter(ctx, password, func() error {
		// A failed attempt must commit as well. A match consumes the code atomically.
		matched, err := s.repo.AttemptPasswordCode(ctx, id, s.codeDigest(u, code))
		if err != nil {
			return err
		}
		if !matched {
			return errorz.ErrInvalidPasswordCode
		}
		return nil
	})
	if err != nil {
		return err
	}
	changed, err := s.repo.ReplacePasswordByTelegram(ctx, id, *u.TelegramID, u.HashedPassword, hash)
	if err != nil {
		return err
	}
	if !changed {
		return errorz.ErrInvalidPasswordCode
	}
	return s.RevokeAllUserRefreshTokens(ctx, id)
}
