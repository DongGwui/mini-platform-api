package entity

import (
	"testing"

	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRoom(t *testing.T) {
	hostID := value.NewUserID()

	t.Run("creates room with valid parameters", func(t *testing.T) {
		room, err := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		require.NoError(t, err)
		assert.NotNil(t, room)
		assert.False(t, room.ID.IsZero())
		assert.Equal(t, value.GameTypeDalmuti, room.GameType)
		assert.Equal(t, hostID, room.HostID)
		assert.Equal(t, "Test Room", room.Title)
		assert.Equal(t, 4, room.MaxPlayers)
		assert.Equal(t, value.RoomStatusWaiting, room.Status)
		assert.Empty(t, room.Participants)
	})

	t.Run("creates room with Korean title", func(t *testing.T) {
		room, err := NewRoom(value.GameTypeDalmuti, hostID, "테스트 방", 4)
		require.NoError(t, err)
		assert.Equal(t, "테스트 방", room.Title)
	})

	t.Run("fails with empty title", func(t *testing.T) {
		_, err := NewRoom(value.GameTypeDalmuti, hostID, "", 4)
		assert.ErrorIs(t, err, errors.ErrInvalidRoomTitle)
	})

	t.Run("fails with too long title", func(t *testing.T) {
		longTitle := "This is a very long room title that exceeds the maximum allowed length of fifty characters"
		_, err := NewRoom(value.GameTypeDalmuti, hostID, longTitle, 4)
		assert.ErrorIs(t, err, errors.ErrInvalidRoomTitle)
	})

	t.Run("fails with max players less than 2", func(t *testing.T) {
		_, err := NewRoom(value.GameTypeDalmuti, hostID, "Test", 1)
		assert.ErrorIs(t, err, errors.ErrInvalidMaxPlayers)
	})

	t.Run("fails with max players greater than 8", func(t *testing.T) {
		_, err := NewRoom(value.GameTypeDalmuti, hostID, "Test", 9)
		assert.ErrorIs(t, err, errors.ErrInvalidMaxPlayers)
	})
}

func TestRoom_Password(t *testing.T) {
	hostID := value.NewUserID()
	room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)

	t.Run("room is initially public", func(t *testing.T) {
		assert.False(t, room.IsPrivate())
	})

	t.Run("sets password successfully", func(t *testing.T) {
		err := room.SetPassword("1234")
		require.NoError(t, err)
		assert.True(t, room.IsPrivate())
	})

	t.Run("verifies correct password", func(t *testing.T) {
		assert.True(t, room.VerifyPassword("1234"))
	})

	t.Run("rejects incorrect password", func(t *testing.T) {
		assert.False(t, room.VerifyPassword("wrong"))
	})

	t.Run("removes password", func(t *testing.T) {
		room.RemovePassword()
		assert.False(t, room.IsPrivate())
		assert.True(t, room.VerifyPassword("anything"))
	})

	t.Run("fails with too short password", func(t *testing.T) {
		err := room.SetPassword("123")
		assert.ErrorIs(t, err, errors.ErrInvalidPassword)
	})

	t.Run("fails with too long password", func(t *testing.T) {
		err := room.SetPassword("123456789012345678901")
		assert.ErrorIs(t, err, errors.ErrInvalidPassword)
	})
}

func TestRoom_Participants(t *testing.T) {
	hostID := value.NewUserID()
	room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)

	user1ID := value.NewUserID()
	user2ID := value.NewUserID()

	t.Run("adds participant successfully", func(t *testing.T) {
		err := room.AddParticipant(user1ID, "User1")
		require.NoError(t, err)
		assert.Len(t, room.Participants, 1)
		assert.True(t, room.HasParticipant(user1ID))
	})

	t.Run("adds host as participant", func(t *testing.T) {
		err := room.AddParticipant(hostID, "Host")
		require.NoError(t, err)
		assert.Len(t, room.Participants, 2)
	})

	t.Run("fails when adding duplicate participant", func(t *testing.T) {
		err := room.AddParticipant(user1ID, "User1")
		assert.ErrorIs(t, err, errors.ErrAlreadyInRoom)
	})

	t.Run("fails when room is full", func(t *testing.T) {
		room.AddParticipant(user2ID, "User2")
		user3ID := value.NewUserID()
		room.AddParticipant(user3ID, "User3")

		user4ID := value.NewUserID()
		err := room.AddParticipant(user4ID, "User4")
		assert.ErrorIs(t, err, errors.ErrRoomFull)
	})

	t.Run("removes participant successfully", func(t *testing.T) {
		err := room.RemoveParticipant(user2ID)
		require.NoError(t, err)
		assert.False(t, room.HasParticipant(user2ID))
	})

	t.Run("fails when removing non-existent participant", func(t *testing.T) {
		nonExistentID := value.NewUserID()
		err := room.RemoveParticipant(nonExistentID)
		assert.ErrorIs(t, err, errors.ErrNotInRoom)
	})
}

func TestRoom_Ready(t *testing.T) {
	hostID := value.NewUserID()
	room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)

	userID := value.NewUserID()
	room.AddParticipant(hostID, "Host")
	room.AddParticipant(userID, "User")

	t.Run("sets participant ready", func(t *testing.T) {
		err := room.SetParticipantReady(userID, true)
		require.NoError(t, err)

		p := room.GetParticipant(userID)
		require.NotNil(t, p)
		assert.True(t, p.IsReady)
	})

	t.Run("sets participant not ready", func(t *testing.T) {
		err := room.SetParticipantReady(userID, false)
		require.NoError(t, err)

		p := room.GetParticipant(userID)
		require.NotNil(t, p)
		assert.False(t, p.IsReady)
	})

	t.Run("fails for non-existent participant", func(t *testing.T) {
		nonExistentID := value.NewUserID()
		err := room.SetParticipantReady(nonExistentID, true)
		assert.ErrorIs(t, err, errors.ErrNotInRoom)
	})
}

func TestRoom_CanStart(t *testing.T) {
	hostID := value.NewUserID()

	t.Run("cannot start with less than min players", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 8)
		room.AddParticipant(hostID, "Host")

		assert.False(t, room.CanStart(4))
	})

	t.Run("cannot start when not all players are ready", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")
		for i := 0; i < 3; i++ {
			userID := value.NewUserID()
			room.AddParticipant(userID, "User")
		}

		assert.False(t, room.CanStart(4))
	})

	t.Run("can start when all non-host players are ready", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")

		for i := 0; i < 3; i++ {
			userID := value.NewUserID()
			room.AddParticipant(userID, "User")
			room.SetParticipantReady(userID, true)
		}

		assert.True(t, room.CanStart(4))
	})

	t.Run("cannot start when room is playing", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")
		for i := 0; i < 3; i++ {
			userID := value.NewUserID()
			room.AddParticipant(userID, "User")
			room.SetParticipantReady(userID, true)
		}
		room.StartGame(4)

		assert.False(t, room.CanStart(4))
	})
}

func TestRoom_StartGame(t *testing.T) {
	hostID := value.NewUserID()

	t.Run("starts game successfully", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")
		for i := 0; i < 3; i++ {
			userID := value.NewUserID()
			room.AddParticipant(userID, "User")
			room.SetParticipantReady(userID, true)
		}

		err := room.StartGame(4)
		require.NoError(t, err)
		assert.Equal(t, value.RoomStatusPlaying, room.Status)
		assert.True(t, room.IsPlaying())
	})

	t.Run("fails when min players not met", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")

		err := room.StartGame(4)
		assert.ErrorIs(t, err, errors.ErrMinPlayersNotMet)
	})

	t.Run("fails when not all players ready", func(t *testing.T) {
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.AddParticipant(hostID, "Host")
		for i := 0; i < 3; i++ {
			userID := value.NewUserID()
			room.AddParticipant(userID, "User")
		}

		err := room.StartGame(4)
		assert.ErrorIs(t, err, errors.ErrNotAllPlayersReady)
	})
}

func TestRoom_Status(t *testing.T) {
	t.Run("initial status is waiting", func(t *testing.T) {
		hostID := value.NewUserID()
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		assert.True(t, room.IsWaiting())
		assert.False(t, room.IsPlaying())
	})

	t.Run("EndGame changes status to finished", func(t *testing.T) {
		hostID := value.NewUserID()
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		room.Status = value.RoomStatusPlaying
		room.EndGame()
		assert.Equal(t, value.RoomStatusFinished, room.Status)
	})

	t.Run("ResetToWaiting resets status and ready states", func(t *testing.T) {
		hostID := value.NewUserID()
		room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)
		userID := value.NewUserID()
		room.AddParticipant(userID, "User")
		room.SetParticipantReady(userID, true)

		room.ResetToWaiting()
		assert.Equal(t, value.RoomStatusWaiting, room.Status)

		p := room.GetParticipant(userID)
		require.NotNil(t, p)
		assert.False(t, p.IsReady)
	})
}

func TestRoom_Host(t *testing.T) {
	hostID := value.NewUserID()
	room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 4)

	t.Run("IsHost returns true for host", func(t *testing.T) {
		assert.True(t, room.IsHost(hostID))
	})

	t.Run("IsHost returns false for non-host", func(t *testing.T) {
		userID := value.NewUserID()
		assert.False(t, room.IsHost(userID))
	})

	t.Run("TransferHost changes host", func(t *testing.T) {
		newHostID := value.NewUserID()
		room.AddParticipant(newHostID, "NewHost")

		err := room.TransferHost(newHostID)
		require.NoError(t, err)
		assert.Equal(t, newHostID, room.HostID)
		assert.True(t, room.IsHost(newHostID))
		assert.False(t, room.IsHost(hostID))
	})

	t.Run("TransferHost fails for non-participant", func(t *testing.T) {
		nonParticipantID := value.NewUserID()
		err := room.TransferHost(nonParticipantID)
		assert.ErrorIs(t, err, errors.ErrNotInRoom)
	})
}

func TestRoom_PlayerCount(t *testing.T) {
	hostID := value.NewUserID()
	room, _ := NewRoom(value.GameTypeDalmuti, hostID, "Test Room", 2)

	t.Run("CurrentPlayerCount returns correct count", func(t *testing.T) {
		assert.Equal(t, 0, room.CurrentPlayerCount())

		room.AddParticipant(hostID, "Host")
		assert.Equal(t, 1, room.CurrentPlayerCount())
	})

	t.Run("IsFull returns correct value", func(t *testing.T) {
		assert.False(t, room.IsFull())

		userID := value.NewUserID()
		room.AddParticipant(userID, "User")
		assert.True(t, room.IsFull())
	})
}
