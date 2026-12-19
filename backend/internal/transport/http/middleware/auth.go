package middleware

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"go-service-template/internal/jwt"
	"go-service-template/internal/transport/http/authctx"
	"strings"

	"github.com/getkin/kin-openapi/openapi3filter"
)

// UserIDContextKey is re-exported from authctx for backward compatibility
// with existing callers (v1 handlers). New code should import authctx
// directly to avoid pulling in the full middleware package.
const (
	UserIDContextKey   = authctx.UserIDContextKey
	UserRoleContextKey = authctx.UserRoleContextKey
)

func NewAuthenticator(jwtManager *jwt.Manager) openapi3filter.AuthenticationFunc {
	return func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != "BearerAuth" {
			return fmt.Errorf("unsupported security scheme: %s", input.SecuritySchemeName)
		}

		authHeader := input.RequestValidationInput.Request.Header.Get("Authorization")
		if authHeader == "" {
			return fmt.Errorf("missing Authorization header")
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			return fmt.Errorf("invalid Authorization header format")
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		userID, userRole, tokenType, session, _, err := jwtManager.ParseToken(tokenString)
		if err != nil {
			return fmt.Errorf("invalid token: %w", err)
		}

		if tokenType != "access" {
			return fmt.Errorf("invalid token type: expected access token")
		}

		sid, parseErr := uuid.Parse(session)
		if jwtManager.SessionActive != nil {
			if parseErr != nil {
				return fmt.Errorf("invalid session token")
			}
			active, err := jwtManager.SessionActive(input.RequestValidationInput.Request.Context(), userID, sid)
			if err != nil {
				return fmt.Errorf("session lookup unavailable")
			}
			if !active {
				return fmt.Errorf("session token revoked")
			}
		}
		requiredScopes := input.Scopes

		if len(requiredScopes) > 0 {
			hasAccess := false
			for _, scope := range requiredScopes {
				if scope == userRole {
					hasAccess = true
					break
				}
			}
			if !hasAccess {
				return fmt.Errorf("insufficient permissions: required scopes %v, but user role is %s", requiredScopes, userRole)
			}
		}

		req := input.RequestValidationInput.Request
		ctxWithUser := context.WithValue(req.Context(), authctx.UserIDContextKey, userID)
		ctxWithUser = context.WithValue(ctxWithUser, authctx.UserRoleContextKey, userRole)

		*req = *req.WithContext(context.WithValue(ctxWithUser, authctx.SessionKey, sid))

		return nil
	}
}

// Keep coarse device labels only. Raw user agents never enter session storage.
func deviceLabel(ua string) string {
	os := ""
	switch {
	case strings.Contains(ua, "iPhone"):
		os = "iPhone"
	case strings.Contains(ua, "iPad"):
		os = "iPad"
	case strings.Contains(ua, "Android"):
		os = "Android"
	case strings.Contains(ua, "Windows"):
		os = "Windows"
	case strings.Contains(ua, "Macintosh"):
		os = "macOS"
	case strings.Contains(ua, "Linux"):
		os = "Linux"
	}
	browser := ""
	switch {
	case strings.Contains(ua, "Edg/"):
		browser = "Edge"
	case strings.Contains(ua, "Firefox/") || strings.Contains(ua, "FxiOS/"):
		browser = "Firefox"
	case strings.Contains(ua, "Chrome/") || strings.Contains(ua, "CriOS/"):
		browser = "Chrome"
	case strings.Contains(ua, "Safari/"):
		browser = "Safari"
	}
	if browser == "" {
		return os
	}
	if os == "" {
		return browser
	}
	return browser + " · " + os
}
