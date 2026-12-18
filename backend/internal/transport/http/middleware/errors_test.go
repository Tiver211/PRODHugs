package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"go-service-template/pkg/crypto"
)

func TestBusyPasswordResponse(t *testing.T) {
	e := echo.New()
	handler := StrictErrorMiddleware(func(echo.Context, any) (any, error) {
		return nil, fmt.Errorf("hash password: %w", crypto.ErrBusy)
	}, "Login")
	e.POST("/", func(c echo.Context) error {
		_, err := handler(c, nil)
		return err
	})
	res := httptest.NewRecorder()
	e.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/", nil))
	if res.Code != http.StatusTooManyRequests || res.Header().Get("Retry-After") != "2" {
		t.Fatalf("unexpected overload response: %d %v", res.Code, res.Header())
	}
}
