package logging

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const (
	operationKey = "logging.operation"
	kindKey      = "logging.kind"
)

// OperationFailure attaches a generated operation ID and a safe category to the
// single access record, before strict handlers replace the underlying error.
func OperationFailure(c echo.Context, operation string, err error) {
	c.Set(operationKey, operation)
	c.Set(kindKey, ErrorKind(err))
}

func Recover() echo.MiddlewareFunc {
	return middleware.RecoverWithConfig(middleware.RecoverConfig{
		DisablePrintStack: true,
		LogErrorFunc: func(c echo.Context, err error, _ []byte) error {
			c.Set(kindKey, "panic")
			return err
		},
	})
}

// Finalize errors inside the metrics middleware so it sees the committed status.
func Finalize(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		if err != nil {
			c.Error(err)
			if _, httpError := err.(*echo.HTTPError); c.Get(kindKey) == nil && (!httpError || c.Response().Status < 400) {
				c.Set(kindKey, ErrorKind(err))
			}
		}
		return nil
	}
}

func Access(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			// Never trust a client-provided ID, even if it looks like a UUID.
			id := uuid.NewString()
			c.Response().Header().Set(echo.HeaderXRequestID, id)
			route := c.Path()
			if route == "" {
				route = "unknown"
			}
			err := next(c)
			if err != nil {
				c.Error(err)
			}
			if summary, ok := c.Get(socketKey).(socketSummary); ok && c.Get(kindKey) == nil {
				summary.log(logger, c.Request(), id, time.Since(start))
				return nil
			}
			kind, _ := c.Get(kindKey).(string)
			operation, _ := c.Get(operationKey).(string)
			logRequest(logger, c.Request(), route, id, c.Response().Status, time.Since(start), kind, operation)
			return nil
		}
	}
}

// WorkerHealth wraps the worker's standalone readiness handler.
func WorkerHealth(logger *slog.Logger, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := uuid.NewString()
		w.Header().Set(echo.HeaderXRequestID, id)
		response := &healthResponse{ResponseWriter: w}
		next(response, r)
		logRequest(logger, r, "/readyz", id, response.status, time.Since(start), "", "")
	}
}

type healthResponse struct {
	http.ResponseWriter
	status int
}

func (w *healthResponse) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func logRequest(logger *slog.Logger, r *http.Request, route, id string, status int, elapsed time.Duration, kind, operation string) {
	if kind == "" && status >= 200 && status < 300 && (route == "/readyz" || route == "/api/v1/ping") {
		return
	}
	method := r.Method
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions, http.MethodTrace, http.MethodConnect:
	default:
		method = "OTHER"
	}
	level, msg := slog.LevelInfo, "REQUEST"
	if status >= 400 || kind != "" {
		level, msg = slog.LevelWarn, "REQUEST_ERROR"
		if status >= 500 || status < 400 || kind == "panic" {
			level = slog.LevelError
		}
		if kind == "" {
			kind = statusKind(status)
		}
	}
	attrs := []slog.Attr{
		slog.String("component", "http"), slog.String("request_id", id),
		slog.String("method", method), slog.String("route", route), slog.String("uri", route),
		slog.Int("status", status), slog.String("latency", elapsed.String()), slog.Float64("latency_ms", float64(elapsed)/float64(time.Millisecond)),
	}
	if operation != "" {
		attrs = append(attrs, slog.String("operation_id", operation))
	}
	if kind != "" {
		attrs = append(attrs, slog.String("error_kind", kind))
	}
	if route != "/readyz" && route != "/api/v1/ping" {
		logger = clientLogger(logger, r, r.Header.Get(ClientHeader))
	}
	logger.LogAttrs(r.Context(), level, msg, attrs...)
}

func statusKind(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusServiceUnavailable:
		return "unavailable"
	}
	if status >= 500 {
		return "internal"
	}
	return "client_error"
}
