package user

import (
	"context"
	"github.com/google/uuid"
	"go-service-template/internal/transport/http/authctx"
	v1 "go-service-template/internal/transport/http/v1"
)

func (h *UserHandler) ListSessions(ctx context.Context, _ v1.ListSessionsRequestObject) (v1.ListSessionsResponseObject, error) {
	id := ctx.Value(authctx.UserIDContextKey).(uuid.UUID)
	current := ctx.Value(authctx.SessionKey).(uuid.UUID)
	rows, err := h.svc.ListSessions(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make(v1.ListSessions200JSONResponse, 0, len(rows))
	for _, s := range rows {
		out = append(out, v1.AccountSession{Id: s.ID, Current: s.ID == current, Device: s.Device, LoginMethod: s.LoginMethod, StartedAt: s.StartedAt, RefreshedAt: s.RefreshedAt, ExpiresAt: s.ExpiresAt})
	}
	return out, nil
}
func (h *UserHandler) RevokeSession(ctx context.Context, r v1.RevokeSessionRequestObject) (v1.RevokeSessionResponseObject, error) {
	if err := h.svc.RevokeSession(ctx, ctx.Value(authctx.UserIDContextKey).(uuid.UUID), r.SessionId); err != nil {
		return nil, err
	}
	return v1.RevokeSession204Response{}, nil
}
func (h *UserHandler) RevokeAllSessions(ctx context.Context, _ v1.RevokeAllSessionsRequestObject) (v1.RevokeAllSessionsResponseObject, error) {
	if err := h.svc.RevokeAllUserRefreshTokens(ctx, ctx.Value(authctx.UserIDContextKey).(uuid.UUID)); err != nil {
		return nil, err
	}
	return v1.RevokeAllSessions204Response{}, nil
}
