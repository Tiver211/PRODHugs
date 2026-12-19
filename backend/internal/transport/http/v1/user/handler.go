package user

import (
	"context"
	"errors"
	"go-service-template/internal/transport/http/authctx"
	"time"

	"go-service-template/internal/errorz"
	"go-service-template/internal/jwt"
	"go-service-template/internal/models"
	userService "go-service-template/internal/service/user"
	"go-service-template/internal/telegram"
	v1 "go-service-template/internal/transport/http/v1"

	"github.com/google/uuid"
)

type service interface {
	RequestPasswordCode(context.Context, uuid.UUID) error
	ChangePasswordWithCode(context.Context, uuid.UUID, string, string) error
	Login(ctx context.Context, username string, password string) (*models.User, string, string, error)
	LoginViaTelegram(ctx context.Context, info *telegram.TelegramUserInfo) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	UpdateSettings(ctx context.Context, id uuid.UUID, gender *string, displayName *string, tag *string) (*models.User, error)
	ChangePassword(ctx context.Context, id uuid.UUID, oldPassword, newPassword string) error
	GenerateLinkToken(ctx context.Context, userID uuid.UUID) (string, string, error)
	UnlinkTelegram(ctx context.Context, userID uuid.UUID, password string) (*models.User, error)
	SaveRefreshToken(ctx context.Context, jti string, userID uuid.UUID, expiresAtUnix int64, session models.AccountSession) error
	ListSessions(context.Context, uuid.UUID) ([]models.AccountSession, error)
	RevokeSession(context.Context, uuid.UUID, uuid.UUID) error
	RevokeRefreshToken(ctx context.Context, jti string) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error
	RotateRefreshToken(ctx context.Context, oldJTI, newJTI string, userID uuid.UUID, expiresAtUnix int64) (uuid.UUID, error)
	PromoteUser(ctx context.Context, id uuid.UUID, bid int32, message *string) (*models.User, error)
	ListVIPUsers(ctx context.Context, viewerID uuid.UUID) ([]*models.User, error)
	GenerateSudokuCaptcha(ctx context.Context, userID uuid.UUID) (uuid.UUID, [][]int, error)
	VerifySudokuCell(ctx context.Context, captchaID uuid.UUID, userID uuid.UUID, row, col, value int) (*userService.CaptchaResult, error)
	CompleteSudoku(ctx context.Context, captchaID uuid.UUID, userID uuid.UUID) (string, error)
	GenerateCasinoCaptcha(ctx context.Context, userID uuid.UUID) (uuid.UUID, time.Time, error)
	SpinCasino(ctx context.Context, captchaID uuid.UUID, userID uuid.UUID) (*userService.CasinoSpinResult, error)
}

type UserHandler struct {
	svc          service
	jwtManager   *jwt.Manager
	cookieSecure bool
	loginStore   *telegram.LoginStore
	botUsername  string
	botToken     string
}

func New(svc service, jwtManager *jwt.Manager, cookieSecure bool) *UserHandler {
	return &UserHandler{svc: svc, jwtManager: jwtManager, cookieSecure: cookieSecure}
}

// SetTelegramLoginStore configures the login store and bot username for
// the Telegram login endpoints. Called after construction.
func (h *UserHandler) SetTelegramLoginStore(store *telegram.LoginStore, botUsername string) {
	h.loginStore = store
	h.botUsername = botUsername
}

// SetTelegramMiniAppBotToken configures server-side verification of Telegram
// Mini App initData. The token is never exposed to the client.
func (h *UserHandler) SetTelegramMiniAppBotToken(botToken string) {
	h.botToken = botToken
}

// TelegramMiniAppLogin exchanges Telegram's signed Web App initData for the
// same PRODHugs JWT used by the regular website.
func (h *UserHandler) TelegramMiniAppLogin(ctx context.Context, req v1.TelegramMiniAppLoginRequestObject) (v1.TelegramMiniAppLoginResponseObject, error) {
	if h.botToken == "" || req.Body == nil {
		return v1.TelegramMiniAppLogin401JSONResponse{UnauthorizedJSONResponse: v1.UnauthorizedJSONResponse{
			Message: "invalid Telegram login", Code: v1.INVALIDCREDENTIALS,
		}}, nil
	}
	info, err := telegram.ValidateMiniAppInitData(req.Body.InitData, h.botToken, time.Now(), 5*time.Minute)
	if err != nil {
		return v1.TelegramMiniAppLogin401JSONResponse{UnauthorizedJSONResponse: v1.UnauthorizedJSONResponse{
			Message: "invalid Telegram login", Code: v1.INVALIDCREDENTIALS,
		}}, nil
	}
	u, err := h.svc.LoginViaTelegram(ctx, info)
	if err != nil {
		if errors.Is(err, errorz.ErrUserBanned) {
			return v1.TelegramMiniAppLogin403JSONResponse{ForbiddenJSONResponse: v1.ForbiddenJSONResponse{
				Message: "Ваш аккаунт заблокирован", Code: v1.USERBANNED,
			}}, nil
		}
		return nil, err
	}
	device, _ := ctx.Value(authctx.DeviceKey).(string)
	session := models.AccountSession{ID: uuid.New(), Device: device, LoginMethod: "miniapp"}
	accessToken, _, err := h.jwtManager.GenerateSessionToken(u.ID, u.Role, session.ID)
	if err != nil {
		return nil, err
	}
	refreshToken, jti, expUnix, err := h.jwtManager.GenerateRefreshToken(u.ID)
	if err != nil {
		return nil, err
	}
	if err := h.svc.SaveRefreshToken(ctx, jti, u.ID, expUnix, session); err != nil {
		return nil, err
	}
	cookieStr := makeRefreshCookie(refreshToken, h.jwtManager.RefreshTokenDuration(), h.cookieSecure).String()
	return v1.TelegramMiniAppLogin200JSONResponse{
		Body:    v1.AuthResponse{User: toV1User(u), Token: accessToken},
		Headers: v1.TelegramMiniAppLogin200ResponseHeaders{SetCookie: &cookieStr},
	}, nil
}

func ptr[T any](v T) *T {
	return &v
}

func toV1User(u *models.User) v1.User {
	bal := int(u.Balance)
	user := v1.User{
		Id:                   u.ID,
		Username:             u.Username,
		Role:                 v1.UserRole(u.Role),
		DisplayName:          u.DisplayName,
		Tag:                  u.Tag,
		SpecialTag:           u.SpecialTag,
		TelegramId:           u.TelegramID,
		CaptchaType:          v1.CaptchaType(u.CaptchaType),
		CaptchaCooldownUntil: u.CaptchaCooldownUntil,
		PromotedUntil:        u.PromotedUntil,
		PromotionMessage:     u.PromotionMessage,
		PromotionBid:         ptr(int(u.PromotionBid)),
		VipRemainingSeconds:  ptr(int(u.VipRemainingSeconds)),
		VipCooldownUntil:     u.VipCooldownUntil,
		IsRecentlyActive:     ptr(u.IsRecentlyActive),
		Balance:              &bal,
	}
	if u.Gender != nil {
		g := v1.Gender(*u.Gender)
		user.Gender = &g
	}
	return user
}

func toV1UserListItem(u *models.User) v1.UserListItem {
	var avgResponseTime *float32
	if u.AvgResponseTime != nil {
		val := float32(*u.AvgResponseTime)
		avgResponseTime = &val
	}

	item := v1.UserListItem{
		HugState:            (*v1.HugState)(u.HugState),
		Id:                  u.ID,
		Username:            u.Username,
		Role:                u.Role,
		DisplayName:         u.DisplayName,
		Tag:                 u.Tag,
		SpecialTag:          u.SpecialTag,
		IsTelegramLinked:    u.IsTelegramLinked,
		AvgResponseTime:     avgResponseTime,
		PromotedUntil:       u.PromotedUntil,
		PromotionMessage:    u.PromotionMessage,
		PromotionBid:        ptr(int(u.PromotionBid)),
		VipRemainingSeconds: ptr(int(u.VipRemainingSeconds)),
		VipCooldownUntil:    u.VipCooldownUntil,
		IsRecentlyActive:    ptr(u.IsRecentlyActive),
	}
	if u.Gender != nil {
		g := v1.Gender(*u.Gender)
		item.Gender = &g
	}
	return item
}
