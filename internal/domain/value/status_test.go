package value

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoomStatus(t *testing.T) {
	t.Run("IsValid returns true for valid statuses", func(t *testing.T) {
		assert.True(t, RoomStatusWaiting.IsValid())
		assert.True(t, RoomStatusPlaying.IsValid())
		assert.True(t, RoomStatusFinished.IsValid())
	})

	t.Run("IsValid returns false for invalid status", func(t *testing.T) {
		invalid := RoomStatus("invalid")
		assert.False(t, invalid.IsValid())
	})

	t.Run("String returns string value", func(t *testing.T) {
		assert.Equal(t, "waiting", RoomStatusWaiting.String())
		assert.Equal(t, "playing", RoomStatusPlaying.String())
		assert.Equal(t, "finished", RoomStatusFinished.String())
	})
}

func TestUserStatus(t *testing.T) {
	t.Run("IsValid returns true for valid statuses", func(t *testing.T) {
		assert.True(t, UserStatusActive.IsValid())
		assert.True(t, UserStatusInactive.IsValid())
		assert.True(t, UserStatusBanned.IsValid())
	})

	t.Run("IsValid returns false for invalid status", func(t *testing.T) {
		invalid := UserStatus("invalid")
		assert.False(t, invalid.IsValid())
	})

	t.Run("String returns string value", func(t *testing.T) {
		assert.Equal(t, "active", UserStatusActive.String())
		assert.Equal(t, "inactive", UserStatusInactive.String())
		assert.Equal(t, "banned", UserStatusBanned.String())
	})

	t.Run("CanLogin returns correct values", func(t *testing.T) {
		assert.True(t, UserStatusActive.CanLogin())
		assert.False(t, UserStatusInactive.CanLogin())
		assert.False(t, UserStatusBanned.CanLogin())
	})
}
