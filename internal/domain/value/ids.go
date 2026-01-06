package value

import (
	"github.com/google/uuid"
)

// UserID represents a user's unique identifier
type UserID uuid.UUID

// NewUserID creates a new UserID
func NewUserID() UserID {
	return UserID(uuid.New())
}

// ParseUserID parses a string into UserID
func ParseUserID(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID{}, ErrInvalidUserID
	}
	return UserID(id), nil
}

// String returns string representation of UserID
func (id UserID) String() string {
	return uuid.UUID(id).String()
}

// IsZero checks if UserID is zero value
func (id UserID) IsZero() bool {
	return uuid.UUID(id) == uuid.Nil
}

// UUID returns the underlying uuid.UUID
func (id UserID) UUID() uuid.UUID {
	return uuid.UUID(id)
}

// RoomID represents a room's unique identifier
type RoomID uuid.UUID

// NewRoomID creates a new RoomID
func NewRoomID() RoomID {
	return RoomID(uuid.New())
}

// ParseRoomID parses a string into RoomID
func ParseRoomID(s string) (RoomID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return RoomID{}, ErrInvalidRoomID
	}
	return RoomID(id), nil
}

// String returns string representation of RoomID
func (id RoomID) String() string {
	return uuid.UUID(id).String()
}

// IsZero checks if RoomID is zero value
func (id RoomID) IsZero() bool {
	return uuid.UUID(id) == uuid.Nil
}

// UUID returns the underlying uuid.UUID
func (id RoomID) UUID() uuid.UUID {
	return uuid.UUID(id)
}

// GuestSessionID represents a guest session's unique identifier
type GuestSessionID uuid.UUID

// NewGuestSessionID creates a new GuestSessionID
func NewGuestSessionID() GuestSessionID {
	return GuestSessionID(uuid.New())
}

// ParseGuestSessionID parses a string into GuestSessionID
func ParseGuestSessionID(s string) (GuestSessionID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return GuestSessionID{}, ErrInvalidGuestSessionID
	}
	return GuestSessionID(id), nil
}

// String returns string representation of GuestSessionID
func (id GuestSessionID) String() string {
	return uuid.UUID(id).String()
}

// IsZero checks if GuestSessionID is zero value
func (id GuestSessionID) IsZero() bool {
	return uuid.UUID(id) == uuid.Nil
}

// UUID returns the underlying uuid.UUID
func (id GuestSessionID) UUID() uuid.UUID {
	return uuid.UUID(id)
}

// OAuthAccountID represents an OAuth account's unique identifier
type OAuthAccountID uuid.UUID

// NewOAuthAccountID creates a new OAuthAccountID
func NewOAuthAccountID() OAuthAccountID {
	return OAuthAccountID(uuid.New())
}

// ParseOAuthAccountID parses a string into OAuthAccountID
func ParseOAuthAccountID(s string) (OAuthAccountID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return OAuthAccountID{}, ErrInvalidOAuthAccountID
	}
	return OAuthAccountID(id), nil
}

// String returns string representation of OAuthAccountID
func (id OAuthAccountID) String() string {
	return uuid.UUID(id).String()
}

// IsZero checks if OAuthAccountID is zero value
func (id OAuthAccountID) IsZero() bool {
	return uuid.UUID(id) == uuid.Nil
}

// UUID returns the underlying uuid.UUID
func (id OAuthAccountID) UUID() uuid.UUID {
	return uuid.UUID(id)
}

// GameTypeID represents a game type identifier (e.g., "dalmuti", "loveletter")
type GameTypeID string

// String returns string representation of GameTypeID
func (id GameTypeID) String() string {
	return string(id)
}

// IsValid checks if GameTypeID is valid
func (id GameTypeID) IsValid() bool {
	validTypes := map[GameTypeID]bool{
		GameTypeDalmuti:    true,
		GameTypeLoveLetter: true,
		GameTypeBang:       true,
		GameTypeDobble:     true,
		GameTypeBlitz:      true,
	}
	return validTypes[id]
}

// Game type constants
const (
	GameTypeDalmuti    GameTypeID = "dalmuti"
	GameTypeLoveLetter GameTypeID = "loveletter"
	GameTypeBang       GameTypeID = "bang"
	GameTypeDobble     GameTypeID = "dobble"
	GameTypeBlitz      GameTypeID = "blitz"
)
