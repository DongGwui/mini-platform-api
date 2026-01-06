package auth

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
	rediscache "github.com/mini-platform/api/internal/infrastructure/cache/redis"
	"github.com/mini-platform/api/internal/infrastructure/auth"
)

// LogoutUseCase handles user logout
type LogoutUseCase struct {
	guestRepo      repository.GuestSessionRepository
	jwtService     *auth.JWTService
	sessionCache   *rediscache.RedisSessionCache
	tokenBlacklist *rediscache.TokenBlacklist
}

// NewLogoutUseCase creates a new logout use case
func NewLogoutUseCase(
	guestRepo repository.GuestSessionRepository,
	jwtService *auth.JWTService,
	sessionCache *rediscache.RedisSessionCache,
	tokenBlacklist *rediscache.TokenBlacklist,
) *LogoutUseCase {
	return &LogoutUseCase{
		guestRepo:      guestRepo,
		jwtService:     jwtService,
		sessionCache:   sessionCache,
		tokenBlacklist: tokenBlacklist,
	}
}

// Execute performs logout
func (uc *LogoutUseCase) Execute(ctx context.Context, req dto.LogoutRequest) error {
	// Blacklist access token if provided
	if req.AccessToken != "" {
		if err := uc.blacklistToken(ctx, req.AccessToken); err != nil {
			// Log error but continue
		}
	}

	// Blacklist refresh token if provided
	if req.RefreshToken != "" {
		claims, err := uc.jwtService.ValidateToken(ctx, req.RefreshToken)
		if err == nil {
			// If guest user, delete guest session
			if claims.IsGuest {
				guestID, err := uc.jwtService.GetGuestIDFromToken(ctx, req.RefreshToken)
				if err == nil && guestID != nil {
					_ = uc.guestRepo.Delete(ctx, *guestID)
				}
			}

			// Blacklist refresh token
			_ = uc.blacklistToken(ctx, req.RefreshToken)

			// If logout all sessions, delete all user sessions from cache
			if req.LogoutAll && !claims.IsGuest && uc.sessionCache != nil {
				userID, err := uc.jwtService.GetUserIDFromToken(ctx, req.RefreshToken)
				if err == nil && userID != nil {
					_ = uc.sessionCache.DeleteAllUserSessions(ctx, *userID)
				}
			}
		}
	}

	return nil
}

func (uc *LogoutUseCase) blacklistToken(ctx context.Context, tokenString string) error {
	if uc.tokenBlacklist == nil {
		return nil
	}

	claims, err := uc.jwtService.ValidateToken(ctx, tokenString)
	if err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	remaining, err := uc.jwtService.GetRemainingDuration(ctx, tokenString)
	if err != nil || remaining <= 0 {
		return nil // Token already expired
	}

	return uc.tokenBlacklist.Add(ctx, claims.TokenID, remaining)
}
