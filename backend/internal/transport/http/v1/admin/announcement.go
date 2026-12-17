package admin

import (
	"context"
	"strings"
	"unicode/utf8"

	"go-service-template/internal/transport/http/middleware"
	v1 "go-service-template/internal/transport/http/v1"

	"github.com/google/uuid"
)

func (h *AdminHandler) CreateAnnouncement(ctx context.Context, req v1.CreateAnnouncementRequestObject) (v1.CreateAnnouncementResponseObject, error) {
	adminID := ctx.Value(middleware.UserIDContextKey).(uuid.UUID)

	if req.Body == nil || !validMessage(req.Body.Message) {
		return v1.CreateAnnouncement400JSONResponse{BadRequestJSONResponse: invalidMessage()}, nil
	}
	a, err := h.svc.CreateAnnouncement(ctx, adminID, strings.TrimSpace(req.Body.Message))
	if err != nil {
		return nil, err
	}

	return v1.CreateAnnouncement201JSONResponse{
		Id:        a.ID,
		Message:   a.Message,
		CreatedAt: a.CreatedAt,
	}, nil
}

func (h *AdminHandler) DeleteAnnouncement(ctx context.Context, req v1.DeleteAnnouncementRequestObject) (v1.DeleteAnnouncementResponseObject, error) {
	err := h.svc.DeleteAnnouncement(ctx, req.AnnouncementId)
	if err != nil {
		return nil, err
	}

	return v1.DeleteAnnouncement200JSONResponse{Message: "Announcement removed"}, nil
}

func validMessage(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 500 && !strings.ContainsRune(s, 0)
}

func invalidMessage() v1.BadRequestJSONResponse {
	return v1.BadRequestJSONResponse{Code: v1.INVALIDANNOUNCEMENT, Message: "Введите текст объявления до 500 символов"}
}

func (h *AdminHandler) ListAnnouncements(ctx context.Context, _ v1.ListAnnouncementsRequestObject) (v1.ListAnnouncementsResponseObject, error) {
	items, err := h.svc.ListAnnouncements(ctx)
	if err != nil {
		return nil, err
	}
	result := make(v1.ListAnnouncements200JSONResponse, len(items))
	for i, a := range items {
		result[i].Id = a.ID
		result[i].Message = a.Message
		result[i].CreatedAt = a.CreatedAt
		result[i].Active = a.Active
	}
	return result, nil
}

func (h *AdminHandler) UpdateAnnouncement(ctx context.Context, req v1.UpdateAnnouncementRequestObject) (v1.UpdateAnnouncementResponseObject, error) {
	if req.Body == nil || !validMessage(req.Body.Message) {
		return v1.UpdateAnnouncement400JSONResponse{BadRequestJSONResponse: invalidMessage()}, nil
	}
	updated, err := h.svc.UpdateAnnouncement(ctx, req.AnnouncementId, strings.TrimSpace(req.Body.Message), req.Body.Active)
	if err != nil {
		return nil, err
	}
	if !updated {
		return v1.UpdateAnnouncement404JSONResponse{NotFoundJSONResponse: v1.NotFoundJSONResponse{Code: v1.ANNOUNCEMENTNOTFOUND, Message: "Объявление больше не активно"}}, nil
	}
	return v1.UpdateAnnouncement204Response{}, nil
}
