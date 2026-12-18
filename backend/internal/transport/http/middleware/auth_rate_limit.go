package middleware

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// PathRateLimit configures rate limiting for a specific path.
type PathRateLimit struct {
	Rate  rate.Limit
	Burst int
	// TTL controls how long a visitor entry is kept after the last request.
	// Slow limits need a longer TTL.
	TTL time.Duration
}

type authVisitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// AuthRateLimitMiddleware applies per-IP, per-path token bucket rate limiting.
// pathLimits maps request paths to their rate limit configuration.
// defaultLimit/defaultBurst apply to paths not listed in pathLimits but
// matched by isAuthRateLimitedPath.
func AuthRateLimitMiddleware(db *redis.Client, defaultLimit rate.Limit, defaultBurst int, pathLimits map[string]PathRateLimit) echo.MiddlewareFunc {
	var (
		mu       sync.Mutex
		visitors = make(map[string]*authVisitor)
	)

	var shared *redis_rate.Limiter
	if db != nil {
		shared = redis_rate.NewLimiter(db)
	}
	const defaultTTL = 10 * time.Minute

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Path()
			if !isAuthRateLimitedPath(path) {
				return next(c)
			}

			ip := c.RealIP()
			key := ip + ":" + path

			// Determine rate config for this path.
			r, b := defaultLimit, defaultBurst
			if pl, ok := pathLimits[path]; ok {
				r, b = pl.Rate, pl.Burst
			}

			var allowed bool
			if shared != nil {
				result, err := shared.Allow(c.Request().Context(), "prodhugs:"+key, redis_rate.Limit{
					Rate: 1, Burst: b, Period: time.Duration(float64(time.Second) / float64(r)),
				})
				if err != nil {
					return echo.NewHTTPError(http.StatusServiceUnavailable, "rate limiter unavailable")
				}
				allowed = result.Allowed > 0
			} else {
				mu.Lock()
				v, ok := visitors[key]
				if !ok {
					v = &authVisitor{
						limiter:  rate.NewLimiter(r, b),
						lastSeen: time.Now(),
					}
					visitors[key] = v
				}
				v.lastSeen = time.Now()

				// Evict stale entries — use per-path TTL for the entry being checked,
				// and the default TTL for others (conservative).
				for k, visitor := range visitors {
					evictTTL := defaultTTL
					if pl, ok := pathLimits[pathFromKey(k)]; ok {
						evictTTL = pl.TTL
					}
					if time.Since(visitor.lastSeen) > evictTTL {
						delete(visitors, k)
					}
				}
				mu.Unlock()

				allowed = v.limiter.Allow()
			}
			if !allowed {
				slog.Warn("rate limit exceeded",
					slog.String("ip", ip),
					slog.String("path", path),
					slog.String("key", key),
				)
				return c.JSON(http.StatusTooManyRequests, map[string]any{
					"code":    "RATE_LIMITED",
					"message": "too many requests, try again later",
				})
			}

			return next(c)
		}
	}
}

// pathFromKey extracts the path portion from a "ip:path" key.
func pathFromKey(key string) string {
	for i := len(key) - 1; i >= 0; i-- {
		if key[i] == ':' && i+1 < len(key) && key[i+1] == '/' {
			return key[i+1:]
		}
	}
	return ""
}

func isAuthRateLimitedPath(path string) bool {
	switch path {
	case "/api/v1/auth/login",
		"/api/v1/auth/telegram/init",
		"/api/v1/auth/telegram/miniapp",
		"/api/v1/auth/telegram/poll",
		"/api/v1/auth/refresh",
		"/api/v1/auth/check-username":
		return true
	default:
		return false
	}
}
