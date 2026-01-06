package auth

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/infrastructure/auth"
	"github.com/mini-platform/api/internal/shared/errors"
)

// OAuthLoginUseCase handles OAuth login
type OAuthLoginUseCase struct {
	userRepo     repository.UserRepository
	oauthService *auth.OAuthService
	jwtService   *auth.JWTService
}

// NewOAuthLoginUseCase creates a new OAuth login use case
func NewOAuthLoginUseCase(
	userRepo repository.UserRepository,
	oauthService *auth.OAuthService,
	jwtService *auth.JWTService,
) *OAuthLoginUseCase {
	return &OAuthLoginUseCase{
		userRepo:     userRepo,
		oauthService: oauthService,
		jwtService:   jwtService,
	}
}

// Execute performs OAuth login
func (uc *OAuthLoginUseCase) Execute(ctx context.Context, req dto.OAuthLoginRequest) (*dto.OAuthLoginResponse, error) {
	// Validate provider is supported
	if !uc.oauthService.IsProviderSupported(req.Provider) {
		return nil, fmt.Errorf("unsupported OAuth provider: %s", req.Provider)
	}

	// Exchange code for user info
	userInfo, err := uc.oauthService.ExchangeCode(ctx, req.Provider, req.Code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange OAuth code: %w", err)
	}

	// Try to find existing user by OAuth account
	user, err := uc.userRepo.FindByOAuth(ctx, userInfo.Provider, userInfo.ProviderID)

	isNewUser := false
	if err == errors.ErrUserNotFound {
		// Create new user
		user, err = uc.createNewUser(ctx, userInfo)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
		isNewUser = true
	} else if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Update last login
	if err := uc.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		// Log error but don't fail
	}

	// Generate tokens
	tokenPair, err := uc.jwtService.GenerateTokenPair(ctx, user.ID, user.Nickname)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return &dto.OAuthLoginResponse{
		User: dto.UserResponseFromEntity(user),
		Tokens: dto.TokenResponse{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			TokenType:    tokenPair.TokenType,
			ExpiresIn:    tokenPair.ExpiresIn,
			ExpiresAt:    tokenPair.ExpiresAt,
		},
		IsNewUser: isNewUser,
	}, nil
}

func (uc *OAuthLoginUseCase) createNewUser(ctx context.Context, userInfo *auth.OAuthUserInfo) (*entity.User, error) {
	// Create user with OAuth profile info
	user, err := entity.NewUser(userInfo.Name)
	if err != nil {
		return nil, err
	}

	// Set profile image if available
	if userInfo.ProfileImage != "" {
		user.ProfileImage = &userInfo.ProfileImage
	}

	// Save user
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Create OAuth account
	var email *string
	if userInfo.Email != "" {
		email = &userInfo.Email
	}
	oauthAccount := entity.NewOAuthAccount(
		user.ID,
		userInfo.Provider,
		userInfo.ProviderID,
		email,
	)

	if err := uc.userRepo.AddOAuthAccount(ctx, oauthAccount); err != nil {
		// Attempt to clean up user
		_ = uc.userRepo.Delete(ctx, user.ID)
		return nil, err
	}

	user.OAuthAccounts = append(user.OAuthAccounts, *oauthAccount)
	return user, nil
}

// GetOAuthURLUseCase handles getting OAuth authorization URL
type GetOAuthURLUseCase struct {
	oauthService   *auth.OAuthService
	stateGenerator *auth.StateGenerator
}

// NewGetOAuthURLUseCase creates a new get OAuth URL use case
func NewGetOAuthURLUseCase(
	oauthService *auth.OAuthService,
	stateGenerator *auth.StateGenerator,
) *GetOAuthURLUseCase {
	return &GetOAuthURLUseCase{
		oauthService:   oauthService,
		stateGenerator: stateGenerator,
	}
}

// Execute gets OAuth authorization URL
func (uc *GetOAuthURLUseCase) Execute(ctx context.Context, req dto.OAuthURLRequest) (*dto.OAuthURLResponse, error) {
	if !uc.oauthService.IsProviderSupported(req.Provider) {
		return nil, fmt.Errorf("unsupported OAuth provider: %s", req.Provider)
	}

	state, err := uc.stateGenerator.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate state: %w", err)
	}

	url, err := uc.oauthService.GetAuthURL(req.Provider, state)
	if err != nil {
		return nil, err
	}

	return &dto.OAuthURLResponse{
		URL:   url,
		State: state,
	}, nil
}
