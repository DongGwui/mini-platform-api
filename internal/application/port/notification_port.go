package port

import (
	"context"

	"github.com/mini-platform/api/internal/domain/value"
)

// RoomNotifier defines methods for notifying room events
type RoomNotifier interface {
	// NotifyRoomCreated notifies about new room creation
	NotifyRoomCreated(ctx context.Context, roomID value.RoomID) error

	// NotifyPlayerJoined notifies room members about a new player
	NotifyPlayerJoined(ctx context.Context, roomID value.RoomID, userID value.UserID, nickname string) error

	// NotifyPlayerLeft notifies room members about a player leaving
	NotifyPlayerLeft(ctx context.Context, roomID value.RoomID, userID value.UserID, nickname string) error

	// NotifyPlayerKicked notifies room members about a player being kicked
	NotifyPlayerKicked(ctx context.Context, roomID value.RoomID, kickedUserID value.UserID, kickedNickname string) error

	// NotifyReadyChanged notifies room members about ready status change
	NotifyReadyChanged(ctx context.Context, roomID value.RoomID, userID value.UserID, ready bool) error

	// NotifyHostChanged notifies room members about host change
	NotifyHostChanged(ctx context.Context, roomID value.RoomID, newHostID value.UserID) error

	// NotifyRoomClosed notifies room members that room is closing
	NotifyRoomClosed(ctx context.Context, roomID value.RoomID, reason string) error

	// NotifyRoomUpdated notifies room members about room settings update
	NotifyRoomUpdated(ctx context.Context, roomID value.RoomID) error
}

// GameNotifier defines methods for notifying game events
type GameNotifier interface {
	// NotifyGameStarting notifies room members that game is starting
	NotifyGameStarting(ctx context.Context, roomID value.RoomID, countdown int) error

	// NotifyGameStarted notifies players that game has started
	NotifyGameStarted(ctx context.Context, roomID value.RoomID, gameLogID string) error

	// NotifyGameState sends game state update to players
	NotifyGameState(ctx context.Context, roomID value.RoomID, state interface{}) error

	// NotifyPlayerState sends private game state to a specific player
	NotifyPlayerState(ctx context.Context, roomID value.RoomID, userID value.UserID, state interface{}) error

	// NotifyTurnChanged notifies players about turn change
	NotifyTurnChanged(ctx context.Context, roomID value.RoomID, currentPlayerID value.UserID) error

	// NotifyGameAction broadcasts a game action to all players
	NotifyGameAction(ctx context.Context, roomID value.RoomID, action interface{}) error

	// NotifyGameEnded notifies players that game has ended
	NotifyGameEnded(ctx context.Context, roomID value.RoomID, result interface{}) error

	// NotifyGameError sends error message to a player
	NotifyGameError(ctx context.Context, roomID value.RoomID, userID value.UserID, errorMsg string) error
}

// ChatNotifier defines methods for notifying chat events
type ChatNotifier interface {
	// NotifyChatMessage broadcasts chat message to room
	NotifyChatMessage(ctx context.Context, roomID value.RoomID, userID value.UserID, nickname string, message string) error

	// NotifySystemMessage broadcasts system message to room
	NotifySystemMessage(ctx context.Context, roomID value.RoomID, message string) error
}

// UserNotifier defines methods for notifying user events
type UserNotifier interface {
	// NotifyUser sends a notification to a specific user
	NotifyUser(ctx context.Context, userID value.UserID, eventType string, data interface{}) error

	// NotifyUserDisconnected notifies about user disconnection
	NotifyUserDisconnected(ctx context.Context, roomID value.RoomID, userID value.UserID) error

	// NotifyUserReconnected notifies about user reconnection
	NotifyUserReconnected(ctx context.Context, roomID value.RoomID, userID value.UserID) error
}

// Notifier combines all notification interfaces
type Notifier interface {
	RoomNotifier
	GameNotifier
	ChatNotifier
	UserNotifier
}

// NotificationEvent represents a notification event
type NotificationEvent struct {
	Type    string      `json:"type"`
	RoomID  string      `json:"room_id,omitempty"`
	UserID  string      `json:"user_id,omitempty"`
	Payload interface{} `json:"payload"`
}

// Event types
const (
	// Room events
	EventRoomCreated     = "room.created"
	EventRoomUpdated     = "room.updated"
	EventRoomClosed      = "room.closed"
	EventPlayerJoined    = "room.player_joined"
	EventPlayerLeft      = "room.player_left"
	EventPlayerKicked    = "room.player_kicked"
	EventReadyChanged    = "room.ready_changed"
	EventHostChanged     = "room.host_changed"

	// Game events
	EventGameStarting    = "game.starting"
	EventGameStarted     = "game.started"
	EventGameState       = "game.state"
	EventPlayerState     = "game.player_state"
	EventTurnChanged     = "game.turn_changed"
	EventGameAction      = "game.action"
	EventGameEnded       = "game.ended"
	EventGameError       = "game.error"

	// Chat events
	EventChatMessage     = "chat.message"
	EventSystemMessage   = "chat.system"

	// User events
	EventUserNotification = "user.notification"
	EventUserDisconnected = "user.disconnected"
	EventUserReconnected  = "user.reconnected"
)
