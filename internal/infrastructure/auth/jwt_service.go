package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mini-platform/api/internal/domain/value"
)

const (
	// Token types
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"

	// Default durations
	DefaultAccessTokenDuration  = 15 * time.Minute
	DefaultRefreshTokenDuration = 7 * 24 * time.Hour
	DefaultGuestTokenDuration   = 24 * time.Hour
)

// Claims represents JWT claims
type Claims struct {
	jwt.RegisteredClaims
	UserID   string `json:"user_id,omitempty"`
	GuestID  string `json:"guest_id,omitempty"`
	IsGuest  bool   `json:"is_guest"`
	Nickname string `json:"nickname"`
	TokenID  string `json:"jti"`
	Type     string `json:"type"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey            string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
	Issuer               string
}

// JWTService handles JWT token operations
type JWTService struct {
	config JWTConfig
}

// NewJWTService creates a new JWT service
func NewJWTService(config JWTConfig) *JWTService {
	if config.AccessTokenDuration == 0 {
		config.AccessTokenDuration = DefaultAccessTokenDuration
	}
	if config.RefreshTokenDuration == 0 {
		config.RefreshTokenDuration = DefaultRefreshTokenDuration
	}
	if config.Issuer == "" {
		config.Issuer = "mini-platform"
	}

	return &JWTService{config: config}
}

// TokenPair represents an access and refresh token pair
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// GenerateTokenPair generates both access and refresh tokens for a user
func (s *JWTService) GenerateTokenPair(ctx context.Context, userID value.UserID, nickname string) (*TokenPair, error) {
	accessToken, accessExp, err := s.generateToken(userID.String(), "", nickname, false, TokenTypeAccess, s.config.AccessTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, _, err := s.generateToken(userID.String(), "", nickname, false, TokenTypeRefresh, s.config.RefreshTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.config.AccessTokenDuration.Seconds()),
		ExpiresAt:    accessExp,
	}, nil
}

// GenerateGuestTokenPair generates tokens for a guest session
func (s *JWTService) GenerateGuestTokenPair(ctx context.Context, guestID value.GuestSessionID, nickname string) (*TokenPair, error) {
	duration := DefaultGuestTokenDuration

	accessToken, accessExp, err := s.generateToken("", guestID.String(), nickname, true, TokenTypeAccess, duration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate guest access token: %w", err)
	}

	refreshToken, _, err := s.generateToken("", guestID.String(), nickname, true, TokenTypeRefresh, duration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate guest refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(duration.Seconds()),
		ExpiresAt:    accessExp,
	}, nil
}

// ValidateToken validates a token and returns the claims
func (s *JWTService) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// RefreshTokens generates new token pair from a valid refresh token
func (s *JWTService) RefreshTokens(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := s.ValidateToken(ctx, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if claims.Type != TokenTypeRefresh {
		return nil, fmt.Errorf("not a refresh token")
	}

	if claims.IsGuest {
		guestID, err := value.ParseGuestSessionID(claims.GuestID)
		if err != nil {
			return nil, fmt.Errorf("invalid guest ID in token: %w", err)
		}
		return s.GenerateGuestTokenPair(ctx, guestID, claims.Nickname)
	}

	userID, err := value.ParseUserID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID in token: %w", err)
	}
	return s.GenerateTokenPair(ctx, userID, claims.Nickname)
}

// GetTokenID extracts the token ID from a token
func (s *JWTService) GetTokenID(ctx context.Context, tokenString string) (string, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return "", err
	}
	return claims.TokenID, nil
}

// GetUserIDFromToken extracts the user ID from a token
func (s *JWTService) GetUserIDFromToken(ctx context.Context, tokenString string) (*value.UserID, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if claims.IsGuest {
		return nil, nil
	}

	userID, err := value.ParseUserID(claims.UserID)
	if err != nil {
		return nil, err
	}

	return &userID, nil
}

// GetGuestIDFromToken extracts the guest ID from a token
func (s *JWTService) GetGuestIDFromToken(ctx context.Context, tokenString string) (*value.GuestSessionID, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if !claims.IsGuest {
		return nil, nil
	}

	guestID, err := value.ParseGuestSessionID(claims.GuestID)
	if err != nil {
		return nil, err
	}

	return &guestID, nil
}

// IsAccessToken checks if the token is an access token
func (s *JWTService) IsAccessToken(ctx context.Context, tokenString string) (bool, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return false, err
	}
	return claims.Type == TokenTypeAccess, nil
}

// IsRefreshToken checks if the token is a refresh token
func (s *JWTService) IsRefreshToken(ctx context.Context, tokenString string) (bool, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return false, err
	}
	return claims.Type == TokenTypeRefresh, nil
}

// GetRemainingDuration returns the remaining duration until token expiration
func (s *JWTService) GetRemainingDuration(ctx context.Context, tokenString string) (time.Duration, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return 0, err
	}

	if claims.ExpiresAt == nil {
		return 0, fmt.Errorf("token has no expiration")
	}

	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining < 0 {
		return 0, nil
	}

	return remaining, nil
}

// Internal methods

func (s *JWTService) generateToken(userID, guestID, nickname string, isGuest bool, tokenType string, duration time.Duration) (string, time.Time, error) {
	tokenID, err := generateTokenID()
	if err != nil {
		return "", time.Time{}, err
	}

	now := time.Now()
	expiresAt := now.Add(duration)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			NotBefore: jwt.NewNumericDate(now),
		},
		UserID:   userID,
		GuestID:  guestID,
		IsGuest:  isGuest,
		Nickname: nickname,
		TokenID:  tokenID,
		Type:     tokenType,
	}

	if isGuest {
		claims.Subject = guestID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.SecretKey))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

func generateTokenID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
