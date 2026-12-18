package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

func TestMiniAppLoginRateLimit(t *testing.T) {
	const path = "/api/v1/auth/telegram/miniapp"
	e := echo.New()
	e.Use(AuthRateLimitMiddleware(nil, rate.Inf, 10, map[string]PathRateLimit{
		path: {Rate: rate.Every(12 * time.Second), Burst: 5, TTL: time.Minute},
	}))
	e.POST(path, func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	for i := 1; i <= 6; i++ {
		res := httptest.NewRecorder()
		e.ServeHTTP(res, httptest.NewRequest(http.MethodPost, path, nil))
		want := http.StatusOK
		if i == 6 {
			want = http.StatusTooManyRequests
		}
		if res.Code != want {
			t.Fatalf("attempt %d: status %d, want %d", i, res.Code, want)
		}
	}
}
