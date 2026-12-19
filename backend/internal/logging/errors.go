// Package logging maps failures to bounded fields safe for structured logs.
package logging

import (
	"context"
	"errors"
	"net"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorKind never includes error text, which may contain URLs, SQL or credentials.
func ErrorKind(err error) string {
	var network net.Error
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.As(err, &pg):
		return "database"
	case errors.As(err, &network):
		if network.Timeout() {
			return "timeout"
		}
		return "network"
	default:
		return "internal"
	}
}
