package entity

import (
	"testing"
	"time"

	"github.com/mini-platform/api/internal/shared/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGuestSession(t *testing.T) {
	t.Run("creates guest session with valid nickname", func(t *testing.T) {
		session, err := NewGuestSession("Guest123", time.Hour)
		require.NoError(t, err)
		assert.NotNil(t, session)
		assert.False(t, session.ID.IsZero())
		assert.Equal(t, "Guest123", session.TempNickname)
		assert.NotZero(t, session.CreatedAt)
		assert.True(t, session.ExpiresAt.After(session.CreatedAt))
	})

	t.Run("creates guest session with Korean nickname", func(t *testing.T) {
		session, err := NewGuestSession("게스트", time.Hour)
		require.NoError(t, err)
		assert.Equal(t, "게스트", session.TempNickname)
	})

	t.Run("fails with invalid nickname", func(t *testing.T) {
		_, err := NewGuestSession("A", time.Hour)
		assert.ErrorIs(t, err, errors.ErrInvalidNickname)
	})
}

func TestGuestSession_Expiry(t *testing.T) {
	t.Run("IsExpired returns false for valid session", func(t *testing.T) {
		session, _ := NewGuestSession("Guest", time.Hour)
		assert.False(t, session.IsExpired())
		assert.True(t, session.IsValid())
	})

	t.Run("IsExpired returns true for expired session", func(t *testing.T) {
		session, _ := NewGuestSession("Guest", -time.Hour) // Already expired
		assert.True(t, session.IsExpired())
		assert.False(t, session.IsValid())
	})

	t.Run("TimeUntilExpiry returns positive duration for valid session", func(t *testing.T) {
		session, _ := NewGuestSession("Guest", time.Hour)
		remaining := session.TimeUntilExpiry()
		assert.True(t, remaining > 0)
		assert.True(t, remaining <= time.Hour)
	})

	t.Run("TimeUntilExpiry returns negative duration for expired session", func(t *testing.T) {
		session, _ := NewGuestSession("Guest", -time.Hour)
		remaining := session.TimeUntilExpiry()
		assert.True(t, remaining < 0)
	})
}

func TestGuestSession_Extend(t *testing.T) {
	session, _ := NewGuestSession("Guest", time.Minute)
	originalExpiry := session.ExpiresAt

	session.Extend(time.Hour)

	assert.True(t, session.ExpiresAt.After(originalExpiry))
	assert.True(t, session.TimeUntilExpiry() > time.Minute)
}
