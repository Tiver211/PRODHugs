package app

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go-service-template/internal/config"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

func TestMiniAppLoginRateLimit(t *testing.T) {
	t.Setenv("AUTH_RATE_LIMIT_DISABLED", "false")
	t.Run("memory", func(t *testing.T) {
		checkTelegramLimits(t, nil)
	})
	t.Run("valkey", func(t *testing.T) {
		addr := os.Getenv("TEST_VALKEY_ADDR")
		if addr == "" {
			t.Skip("requires TEST_VALKEY_ADDR")
		}
		db := redis.NewClient(&redis.Options{Addr: addr})
		t.Cleanup(func() { _ = db.Close() })
		checkTelegramLimits(t, db)
	})
}

func checkTelegramLimits(t *testing.T, db *redis.Client) {
	t.Helper()
	a := App{cfg: &config.Config{}, l: slog.New(slog.NewTextHandler(io.Discard, nil)), valkey: db}
	if err := a.initEcho(); err != nil {
		t.Fatal(err)
	}
	// Use a fresh address for each run so shared Valkey keys never collide.
	id := uuid.New()
	addr := net.JoinHostPort(net.IP(id[:]).String(), "1234")
	check := func(path string, burst int) {
		t.Helper()
		a.e.POST(path, func(c echo.Context) error { return c.NoContent(http.StatusOK) })
		for i := 1; i <= burst+1; i++ {
			req := httptest.NewRequest(http.MethodPost, path, nil)
			req.RemoteAddr = addr
			res := httptest.NewRecorder()
			a.e.ServeHTTP(res, req)
			want := http.StatusOK
			if i > burst {
				want = http.StatusTooManyRequests
			}
			if res.Code != want {
				t.Fatalf("%s attempt %d: status %d, want %d", path, i, res.Code, want)
			}
		}
	}
	check("/api/v1/auth/telegram/miniapp", 10)
	check("/api/v1/auth/telegram/init", 5)
}
