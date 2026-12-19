package telegram

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go-service-template/internal/logging"

	tgbot "github.com/go-telegram/bot"
	"golang.org/x/time/rate"
)

func telegramErrorKind(err error) string {
	var clientErr *clientError
	var limited *tgbot.TooManyRequestsError
	switch {
	case errors.As(err, &clientErr):
		return clientErr.kind
	case errors.As(err, &limited), errors.Is(err, tgbot.ErrorTooManyRequests):
		return "rate_limited"
	case errors.Is(err, tgbot.ErrorForbidden):
		return "forbidden"
	case errors.Is(err, tgbot.ErrorUnauthorized):
		return "unauthorized"
	case errors.Is(err, tgbot.ErrorConflict):
		return "conflict"
	case errors.Is(err, tgbot.ErrorBadRequest):
		return "bad_request"
	default:
		return logging.ErrorKind(err)
	}
}

// The SDK default logger can print entire updates and bot URLs on retries.
func sdkErrorHandler(logger *slog.Logger) tgbot.ErrorsHandler {
	limiter := rate.NewLimiter(rate.Every(time.Minute), 1)
	return func(err error) {
		if !errors.Is(err, context.Canceled) && limiter.Allow() {
			logger.Warn("telegram bot: SDK error", "error_kind", telegramErrorKind(err))
		}
	}
}
