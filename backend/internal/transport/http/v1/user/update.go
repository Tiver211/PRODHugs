package user

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go-service-template/internal/errorz"
	"go-service-template/internal/transport/http/middleware"
	v1 "go-service-template/internal/transport/http/v1"

	"github.com/google/uuid"
)

var (
	hasLetter  = regexp.MustCompile(`[a-zA-Z]`)
	hasDigit   = regexp.MustCompile(`[0-9]`)
	hasSpecial = regexp.MustCompile(`[^a-zA-Z0-9\s]`)
)

func (h *UserHandler) UpdateUserSettings(ctx context.Context, req v1.UpdateUserSettingsRequestObject) (v1.UpdateUserSettingsResponseObject, error) {
	userID := ctx.Value(middleware.UserIDContextKey).(uuid.UUID)

	var gender *string
	if req.Body.Gender != nil {
		g := string(*req.Body.Gender)
		gender = &g
	}

	// display_name: trim whitespace; treat empty string as clearing the name
	var displayName *string
	if req.Body.DisplayName != nil {
		dn := strings.TrimSpace(*req.Body.DisplayName)
		if dn == "" {
			// explicit null / empty → clear
			displayName = nil
		} else {
			displayName = &dn
		}
	}

	// tag: trim whitespace; treat empty string as clearing the tag
	var tag *string
	if req.Body.Tag != nil {
		t := strings.TrimSpace(*req.Body.Tag)
		if t == "" {
			tag = nil
		} else {
			tag = &t
		}
	}

	u, err := h.svc.UpdateSettings(ctx, userID, gender, displayName, tag)
	if err != nil {
		if errors.Is(err, errorz.ErrInsufficientBalance) {
			return v1.UpdateUserSettings400JSONResponse{
				BadRequestJSONResponse: v1.BadRequestJSONResponse{
					Code:    v1.INSUFFICIENTBALANCE,
					Message: "Недостаточно обнимань для смены тега (нужно 5)",
				},
			}, nil
		}
		return nil, err
	}

	resp := v1.UpdateUserSettings200JSONResponse(toV1User(u))
	return resp, nil
}

func (h *UserHandler) ChangePassword(ctx context.Context, req v1.ChangePasswordRequestObject) (v1.ChangePasswordResponseObject, error) {
	userID := ctx.Value(middleware.UserIDContextKey).(uuid.UUID)

	if req.Body == nil || (req.Body.OldPassword == nil) == (req.Body.TelegramCode == nil) {
		return v1.ChangePassword400JSONResponse{BadRequestJSONResponse: v1.BadRequestJSONResponse{Code: v1.INVALIDCREDENTIALS, Message: "Выбери один способ подтверждения"}}, nil
	}
	// Validate new password strength
	if !hasLetter.MatchString(req.Body.NewPassword) {
		return v1.ChangePassword400JSONResponse{
			BadRequestJSONResponse: v1.BadRequestJSONResponse{
				Code:    v1.WEAKPASSWORD,
				Message: "password must contain at least one letter",
			},
		}, nil
	}
	if !hasDigit.MatchString(req.Body.NewPassword) {
		return v1.ChangePassword400JSONResponse{
			BadRequestJSONResponse: v1.BadRequestJSONResponse{
				Code:    v1.WEAKPASSWORD,
				Message: "password must contain at least one digit",
			},
		}, nil
	}
	if !hasSpecial.MatchString(req.Body.NewPassword) {
		return v1.ChangePassword400JSONResponse{
			BadRequestJSONResponse: v1.BadRequestJSONResponse{
				Code:    v1.WEAKPASSWORD,
				Message: "password must contain at least one special character",
			},
		}, nil
	}

	var err error
	if req.Body.TelegramCode != nil {
		err = h.svc.ChangePasswordWithCode(ctx, userID, *req.Body.TelegramCode, req.Body.NewPassword)
		if errors.Is(err, errorz.ErrInvalidPasswordCode) || errors.Is(err, errorz.ErrInvalidTelegramID) || errors.Is(err, errorz.ErrCodeUnavailable) {
			return v1.ChangePassword400JSONResponse{BadRequestJSONResponse: v1.BadRequestJSONResponse{Code: v1.INVALIDPASSWORDCODE, Message: "Код неверный или истёк. Проверь его или запроси новый."}}, nil
		}
	} else {
		err = h.svc.ChangePassword(ctx, userID, *req.Body.OldPassword, req.Body.NewPassword)
	}
	if err != nil {
		if errors.Is(err, errorz.ErrWrongPassword) {
			return v1.ChangePassword400JSONResponse{
				BadRequestJSONResponse: v1.BadRequestJSONResponse{
					Code:    v1.WRONGPASSWORD,
					Message: "current password is incorrect",
				},
			}, nil
		}
		return nil, err
	}

	return v1.ChangePassword200JSONResponse{
		Message: "password changed successfully",
	}, nil
}

func (h *UserHandler) PromoteUser(ctx context.Context, req v1.PromoteUserRequestObject) (v1.PromoteUserResponseObject, error) {
	userID := ctx.Value(middleware.UserIDContextKey).(uuid.UUID)

	u, err := h.svc.PromoteUser(ctx, userID, int32(req.Body.Bid), req.Body.Message)
	if err != nil {
		if errors.Is(err, errorz.ErrInsufficientBalance) {
			return v1.PromoteUser400JSONResponse{
				BadRequestJSONResponse: v1.BadRequestJSONResponse{
					Code:    v1.INSUFFICIENTBALANCE,
					Message: "Недостаточно монет",
				},
			}, nil
		}
		return nil, err
	}

	return v1.PromoteUser200JSONResponse(toV1UserListItem(u)), nil
}

func (h *UserHandler) RequestPasswordCode(ctx context.Context, _ v1.RequestPasswordCodeRequestObject) (v1.RequestPasswordCodeResponseObject, error) {
	id := ctx.Value(middleware.UserIDContextKey).(uuid.UUID)
	err := h.svc.RequestPasswordCode(ctx, id)
	switch {
	case err == nil:
		return v1.RequestPasswordCode204Response{}, nil
	case errors.Is(err, errorz.ErrCodeLimit):
		return v1.RequestPasswordCode429JSONResponse{Code: v1.PASSWORDCODELIMIT, Message: "Новый код можно запросить раз в минуту."}, nil
	case errors.Is(err, errorz.ErrInvalidTelegramID):
		return v1.RequestPasswordCode400JSONResponse{BadRequestJSONResponse: v1.BadRequestJSONResponse{Code: v1.INVALIDTELEGRAMID, Message: "Нужен привязанный личный аккаунт Telegram."}}, nil
	case errors.Is(err, errorz.ErrCodeUnavailable):
		return v1.RequestPasswordCode503JSONResponse{Code: v1.PASSWORDCODEUNAVAILABLE, Message: "Не удалось отправить код. Проверь доступ к боту и попробуй через минуту."}, nil
	default:
		return nil, err
	}
}
