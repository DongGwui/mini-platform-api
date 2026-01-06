package entity

import (
	"time"
	"unicode/utf8"

	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
	"golang.org/x/crypto/bcrypt"
)

// Room represents a game room
type Room struct {
	ID           value.RoomID
	GameType     value.GameTypeID
	HostID       value.UserID
	Title        string
	PasswordHash *string
	MaxPlayers   int
	Status       value.RoomStatus
	Participants []Participant
	CreatedAt    time.Time
}

// NewRoom creates a new room with validation
func NewRoom(gameType value.GameTypeID, hostID value.UserID, title string, maxPlayers int) (*Room, error) {
	if err := ValidateRoomTitle(title); err != nil {
		return nil, err
	}

	if maxPlayers < 2 || maxPlayers > 8 {
		return nil, errors.ErrInvalidMaxPlayers
	}

	return &Room{
		ID:           value.NewRoomID(),
		GameType:     gameType,
		HostID:       hostID,
		Title:        title,
		MaxPlayers:   maxPlayers,
		Status:       value.RoomStatusWaiting,
		Participants: []Participant{},
		CreatedAt:    time.Now(),
	}, nil
}

// NewRoomWithID creates a room with a specific ID (for reconstruction from DB)
func NewRoomWithID(id value.RoomID, gameType value.GameTypeID, hostID value.UserID, title string, passwordHash *string, maxPlayers int, status value.RoomStatus, createdAt time.Time) *Room {
	return &Room{
		ID:           id,
		GameType:     gameType,
		HostID:       hostID,
		Title:        title,
		PasswordHash: passwordHash,
		MaxPlayers:   maxPlayers,
		Status:       status,
		Participants: []Participant{},
		CreatedAt:    createdAt,
	}
}

// SetPassword sets the room password
func (r *Room) SetPassword(password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	hashStr := string(hash)
	r.PasswordHash = &hashStr
	return nil
}

// RemovePassword removes the room password
func (r *Room) RemovePassword() {
	r.PasswordHash = nil
}

// VerifyPassword verifies the room password
func (r *Room) VerifyPassword(password string) bool {
	if r.PasswordHash == nil {
		return true
	}

	err := bcrypt.CompareHashAndPassword([]byte(*r.PasswordHash), []byte(password))
	return err == nil
}

// IsPrivate checks if the room has a password
func (r *Room) IsPrivate() bool {
	return r.PasswordHash != nil
}

// AddParticipant adds a user to the room
func (r *Room) AddParticipant(userID value.UserID, nickname string) error {
	if r.Status != value.RoomStatusWaiting {
		return errors.ErrRoomNotWaiting
	}

	if len(r.Participants) >= r.MaxPlayers {
		return errors.ErrRoomFull
	}

	if r.HasParticipant(userID) {
		return errors.ErrAlreadyInRoom
	}

	r.Participants = append(r.Participants, *NewParticipant(userID, nickname))
	return nil
}

// RemoveParticipant removes a user from the room
func (r *Room) RemoveParticipant(userID value.UserID) error {
	for i, p := range r.Participants {
		if p.UserID == userID {
			r.Participants = append(r.Participants[:i], r.Participants[i+1:]...)
			return nil
		}
	}
	return errors.ErrNotInRoom
}

// HasParticipant checks if a user is in the room
func (r *Room) HasParticipant(userID value.UserID) bool {
	for _, p := range r.Participants {
		if p.UserID == userID {
			return true
		}
	}
	return false
}

// GetParticipant returns a participant by user ID
func (r *Room) GetParticipant(userID value.UserID) *Participant {
	for i := range r.Participants {
		if r.Participants[i].UserID == userID {
			return &r.Participants[i]
		}
	}
	return nil
}

// SetParticipantReady sets a participant's ready status
func (r *Room) SetParticipantReady(userID value.UserID, ready bool) error {
	p := r.GetParticipant(userID)
	if p == nil {
		return errors.ErrNotInRoom
	}
	p.SetReady(ready)
	return nil
}

// IsHost checks if a user is the room host
func (r *Room) IsHost(userID value.UserID) bool {
	return r.HostID == userID
}

// CanStart checks if the game can start
func (r *Room) CanStart(minPlayers int) bool {
	if r.Status != value.RoomStatusWaiting {
		return false
	}

	if len(r.Participants) < minPlayers {
		return false
	}

	// Check if all non-host participants are ready
	for _, p := range r.Participants {
		if p.UserID != r.HostID && !p.IsReady {
			return false
		}
	}

	return true
}

// StartGame changes the room status to playing
func (r *Room) StartGame(minPlayers int) error {
	if !r.CanStart(minPlayers) {
		if len(r.Participants) < minPlayers {
			return errors.ErrMinPlayersNotMet
		}
		for _, p := range r.Participants {
			if p.UserID != r.HostID && !p.IsReady {
				return errors.ErrNotAllPlayersReady
			}
		}
		return errors.ErrCannotStartGame
	}

	r.Status = value.RoomStatusPlaying
	return nil
}

// EndGame changes the room status to finished
func (r *Room) EndGame() {
	r.Status = value.RoomStatusFinished
}

// ResetToWaiting resets the room status to waiting
func (r *Room) ResetToWaiting() {
	r.Status = value.RoomStatusWaiting
	// Reset all participants' ready status
	for i := range r.Participants {
		r.Participants[i].IsReady = false
	}
}

// CurrentPlayerCount returns the current number of participants
func (r *Room) CurrentPlayerCount() int {
	return len(r.Participants)
}

// IsFull checks if the room is full
func (r *Room) IsFull() bool {
	return len(r.Participants) >= r.MaxPlayers
}

// IsWaiting checks if the room is in waiting status
func (r *Room) IsWaiting() bool {
	return r.Status == value.RoomStatusWaiting
}

// IsPlaying checks if the room is in playing status
func (r *Room) IsPlaying() bool {
	return r.Status == value.RoomStatusPlaying
}

// TransferHost transfers host to another participant
func (r *Room) TransferHost(newHostID value.UserID) error {
	if !r.HasParticipant(newHostID) {
		return errors.ErrNotInRoom
	}
	r.HostID = newHostID
	return nil
}

// ValidateRoomTitle validates a room title
func ValidateRoomTitle(title string) error {
	length := utf8.RuneCountInString(title)
	if length < 1 || length > 50 {
		return errors.ErrInvalidRoomTitle
	}
	return nil
}

// ValidatePassword validates a room password
func ValidatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < 4 || length > 20 {
		return errors.ErrInvalidPassword
	}
	return nil
}
