package entity

import (
	"time"

	"github.com/mini-platform/api/internal/domain/value"
)

// Participant represents a player in a room
type Participant struct {
	UserID   value.UserID
	Nickname string
	IsReady  bool
	JoinedAt time.Time
}

// NewParticipant creates a new participant
func NewParticipant(userID value.UserID, nickname string) *Participant {
	return &Participant{
		UserID:   userID,
		Nickname: nickname,
		IsReady:  false,
		JoinedAt: time.Now(),
	}
}

// SetReady sets the participant's ready status
func (p *Participant) SetReady(ready bool) {
	p.IsReady = ready
}

// ToggleReady toggles the participant's ready status
func (p *Participant) ToggleReady() {
	p.IsReady = !p.IsReady
}
