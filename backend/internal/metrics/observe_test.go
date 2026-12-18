package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-service-template/internal/config"
	"go-service-template/internal/transport/http/authctx"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

func TestObservationRules(t *testing.T) {
	limits := config.ObservationLimits{API: 120, Search: 60, Suggest: 30, Recap: 6, Settings: 10}
	for _, tc := range []struct {
		method, path, rule string
		max                int
	}{
		{"GET", "/api/v2/users/search", "search", 60},
		{"GET", "/api/v1/users/search", "search", 60},
		{"GET", "/api/v2/users/me/recap/2026", "recap", 6},
		{"PUT", "/api/v1/users/me/settings", "settings", 10},
		{"POST", "/api/v1/hugs/:userId", "suggest", 30},
		{"POST", "/api/v1/hugs/:hugId/accept", "api", 120},
	} {
		if rule, max := ruleFor(limits, tc.method, tc.path); rule != tc.rule || max != tc.max {
			t.Errorf("%s: %s %d", tc.path, rule, max)
		}
	}
}

func TestObservationUnavailable(t *testing.T) {
	observations.Reset()
	db := redis.NewClient(&redis.Options{Addr: "127.0.0.1:0"})
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	e.Use(ObserveRequests(t.Context(), db, config.ObservationLimits{API: 1}))
	e.GET("/", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	id := uuid.New()
	req := httptest.NewRequestWithContext(context.WithValue(t.Context(), authctx.UserIDContextKey, id), "GET", "/", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != "ok" {
		t.Fatal("observer changed the response")
	}
	srv := Register("", nil)
	until := time.Now().Add(time.Second)
	for {
		out := httptest.NewRecorder()
		srv.Handler.ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
		body := out.Body.String()
		if strings.Contains(body, id.String()) {
			t.Fatal("account ID in metrics")
		}
		if strings.Contains(body, `prodhugs_shadow_requests_total{result="dropped",rule="api"} 1`) {
			break
		}
		if time.Now().After(until) {
			t.Fatal("missing dropped observation")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
