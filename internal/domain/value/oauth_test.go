package value

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOAuthProvider(t *testing.T) {
	t.Run("ParseOAuthProvider with valid providers", func(t *testing.T) {
		google, err := ParseOAuthProvider("google")
		require.NoError(t, err)
		assert.Equal(t, OAuthProviderGoogle, google)

		discord, err := ParseOAuthProvider("discord")
		require.NoError(t, err)
		assert.Equal(t, OAuthProviderDiscord, discord)
	})

	t.Run("ParseOAuthProvider with invalid provider", func(t *testing.T) {
		_, err := ParseOAuthProvider("invalid")
		assert.ErrorIs(t, err, ErrInvalidOAuthProvider)
	})

	t.Run("IsValid returns true for valid providers", func(t *testing.T) {
		assert.True(t, OAuthProviderGoogle.IsValid())
		assert.True(t, OAuthProviderDiscord.IsValid())
	})

	t.Run("IsValid returns false for invalid provider", func(t *testing.T) {
		invalid := OAuthProvider("invalid")
		assert.False(t, invalid.IsValid())
	})

	t.Run("String returns string value", func(t *testing.T) {
		assert.Equal(t, "google", OAuthProviderGoogle.String())
		assert.Equal(t, "discord", OAuthProviderDiscord.String())
	})
}
