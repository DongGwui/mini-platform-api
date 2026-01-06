package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/infrastructure/auth"
)

const defaultGuestSessionDuration = 24 * time.Hour

// GuestLoginUseCase handles guest login
type GuestLoginUseCase struct {
	guestRepo  repository.GuestSessionRepository
	jwtService *auth.JWTService
}

// NewGuestLoginUseCase creates a new guest login use case
func NewGuestLoginUseCase(
	guestRepo repository.GuestSessionRepository,
	jwtService *auth.JWTService,
) *GuestLoginUseCase {
	return &GuestLoginUseCase{
		guestRepo:  guestRepo,
		jwtService: jwtService,
	}
}

// Execute performs guest login
func (uc *GuestLoginUseCase) Execute(ctx context.Context, req dto.GuestLoginRequest) (*dto.GuestLoginResponse, error) {
	// Create guest session
	session, err := entity.NewGuestSession(req.Nickname, defaultGuestSessionDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to create guest session: %w", err)
	}

	// Save session
	if err := uc.guestRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to save guest session: %w", err)
	}

	// Generate tokens
	tokenPair, err := uc.jwtService.GenerateGuestTokenPair(ctx, session.ID, session.TempNickname)
	if err != nil {
		// Attempt to clean up session
		_ = uc.guestRepo.Delete(ctx, session.ID)
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return &dto.GuestLoginResponse{
		GuestID:  session.ID.String(),
		Nickname: session.TempNickname,
		Tokens: dto.TokenResponse{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			TokenType:    tokenPair.TokenType,
			ExpiresIn:    tokenPair.ExpiresIn,
			ExpiresAt:    tokenPair.ExpiresAt,
		},
		ExpiresAt: session.ExpiresAt,
	}, nil
}
