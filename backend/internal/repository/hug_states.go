package repository

import (
	"context"
	"time"

	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/models"

	"github.com/google/uuid"
)

// WithHugStates loads only the viewer's pairs on the selected page.
// Background VIP processing has no viewer and needs no pair data.
func WithHugStates(ctx context.Context, q *storage.Queries, viewer uuid.UUID, users []*models.User) ([]*models.User, error) {
	if viewer == uuid.Nil || len(users) == 0 {
		return users, nil
	}
	ids := make([]uuid.UUID, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	rows, err := q.ListHugStates(ctx, storage.ListHugStatesParams{ViewerID: viewer, UserIds: ids})
	if err != nil {
		return nil, err
	}
	now := time.Now()
	states := make(map[uuid.UUID]*models.HugState, len(rows))
	for _, row := range rows {
		info := models.ComputeIntimacyInfo(int(row.RawScore))
		cd := models.HugCooldown{LastHugAt: row.LastHugAt.Time, CooldownSeconds: row.CooldownSeconds.Int32}
		if row.DeclineCooldownUntil.Valid {
			cd.DeclineCooldownUntil = &row.DeclineCooldownUntil.Time
		}
		availability := cd.Availability(now, info.CooldownReductionPct)
		states[row.ID] = &models.HugState{
			AvailableHugTypes: info.AvailableHugTypes, BonusCoins: info.BonusCoins,
			CanHug: availability.CanHug, RemainingSeconds: int(max(availability.RemainingSeconds, availability.DeclineRemaining)),
		}
	}
	for _, u := range users {
		u.HugState = states[u.ID]
	}
	return users, nil
}
