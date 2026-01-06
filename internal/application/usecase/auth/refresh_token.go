package auth

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
	rediscache "github.com/mini-platform/api/internal/infrastructure/cache/redis"
	"github.com/mini-platform/api/internal/infrastructure/auth"
	"github.com/mini-platform/api/internal/shared/errors"
)

// RefreshTokenUseCase handles token refresh
type RefreshTokenUseCase struct {
	userRepo       repository.UserRepository
	guestRepo      repository.GuestSessionRepository
	jwtService     *auth.JWTService
	tokenBlacklist *rediscache.TokenBlacklist
}

// NewRefreshTokenUseCase creates a new refresh token use case
func NewRefreshTokenUseCase(
	userRepo repository.UserRepository,
	guestRepo repository.GuestSessionRepository,
	jwtService *auth.JWTService,
	tokenBlacklist *rediscache.TokenBlacklist,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		userRepo:       userRepo,
		guestRepo:      guestRepo,
		jwtService:     jwtService,
		tokenBlacklist: tokenBlacklist,
	}
}

// Execute refreshes tokens
func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req dto.RefreshTokenRequest) (*dto.TokenResponse, error) {
	// Validate refresh token
	claims, err := uc.jwtService.ValidateToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if token is a refresh token
	if claims.Type != auth.TokenTypeRefresh {
		return nil, fmt.Errorf("not a refresh token")
	}

	// Check if token is blacklisted
	if uc.tokenBlacklist != nil {
		isBlacklisted, err := uc.tokenBlacklist.IsBlacklisted(ctx, claims.TokenID)
		if err != nil {
			return nil, fmt.Errorf("failed to check token blacklist: %w", err)
		}
		if isBlacklisted {
			return nil, fmt.Errorf("token has been revoked")
		}
	}

	// Verify user/guest still exists
	if claims.IsGuest {
		guestID, err := uc.jwtService.GetGuestIDFromToken(ctx, req.RefreshToken)
		if err != nil || guestID == nil {
			return nil, fmt.Errorf("invalid guest token")
		}

		session, err := uc.guestRepo.FindByID(ctx, *guestID)
		if err == errors.ErrGuestSessionNotFound {
			return nil, fmt.Errorf("guest session expired or not found")
		}
		if err != nil {
			return nil, fmt.Errorf("failed to verify guest session: %w", err)
		}

		if session.IsExpired() {
			_ = uc.guestRepo.Delete(ctx, *guestID)
			return nil, fmt.Errorf("guest session expired")
		}
	} else {
		userID, err := uc.jwtService.GetUserIDFromToken(ctx, req.RefreshToken)
		if err != nil || userID == nil {
			return nil, fmt.Errorf("invalid user token")
		}

		_, err = uc.userRepo.FindByID(ctx, *userID)
		if err == errors.ErrUserNotFound {
			return nil, fmt.Errorf("user not found")
		}
		if err != nil {
			return nil, fmt.Errorf("failed to verify user: %w", err)
		}
	}

	// Blacklist old refresh token
	if uc.tokenBlacklist != nil {
		remaining, err := uc.jwtService.GetRemainingDuration(ctx, req.RefreshToken)
		if err == nil && remaining > 0 {
			_ = uc.tokenBlacklist.Add(ctx, claims.TokenID, remaining)
		}
	}

	// Generate new tokens
	tokenPair, err := uc.jwtService.RefreshTokens(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh tokens: %w", err)
	}

	return &dto.TokenResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}
