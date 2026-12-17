package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/repository"
)

func (r *repo) IssuePasswordCode(ctx context.Context, id uuid.UUID, digest []byte) (bool, error) {
	n, err := repository.Queries(ctx, r.q).IssuePasswordCode(ctx, storage.IssuePasswordCodeParams{UserID: id, Digest: digest})
	return n == 1, err
}

func (r *repo) AttemptPasswordCode(ctx context.Context, id uuid.UUID, digest []byte) (bool, error) {
	ok, err := repository.Queries(ctx, r.q).AttemptPasswordCode(ctx, storage.AttemptPasswordCodeParams{UserID: id, Candidate: digest})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return ok, err
}

func (r *repo) ReplacePasswordByTelegram(ctx context.Context, id uuid.UUID, chatID int64, oldHash, newHash string) (bool, error) {
	n, err := repository.Queries(ctx, r.q).ReplacePasswordByTelegram(ctx, storage.ReplacePasswordByTelegramParams{UserID: id, ChatID: chatID, OldHash: oldHash, NewHash: newHash})
	return n == 1, err
}
