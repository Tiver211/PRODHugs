package announcement

import (
	"context"

	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/models"
	"go-service-template/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	q *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{q: storage.New(db)}
}

func (r *repo) GetActiveForUser(ctx context.Context, userID uuid.UUID) (*models.Announcement, error) {
	q := repository.Queries(ctx, r.q)

	row, err := q.GetActiveAnnouncementForUser(ctx, userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &models.Announcement{
		ID:        row.ID,
		Message:   row.Message,
		CreatedAt: row.CreatedAt.Time,
		CreatedBy: row.CreatedBy,
		Active:    true,
	}, nil
}

func fromRow(row storage.Announcement) models.Announcement {
	return models.Announcement{ID: row.ID, Message: row.Message, CreatedAt: row.CreatedAt.Time, CreatedBy: row.CreatedBy, Active: row.Active}
}

func (r *repo) List(ctx context.Context) ([]models.Announcement, error) {
	rows, err := repository.Queries(ctx, r.q).ListAnnouncements(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]models.Announcement, len(rows))
	for i, row := range rows {
		items[i] = fromRow(row)
	}
	return items, nil
}

func (r *repo) Create(ctx context.Context, message string, createdBy uuid.UUID) (*models.Announcement, error) {
	q := repository.Queries(ctx, r.q)

	// The caller holds a transaction. Serialize publications across API replicas
	// before taking the snapshot used to deactivate the previous banner.
	if err := q.LockAnnouncementPublication(ctx); err != nil {
		return nil, err
	}
	row, err := q.CreateAnnouncement(ctx, storage.CreateAnnouncementParams{
		Message:   message,
		CreatedBy: createdBy,
	})
	if err != nil {
		return nil, err
	}

	item := fromRow(row)
	return &item, nil
}

func (r *repo) Update(ctx context.Context, id uuid.UUID, message string, active bool) (bool, error) {
	_, err := repository.Queries(ctx, r.q).UpdateAnnouncement(ctx, storage.UpdateAnnouncementParams{ID: id, Message: message, Active: active})
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *repo) Delete(ctx context.Context, id uuid.UUID) error {
	return repository.Queries(ctx, r.q).DeleteAnnouncement(ctx, id)
}

func (r *repo) Dismiss(ctx context.Context, announcementID, userID uuid.UUID) error {
	q := repository.Queries(ctx, r.q)
	return q.DismissAnnouncement(ctx, storage.DismissAnnouncementParams{
		AnnouncementID: announcementID,
		UserID:         userID,
	})
}
