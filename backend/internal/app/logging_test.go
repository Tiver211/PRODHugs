package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-service-template/internal/config"
	"go-service-template/internal/logging"
	"go-service-template/internal/transport/http/middleware"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func TestHTTPLogs(t *testing.T) {
	t.Setenv("AUTH_RATE_LIMIT_DISABLED", "false")
	var buf bytes.Buffer
	a := App{cfg: &config.Config{}, l: slog.New(slog.NewJSONHandler(&buf, nil))}
	if err := a.initEcho(); err != nil {
		t.Fatal(err)
	}
	a.e.Logger.SetOutput(&buf)
	old := slog.Default()
	slog.SetDefault(a.l)
	t.Cleanup(func() { slog.SetDefault(old) })
	a.e.GET("/people/:id", func(c echo.Context) error { return c.NoContent(204) })
	a.e.GET("/denied", func(c echo.Context) error { return c.JSON(401, "PRIVATE") })
	const limited = "/api/v1/auth/telegram/init"
	a.e.GET(limited, func(c echo.Context) error { return c.NoContent(200) })
	for range 5 {
		req := httptest.NewRequest("GET", limited, nil)
		req.RemoteAddr = "192.0.2.111:5555"
		a.e.ServeHTTP(httptest.NewRecorder(), req)
	}
	a.e.GET("/panic", func(c echo.Context) error { panic("PRIVATE") })
	a.e.GET("/failed", func(c echo.Context) error {
		_, err := middleware.StrictErrorMiddleware(func(echo.Context, any) (any, error) {
			return nil, fmt.Errorf("PRIVATE: %w", context.DeadlineExceeded)
		}, "testOperation")(c, nil)
		return err
	})
	a.e.GET("/readyz", func(c echo.Context) error { return c.NoContent(503) })
	a.e.GET("/api/v1/ping", func(c echo.Context) error { return c.NoContent(200) })
	seen := map[string]bool{}
	for _, tc := range []struct {
		path, route string
		status      int
		level, kind string
	}{
		{"/people/PRIVATE", "/people/:id", 204, "INFO", ""},
		{"/PRIVATE", "unknown", 404, "WARN", "not_found"},
		{"/denied", "/denied", 401, "WARN", "unauthorized"},
		{limited, limited, 429, "WARN", "rate_limited"},
		{"/failed", "/failed", 500, "ERROR", "timeout"},
		{"/panic", "/panic", 500, "ERROR", "panic"},
		{"/readyz", "/readyz", 503, "ERROR", "unavailable"},
		{"/api/v1/ping", "/api/v1/ping", 200, "", ""},
	} {
		t.Run(tc.route, func(t *testing.T) {
			buf.Reset()
			req := httptest.NewRequest("GET", tc.path+"?token=PRIVATE", strings.NewReader("initData=PRIVATE"))
			req.Header.Set("Authorization", "Bearer PRIVATE")
			req.Header.Set("Cookie", "session=PRIVATE")
			req.RemoteAddr = "192.0.2.111:5555"
			clientID := uuid.NewString()
			req.Header.Set(echo.HeaderXRequestID, clientID)
			res := httptest.NewRecorder()
			a.e.ServeHTTP(res, req)
			id := res.Result().Header.Get(echo.HeaderXRequestID)
			if uuid.Validate(id) != nil || id == clientID || seen[id] || res.Code != tc.status {
				t.Fatalf("id=%q status=%d", id, res.Code)
			}
			seen[id] = true
			if tc.level == "" {
				if buf.Len() != 0 {
					t.Fatal(buf.String())
				}
				return
			}
			for _, marker := range []string{"PRIVATE", "192.0.2.111", clientID, "?token"} {
				if strings.Contains(buf.String(), marker) {
					t.Fatalf("leaked %q in %s", marker, buf.String())
				}
			}
			var entry map[string]any
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("expected one event, got %s", buf.String())
			}
			kind, _ := entry["error_kind"].(string)
			_, numeric := entry["latency_ms"].(float64)
			if !numeric || entry["request_id"] != id || entry["method"] != "GET" ||
				entry["component"] != "http" || entry["uri"] != tc.route || entry["route"] != tc.route ||
				entry["status"] != float64(tc.status) || entry["level"] != tc.level || kind != tc.kind {
				t.Fatal(buf.String())
			}
			if tc.path == "/failed" && entry["operation_id"] != "testOperation" {
				t.Fatal(buf.String())
			}
		})
	}
}

func TestWorkerLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	a := App{workerStatus: &WorkerStatus{}}
	job := periodicJob{name: "test", run: func(context.Context) error { return errors.New("PRIVATE") }}
	failed := a.runJob(t.Context(), logger, job, false)
	job.run = func(context.Context) error { return nil }
	failed = a.runJob(t.Context(), logger, job, failed)
	a.runJob(t.Context(), logger, job, failed)
	if strings.Contains(buf.String(), "PRIVATE") || strings.Count(buf.String(), "\n") != 2 || !strings.Contains(buf.String(), "worker job recovered") {
		t.Fatal(buf.String())
	}
	buf.Reset()
	for _, code := range []int{200, 503} {
		res := httptest.NewRecorder()
		logging.WorkerHealth(logger, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) })(res, httptest.NewRequest("GET", "/PRIVATE", nil))
		if res.Code != code || (code == 200 && buf.Len() != 0) {
			t.Fatal(buf.String())
		}
	}
	var entry map[string]any
	if json.Unmarshal(buf.Bytes(), &entry) != nil ||
		entry["status"] != float64(503) || strings.Contains(buf.String(), "PRIVATE") {
		t.Fatal(buf.String())
	}
}
