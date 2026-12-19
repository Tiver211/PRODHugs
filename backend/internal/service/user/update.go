package user

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/errorz"
	"go-service-template/internal/models"
	"go-service-template/pkg/crypto"

	"github.com/google/uuid"
)

const tagChangeCost = 5

func (s *service) UpdateSettings(ctx context.Context, id uuid.UUID, gender *string, displayName *string, tag *string) (*models.User, error) {
	// Setting a non-empty tag that differs from the current one costs coins.
	// Clearing (removing) a tag is free.
	if tag != nil && *tag != "" {
		currentUser, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}

		// Only charge if the new tag is different from the current one.
		if currentUser.Tag == nil || *currentUser.Tag != *tag {
			var result *models.User
			err := s.tx.RunInTx(ctx, func(txCtx context.Context) error {
				bal, err := s.balanceRepo.DeductBalance(txCtx, id, tagChangeCost)
				if err != nil {
					return err
				}
				if bal == nil {
					return errorz.ErrInsufficientBalance
				}
				result, err = s.repo.UpdateSettings(txCtx, id, gender, displayName, tag)
				return err
			})
			if err != nil {
				return nil, err
			}
			return result, nil
		}
	}

	// No cost: tag is nil (not provided), empty (clearing), or unchanged.
	return s.repo.UpdateSettings(ctx, id, gender, displayName, tag)
}

func (s *service) GetTelegramID(ctx context.Context, userID uuid.UUID) (*int64, error) {
	return s.repo.GetTelegramID(ctx, userID)
}

// GenerateLinkToken creates a deep-link token for Telegram account linking.
// Returns the token and the full bot deep-link URL.
func (s *service) GenerateLinkToken(ctx context.Context, userID uuid.UUID) (string, string, error) {
	if s.telegramLinkStore == nil || s.botUsername == "" {
		return "", "", fmt.Errorf("telegram linking not configured")
	}

	token, err := s.telegramLinkStore.GenerateToken(userID)
	if err != nil {
		return "", "", fmt.Errorf("generate link token: %w", err)
	}

	botURL := fmt.Sprintf("https://t.me/%s?start=%s", s.botUsername, token)
	return token, botURL, nil
}

// UnlinkTelegram removes the Telegram ID from the user.
func (s *service) UnlinkTelegram(ctx context.Context, userID uuid.UUID, password string) (*models.User, error) {
	// Telegram signups have a random password hash. Require proof the
	// user can actually sign in after removing Telegram.
	if password == "" {
		return nil, errorz.ErrWrongPassword
	}
	u, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u.TelegramID == nil || u.BannedAt != nil {
		return nil, errorz.ErrWrongPassword
	}
	ok, err := crypto.ComparePasswordAndHash(ctx, password, u.HashedPassword)
	if err != nil {
		return nil, fmt.Errorf("verify password for unlink: %w", err)
	}
	if !ok {
		return nil, errorz.ErrWrongPassword
	}
	return s.repo.ClearTelegramID(ctx, userID, u.HashedPassword, *u.TelegramID)
}

func (s *service) ChangePassword(ctx context.Context, id uuid.UUID, oldPassword, newPassword string) error {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	ok, err := crypto.ComparePasswordAndHash(ctx, oldPassword, u.HashedPassword)
	if err != nil {
		return fmt.Errorf("failed to compare password: %w", err)
	}
	if !ok {
		return errorz.ErrWrongPassword
	}

	hash, err := crypto.GenerateHash(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	if err := s.repo.UpdatePassword(ctx, id, hash); err != nil {
		return err
	}
	return s.RevokeAllUserRefreshTokens(ctx, id)
}

func (s *service) SaveRefreshToken(ctx context.Context, jti string, userID uuid.UUID, expiresAtUnix int64, session models.AccountSession) error {
	return s.refreshTokenRepo.SaveRefreshToken(ctx, jti, userID, expiresAtUnix, session)
}

func (s *service) ListSessions(ctx context.Context, id uuid.UUID) ([]models.AccountSession, error) {
	return s.refreshTokenRepo.ListSessions(ctx, id)
}
func (s *service) RevokeSession(ctx context.Context, id, sid uuid.UUID) error {
	return s.refreshTokenRepo.RevokeSession(ctx, id, sid)
}

func (s *service) RevokeRefreshToken(ctx context.Context, jti string) error {
	if s.refreshTokenRepo == nil {
		return nil
	}
	return s.refreshTokenRepo.RevokeRefreshToken(ctx, jti)
}

func (s *service) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	if s.refreshTokenRepo == nil {
		return nil
	}
	return s.refreshTokenRepo.RevokeAllUserRefreshTokens(ctx, userID)
}

func (s *service) RotateRefreshToken(ctx context.Context, oldJTI, newJTI string, userID uuid.UUID, expiresAtUnix int64) (uuid.UUID, error) {
	if s.refreshTokenRepo == nil {
		return uuid.Nil, fmt.Errorf("refresh token repository is not configured")
	}
	return s.refreshTokenRepo.RotateRefreshToken(ctx, oldJTI, newJTI, userID, expiresAtUnix)
}

func (s *service) PromoteUser(ctx context.Context, id uuid.UUID, bid int32, message *string) (*models.User, error) {
	var result *models.User
	err := s.tx.RunInTx(ctx, func(txCtx context.Context) error {
		u, err := s.repo.LockForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		now := time.Now()
		isAlreadyPromoted := u.PromotedUntil != nil && u.PromotedUntil.After(now)

		var promotedUntil time.Time
		farFuture := now.Add(100 * 365 * 24 * time.Hour)

		if isAlreadyPromoted {
			// If already in top, pay the difference and keep the same timer
			cost := bid - u.PromotionBid
			if cost < 0 {
				cost = 0 // Allow updating message without paying more, but don't refund
			}
			promotedUntil = *u.PromotedUntil

			if cost > 0 {
				bal, err := s.balanceRepo.DeductBalance(txCtx, id, cost)
				if err != nil {
					return err
				}
				if bal == nil {
					return errorz.ErrInsufficientBalance
				}
			}
		} else {
			// First time or expired, pay full price and get 24h
			cost := bid
			promotedUntil = farFuture

			if cost > 0 {
				bal, err := s.balanceRepo.DeductBalance(txCtx, id, cost)
				if err != nil {
					return err
				}
				if bal == nil {
					return errorz.ErrInsufficientBalance
				}
			}
		}

		result, err = s.repo.PromoteUser(txCtx, id, promotedUntil, message, bid)
		return err
	})

	if err != nil {
		return nil, err
	}
	if s.onPromotionUpdated != nil {
		s.onPromotionUpdated()
	}
	return result, nil
}
