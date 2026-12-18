package hug

import (
	"context"
	"strings"

	"go-service-template/internal/db/sqlc/storage"
	"go-service-template/internal/models"
	"go-service-template/internal/repository"

	"github.com/google/uuid"
)

func (r *repo) GetRecentFeed(ctx context.Context, limit, offset int32) ([]*models.HugFeedItem, error) {
	q := repository.Queries(ctx, r.q)

	rows, err := q.GetRecentHugsFeed(ctx, storage.GetRecentHugsFeedParams{
		Lim: limit,
		Off: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*models.HugFeedItem, len(rows))
	for i, row := range rows {
		result[i] = toModelFeedItem(row)
	}
	return result, nil
}

func (r *repo) GetHugActivity(ctx context.Context) ([]*models.HugActivityItem, error) {
	q := repository.Queries(ctx, r.q)

	rows, err := q.GetHugActivity(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*models.HugActivityItem, len(rows))
	for i, row := range rows {
		result[i] = &models.HugActivityItem{
			Timestamp: row.BucketTime.Time,
			Count:     row.HugCount,
		}
	}
	return result, nil
}

func (r *repo) GetLeaderboard(ctx context.Context, limit, offset int32) ([]*models.LeaderboardEntry, error) {
	q := repository.Queries(ctx, r.q)

	rows, err := q.GetLeaderboard(ctx, storage.GetLeaderboardParams{
		Lim: limit,
		Off: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*models.LeaderboardEntry, len(rows))
	for i, row := range rows {
		result[i] = toModelLeaderboardEntry(row)
	}
	return result, nil
}

func (r *repo) GetUserStats(ctx context.Context, userID uuid.UUID, gender *string) (*models.UserStats, error) {
	q := repository.Queries(ctx, r.q)

	row, err := q.GetUserStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	return toModelUserStats(row, gender), nil
}

func (r *repo) SearchUsers(ctx context.Context, query string, viewerID uuid.UUID, limit, offset int32) ([]*models.User, error) {
	q := repository.Queries(ctx, r.q)

	query, usernameOnly := strings.CutPrefix(strings.TrimSpace(query), "@")
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		rows, err := q.ListAllUsers(ctx, storage.ListAllUsersParams{
			ViewerID: viewerID,
			Lim:      limit,
			Off:      offset,
		})
		if err != nil {
			return nil, err
		}
		result := make([]*models.User, len(rows))
		for i, row := range rows {
			result[i] = toModelUserListItemFromAll(row)
		}
		return repository.WithHugStates(ctx, q, viewerID, result)
	}

	rows, err := q.SearchUsers(ctx, storage.SearchUsersParams{
		Query:        query,
		UsernameOnly: usernameOnly,
		Pattern:      "%" + escapeSearch.Replace(query) + "%",
		Layout:       escapeSearch.Replace(switchSearchLayout(query)),
		ViewerID:     viewerID,
		Lim:          limit,
		Off:          offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*models.User, len(rows))
	for i, row := range rows {
		result[i] = toModelUserListItem(row)
	}
	return repository.WithHugStates(ctx, q, viewerID, result)
}
