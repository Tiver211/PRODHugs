package metrics

import (
	"context"
	"strconv"
	"time"

	"go-service-template/internal/config"
	"go-service-template/internal/transport/http/authctx"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

var observations = prometheus.NewCounterVec(prometheus.CounterOpts{
	Name: "prodhugs_shadow_requests_total",
	Help: "Authenticated requests per rule. Over-limit requests are still served. Dropped samples were not classified.",
}, []string{"rule", "result"})
var connections = prometheus.NewGauge(prometheus.GaugeOpts{Name: "prodhugs_ws_connections", Help: "Authenticated WebSocket connections on this replica."})
var aboveWS = prometheus.NewGauge(prometheus.GaugeOpts{Name: "prodhugs_shadow_ws_users_over_limit", Help: "Accounts above the connection threshold in the latest shared presence snapshot. Use max across replicas."})

func SetConnections(n int) { connections.Set(float64(n)) }
func SetAboveWS(n int)     { aboveWS.Set(float64(n)) }

type sample struct {
	id     uuid.UUID
	minute int64
	rule   string
	limit  int
}

// Use one expiring hash per rule and UTC minute. Both replicas use the same
// key. No account IDs or request parameters are exported to Prometheus.
const increment = `
local n = redis.call('HINCRBY',KEYS[1],ARGV[1],1)
if n == 1 then redis.call('EXPIRE',KEYS[1],120) end
return n`

func ruleFor(l config.ObservationLimits, method, path string) (string, int) {
	switch method + " " + path {
	case "GET /api/v1/users/search", "GET /api/v2/users/search":
		return "search", l.Search
	case "POST /api/v1/hugs/:userId":
		return "suggest", l.Suggest
	case "GET /api/v2/users/me/recap/2026":
		return "recap", l.Recap
	case "PUT /api/v1/users/me/settings":
		return "settings", l.Settings
	default:
		return "api", l.API
	}
}

func ObserveRequests(ctx context.Context, db *redis.Client, limits config.ObservationLimits) echo.MiddlewareFunc {
	queue := make(chan sample, 512)
	for rule, limit := range map[string]int{"api": limits.API, "search": limits.Search, "suggest": limits.Suggest, "recap": limits.Recap, "settings": limits.Settings} {
		if limit > 0 {
			for _, result := range []string{"within", "over", "dropped"} {
				observations.WithLabelValues(rule, result)
			}
		}
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case s := <-queue:
				record(ctx, db, s)
			}
		}
	}()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if id, ok := c.Request().Context().Value(authctx.UserIDContextKey).(uuid.UUID); ok {
				rule, limit := ruleFor(limits, c.Request().Method, c.Path())
				if limit > 0 {
					select {
					case queue <- sample{id, time.Now().Unix() / 60, rule, limit}:
					default:
						observations.WithLabelValues(rule, "dropped").Inc()
					}
				}
			}
			return next(c)
		}
	}
}

func record(ctx context.Context, db *redis.Client, s sample) {
	key := "prodhugs:shadow:v1:" + s.rule + ":" + strconv.FormatInt(s.minute, 10)
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	n, err := db.Eval(ctx, increment, []string{key}, s.id[:]).Int64()
	result := "within"
	if err != nil {
		result = "dropped"
	} else if n > int64(s.limit) {
		result = "over"
	}
	observations.WithLabelValues(s.rule, result).Inc()
}
