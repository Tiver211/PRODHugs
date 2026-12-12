package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-service-template/internal/config"
	"go-service-template/internal/metrics"

	"github.com/labstack/echo/v4"
)

func TestMetricsRecordReturnedErrors(t *testing.T) {
	a := App{cfg: &config.Config{}, l: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if err := a.initEcho(); err != nil {
		t.Fatal(err)
	}
	a.e.GET("/test-failure", func(echo.Context) error {
		return echo.NewHTTPError(http.StatusServiceUnavailable)
	})
	res := httptest.NewRecorder()
	a.e.ServeHTTP(res, httptest.NewRequest("GET", "/test-failure", nil))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status %d", res.Code)
	}
	out := httptest.NewRecorder()
	metrics.Register("", nil).Handler.ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
	if !strings.Contains(out.Body.String(), `http_requests_total{method="GET",path="/test-failure",status="503"}`) {
		t.Fatal("returned 503 missing from HTTP metrics")
	}
}
