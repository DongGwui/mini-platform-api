package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/mini-platform/api/internal/infrastructure/auth"
	"github.com/mini-platform/api/internal/interface/http/response"
)

type contextKey string

const (
	UserIDKey   contextKey = "userID"
	ClaimsKey   contextKey = "claims"
	IsGuestKey  contextKey = "isGuest"
	NicknameKey contextKey = "nickname"
)

// AuthMiddleware handles JWT authentication
type AuthMiddleware struct {
	jwtService *auth.JWTService
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(jwtService *auth.JWTService) *AuthMiddleware {
	return &AuthMiddleware{
		jwtService: jwtService,
	}
}

// Authenticate validates the JWT token and sets user context
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			response.Unauthorized(w, "missing authorization token")
			return
		}

		claims, err := m.jwtService.ValidateToken(r.Context(), token)
		if err != nil {
			response.Unauthorized(w, "invalid or expired token")
			return
		}

		// Add claims to context
		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, ClaimsKey, claims)
		ctx = context.WithValue(ctx, IsGuestKey, claims.IsGuest)
		ctx = context.WithValue(ctx, NicknameKey, claims.Nickname)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth validates token if present but doesn't require it
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}

		claims, err := m.jwtService.ValidateToken(r.Context(), token)
		if err != nil {
			// Token is invalid but auth is optional, so continue without user context
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, ClaimsKey, claims)
		ctx = context.WithValue(ctx, IsGuestKey, claims.IsGuest)
		ctx = context.WithValue(ctx, NicknameKey, claims.Nickname)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// extractToken extracts the JWT token from the Authorization header
func extractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}

	return parts[1]
}

// GetUserID extracts user ID from context
func GetUserID(ctx context.Context) string {
	if v := ctx.Value(UserIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetClaims extracts claims from context
func GetClaims(ctx context.Context) *auth.Claims {
	if v := ctx.Value(ClaimsKey); v != nil {
		return v.(*auth.Claims)
	}
	return nil
}

// IsGuest checks if the current user is a guest
func IsGuest(ctx context.Context) bool {
	if v := ctx.Value(IsGuestKey); v != nil {
		return v.(bool)
	}
	return false
}

// GetNickname extracts nickname from context
func GetNickname(ctx context.Context) string {
	if v := ctx.Value(NicknameKey); v != nil {
		return v.(string)
	}
	return ""
}
