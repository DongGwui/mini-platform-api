package entity

import (
	"time"

	"github.com/mini-platform/api/internal/domain/value"
)

// DefaultGuestSessionDuration is the default duration for guest sessions
const DefaultGuestSessionDuration = 24 * time.Hour

// GuestSession represents a temporary guest session
type GuestSession struct {
	ID           value.GuestSessionID
	TempNickname string
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// NewGuestSession creates a new guest session with validation
func NewGuestSession(nickname string, duration time.Duration) (*GuestSession, error) {
	if err := ValidateNickname(nickname); err != nil {
		return nil, err
	}

	now := time.Now()
	return &GuestSession{
		ID:           value.NewGuestSessionID(),
		TempNickname: nickname,
		CreatedAt:    now,
		ExpiresAt:    now.Add(duration),
	}, nil
}

// NewGuestSessionWithID creates a guest session with a specific ID (for reconstruction from DB)
func NewGuestSessionWithID(id value.GuestSessionID, nickname string, createdAt, expiresAt time.Time) *GuestSession {
	return &GuestSession{
		ID:           id,
		TempNickname: nickname,
		CreatedAt:    createdAt,
		ExpiresAt:    expiresAt,
	}
}

// IsExpired checks if the session has expired
func (g *GuestSession) IsExpired() bool {
	return time.Now().After(g.ExpiresAt)
}

// IsValid checks if the session is still valid
func (g *GuestSession) IsValid() bool {
	return !g.IsExpired()
}

// TimeUntilExpiry returns the duration until the session expires
func (g *GuestSession) TimeUntilExpiry() time.Duration {
	return time.Until(g.ExpiresAt)
}

// Extend extends the session by the given duration
func (g *GuestSession) Extend(duration time.Duration) {
	g.ExpiresAt = time.Now().Add(duration)
}
