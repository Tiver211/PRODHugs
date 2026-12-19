package logging

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const ClientHeader = "X-Prodhugs-Client"
const socketKey = "logging.socket"

var revision = regexp.MustCompile("^[0-9a-f]{12}$")

// Client hints are untrusted diagnostics, never an identity or authorization signal.
func clientLogger(l *slog.Logger, r *http.Request, hint string) *slog.Logger {
	host, _, _ := strings.Cut(r.Host, ":")
	if strings.EqualFold(host, "old.xn--80ahmbjkfgik8g.xn--p1ai") {
		return l.With("client_type", "classic")
	}
	typ, version, _ := strings.Cut(hint, "/")
	if typ != "web" && typ != "telegram" {
		return l.With("client_type", "unknown")
	}
	if revision.MatchString(version) {
		return l.With("client_type", typ, "client_version", version)
	}
	return l.With("client_type", typ)
}

type socketSummary struct {
	client, reason string
	pongs          int
}

// SocketClosed replaces the HTTP access event after the protocol upgrade.
func SocketClosed(c echo.Context, client, reason string, pongs int) {
	c.Set(socketKey, socketSummary{client, reason, pongs})
}

func (s socketSummary) log(l *slog.Logger, r *http.Request, id string, elapsed time.Duration) {
	clientLogger(l, r, s.client).InfoContext(r.Context(), "websocket closed", "component", "ws", "request_id", id,
		"close_reason", s.reason, "pong_count", s.pongs, "duration_ms", elapsed.Milliseconds())
}
