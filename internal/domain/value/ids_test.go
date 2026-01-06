package value

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserID(t *testing.T) {
	t.Run("NewUserID creates valid UUID", func(t *testing.T) {
		id := NewUserID()
		assert.False(t, id.IsZero())
		assert.NotEmpty(t, id.String())
	})

	t.Run("ParseUserID with valid UUID", func(t *testing.T) {
		original := uuid.New()
		id, err := ParseUserID(original.String())
		require.NoError(t, err)
		assert.Equal(t, original.String(), id.String())
	})

	t.Run("ParseUserID with invalid UUID", func(t *testing.T) {
		_, err := ParseUserID("invalid-uuid")
		assert.ErrorIs(t, err, ErrInvalidUserID)
	})

	t.Run("IsZero returns true for zero value", func(t *testing.T) {
		var id UserID
		assert.True(t, id.IsZero())
	})

	t.Run("UUID returns underlying uuid", func(t *testing.T) {
		id := NewUserID()
		u := id.UUID()
		assert.Equal(t, id.String(), u.String())
	})
}

func TestRoomID(t *testing.T) {
	t.Run("NewRoomID creates valid UUID", func(t *testing.T) {
		id := NewRoomID()
		assert.False(t, id.IsZero())
		assert.NotEmpty(t, id.String())
	})

	t.Run("ParseRoomID with valid UUID", func(t *testing.T) {
		original := uuid.New()
		id, err := ParseRoomID(original.String())
		require.NoError(t, err)
		assert.Equal(t, original.String(), id.String())
	})

	t.Run("ParseRoomID with invalid UUID", func(t *testing.T) {
		_, err := ParseRoomID("not-a-uuid")
		assert.ErrorIs(t, err, ErrInvalidRoomID)
	})
}

func TestGuestSessionID(t *testing.T) {
	t.Run("NewGuestSessionID creates valid UUID", func(t *testing.T) {
		id := NewGuestSessionID()
		assert.False(t, id.IsZero())
	})

	t.Run("ParseGuestSessionID with invalid UUID", func(t *testing.T) {
		_, err := ParseGuestSessionID("invalid")
		assert.ErrorIs(t, err, ErrInvalidGuestSessionID)
	})
}

func TestOAuthAccountID(t *testing.T) {
	t.Run("NewOAuthAccountID creates valid UUID", func(t *testing.T) {
		id := NewOAuthAccountID()
		assert.False(t, id.IsZero())
	})

	t.Run("ParseOAuthAccountID with invalid UUID", func(t *testing.T) {
		_, err := ParseOAuthAccountID("invalid")
		assert.ErrorIs(t, err, ErrInvalidOAuthAccountID)
	})
}

func TestGameTypeID(t *testing.T) {
	t.Run("String returns string value", func(t *testing.T) {
		id := GameTypeDalmuti
		assert.Equal(t, "dalmuti", id.String())
	})

	t.Run("IsValid returns true for valid types", func(t *testing.T) {
		assert.True(t, GameTypeDalmuti.IsValid())
		assert.True(t, GameTypeLoveLetter.IsValid())
		assert.True(t, GameTypeBang.IsValid())
		assert.True(t, GameTypeDobble.IsValid())
		assert.True(t, GameTypeBlitz.IsValid())
	})

	t.Run("IsValid returns false for invalid types", func(t *testing.T) {
		invalidType := GameTypeID("invalid")
		assert.False(t, invalidType.IsValid())
	})
}
