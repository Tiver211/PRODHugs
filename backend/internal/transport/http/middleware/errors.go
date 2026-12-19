package middleware

import (
	"errors"
	"net/http"

	"go-service-template/internal/errorz"
	"go-service-template/internal/logging"
	v1 "go-service-template/internal/transport/http/v1"
	"go-service-template/pkg/crypto"

	"github.com/labstack/echo/v4"
)

func StrictErrorMiddleware(f v1.StrictHandlerFunc, operationID string) v1.StrictHandlerFunc {
	return func(ctx echo.Context, request interface{}) (response interface{}, err error) {
		res, err := f(ctx, request)
		if errors.Is(err, crypto.ErrBusy) {
			ctx.Response().Header().Set("Retry-After", "2")
			return nil, echo.NewHTTPError(http.StatusTooManyRequests, map[string]string{
				"code": "RATE_LIMITED", "message": "Слишком много запросов. Попробуй снова через пару секунд.",
			})
		}
		if err != nil {
			logging.OperationFailure(ctx, operationID, err)
			return nil, echo.NewHTTPError(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
		}
		return res, nil
	}
}
