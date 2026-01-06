package auth

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mini-platform/api/internal/domain/value"
)

func TestJWTService_GenerateTokenPair(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey:            "test-secret-key-32-bytes-long!!!!",
		AccessTokenDuration:  15 * time.Minute,
		RefreshTokenDuration: 7 * 24 * time.Hour,
		Issuer:               "test-issuer",
	})

	userID := value.NewUserID()
	nickname := "TestUser"

	t.Run("generates valid token pair for user", func(t *testing.T) {
		ctx := context.Background()
		pair, err := service.GenerateTokenPair(ctx, userID, nickname)

		require.NoError(t, err)
		assert.NotEmpty(t, pair.AccessToken)
		assert.NotEmpty(t, pair.RefreshToken)
		assert.Equal(t, "Bearer", pair.TokenType)
		assert.Equal(t, int64(900), pair.ExpiresIn) // 15 minutes
	})

	t.Run("access token is valid", func(t *testing.T) {
		ctx := context.Background()
		pair, err := service.GenerateTokenPair(ctx, userID, nickname)
		require.NoError(t, err)

		claims, err := service.ValidateToken(ctx, pair.AccessToken)
		require.NoError(t, err)

		assert.Equal(t, userID.String(), claims.UserID)
		assert.Equal(t, nickname, claims.Nickname)
		assert.False(t, claims.IsGuest)
		assert.Equal(t, TokenTypeAccess, claims.Type)
	})

	t.Run("refresh token is valid", func(t *testing.T) {
		ctx := context.Background()
		pair, err := service.GenerateTokenPair(ctx, userID, nickname)
		require.NoError(t, err)

		claims, err := service.ValidateToken(ctx, pair.RefreshToken)
		require.NoError(t, err)

		assert.Equal(t, userID.String(), claims.UserID)
		assert.Equal(t, TokenTypeRefresh, claims.Type)
	})
}

func TestJWTService_GenerateGuestTokenPair(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	guestID := value.NewGuestSessionID()
	nickname := "Guest123"

	t.Run("generates valid token pair for guest", func(t *testing.T) {
		ctx := context.Background()
		pair, err := service.GenerateGuestTokenPair(ctx, guestID, nickname)

		require.NoError(t, err)
		assert.NotEmpty(t, pair.AccessToken)
		assert.NotEmpty(t, pair.RefreshToken)
	})

	t.Run("guest token has correct claims", func(t *testing.T) {
		ctx := context.Background()
		pair, err := service.GenerateGuestTokenPair(ctx, guestID, nickname)
		require.NoError(t, err)

		claims, err := service.ValidateToken(ctx, pair.AccessToken)
		require.NoError(t, err)

		assert.Empty(t, claims.UserID)
		assert.Equal(t, guestID.String(), claims.GuestID)
		assert.True(t, claims.IsGuest)
		assert.Equal(t, nickname, claims.Nickname)
	})
}

func TestJWTService_ValidateToken(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	t.Run("rejects invalid token", func(t *testing.T) {
		ctx := context.Background()
		_, err := service.ValidateToken(ctx, "invalid-token")
		assert.Error(t, err)
	})

	t.Run("rejects token with wrong secret", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		// Create a service with different secret
		otherService := NewJWTService(JWTConfig{
			SecretKey: "different-secret-key-32-bytes!!!!!",
		})

		_, err = otherService.ValidateToken(ctx, pair.AccessToken)
		assert.Error(t, err)
	})

	t.Run("rejects expired token", func(t *testing.T) {
		shortLivedService := NewJWTService(JWTConfig{
			SecretKey:           "test-secret-key-32-bytes-long!!!!",
			AccessTokenDuration: -1 * time.Hour, // Already expired
		})

		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := shortLivedService.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		_, err = shortLivedService.ValidateToken(ctx, pair.AccessToken)
		assert.Error(t, err)
	})
}

func TestJWTService_RefreshTokens(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	t.Run("refreshes user tokens successfully", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()
		nickname := "TestUser"

		originalPair, err := service.GenerateTokenPair(ctx, userID, nickname)
		require.NoError(t, err)

		newPair, err := service.RefreshTokens(ctx, originalPair.RefreshToken)
		require.NoError(t, err)

		assert.NotEqual(t, originalPair.AccessToken, newPair.AccessToken)
		assert.NotEqual(t, originalPair.RefreshToken, newPair.RefreshToken)

		// Verify new tokens are valid
		claims, err := service.ValidateToken(ctx, newPair.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, userID.String(), claims.UserID)
	})

	t.Run("refreshes guest tokens successfully", func(t *testing.T) {
		ctx := context.Background()
		guestID := value.NewGuestSessionID()
		nickname := "Guest123"

		originalPair, err := service.GenerateGuestTokenPair(ctx, guestID, nickname)
		require.NoError(t, err)

		newPair, err := service.RefreshTokens(ctx, originalPair.RefreshToken)
		require.NoError(t, err)

		claims, err := service.ValidateToken(ctx, newPair.AccessToken)
		require.NoError(t, err)
		assert.True(t, claims.IsGuest)
	})

	t.Run("fails with access token instead of refresh token", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		_, err = service.RefreshTokens(ctx, pair.AccessToken)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a refresh token")
	})
}

func TestJWTService_GetUserIDFromToken(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	t.Run("extracts user ID from user token", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		extractedID, err := service.GetUserIDFromToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		require.NotNil(t, extractedID)
		assert.Equal(t, userID, *extractedID)
	})

	t.Run("returns nil for guest token", func(t *testing.T) {
		ctx := context.Background()
		guestID := value.NewGuestSessionID()

		pair, err := service.GenerateGuestTokenPair(ctx, guestID, "Guest123")
		require.NoError(t, err)

		extractedID, err := service.GetUserIDFromToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		assert.Nil(t, extractedID)
	})
}

func TestJWTService_GetGuestIDFromToken(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	t.Run("extracts guest ID from guest token", func(t *testing.T) {
		ctx := context.Background()
		guestID := value.NewGuestSessionID()

		pair, err := service.GenerateGuestTokenPair(ctx, guestID, "Guest123")
		require.NoError(t, err)

		extractedID, err := service.GetGuestIDFromToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		require.NotNil(t, extractedID)
		assert.Equal(t, guestID, *extractedID)
	})

	t.Run("returns nil for user token", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		extractedID, err := service.GetGuestIDFromToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		assert.Nil(t, extractedID)
	})
}

func TestJWTService_TokenType(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey: "test-secret-key-32-bytes-long!!!!",
	})

	ctx := context.Background()
	userID := value.NewUserID()
	pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
	require.NoError(t, err)

	t.Run("identifies access token correctly", func(t *testing.T) {
		isAccess, err := service.IsAccessToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		assert.True(t, isAccess)

		isRefresh, err := service.IsRefreshToken(ctx, pair.AccessToken)
		require.NoError(t, err)
		assert.False(t, isRefresh)
	})

	t.Run("identifies refresh token correctly", func(t *testing.T) {
		isAccess, err := service.IsAccessToken(ctx, pair.RefreshToken)
		require.NoError(t, err)
		assert.False(t, isAccess)

		isRefresh, err := service.IsRefreshToken(ctx, pair.RefreshToken)
		require.NoError(t, err)
		assert.True(t, isRefresh)
	})
}

func TestJWTService_GetRemainingDuration(t *testing.T) {
	service := NewJWTService(JWTConfig{
		SecretKey:           "test-secret-key-32-bytes-long!!!!",
		AccessTokenDuration: 1 * time.Hour,
	})

	t.Run("returns remaining duration for valid token", func(t *testing.T) {
		ctx := context.Background()
		userID := value.NewUserID()

		pair, err := service.GenerateTokenPair(ctx, userID, "TestUser")
		require.NoError(t, err)

		remaining, err := service.GetRemainingDuration(ctx, pair.AccessToken)
		require.NoError(t, err)

		// Should be close to 1 hour, allowing some tolerance
		assert.True(t, remaining > 55*time.Minute)
		assert.True(t, remaining <= 1*time.Hour)
	})
}
