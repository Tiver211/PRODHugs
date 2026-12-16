package v2

import (
	"context"

	"github.com/google/uuid"
)

func (h *Handler) GetYearRecap(ctx context.Context, _ GetYearRecapRequestObject) (GetYearRecapResponseObject, error) {
	userID, ok := userIDFromCtx(ctx)
	if !ok || userID == uuid.Nil {
		return GetYearRecap401JSONResponse{UnauthorizedJSONResponse{Code: "UNAUTHORIZED", Message: "missing user"}}, nil
	}

	rows, err := h.hugSvc.GetYearRecap(ctx, userID)
	if err != nil {
		return nil, err
	}
	var response GetYearRecap200JSONResponse
	response.Headers.CacheControl = "private, no-store"
	response.Body.Hugs = make([]RecapHug, len(rows))
	for i, row := range rows {
		response.Body.Hugs[i] = RecapHug{
			Day: row.Day, Time: row.Time, FriendId: row.FriendID, Friend: row.Friend,
			Sent: row.Sent, Kind: row.Kind, Comment: row.HasComment,
		}
	}
	return response, nil
}
