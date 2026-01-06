package model

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// RoomRow represents a database row for rooms table
type RoomRow struct {
	ID           uuid.UUID
	GameType     string
	HostID       uuid.UUID
	Title        string
	PasswordHash sql.NullString
	MaxPlayers   int
	Status       string
	CreatedAt    time.Time
}

// ToEntity converts DB row to domain entity
func (r *RoomRow) ToEntity() *entity.Room {
	var passwordHash *string
	if r.PasswordHash.Valid {
		passwordHash = &r.PasswordHash.String
	}

	return entity.NewRoomWithID(
		value.RoomID(r.ID),
		value.GameTypeID(r.GameType),
		value.UserID(r.HostID),
		r.Title,
		passwordHash,
		r.MaxPlayers,
		value.RoomStatus(r.Status),
		r.CreatedAt,
	)
}

// RoomRowFromEntity creates a row from domain entity
func RoomRowFromEntity(room *entity.Room) *RoomRow {
	row := &RoomRow{
		ID:         room.ID.UUID(),
		GameType:   string(room.GameType),
		HostID:     room.HostID.UUID(),
		Title:      room.Title,
		MaxPlayers: room.MaxPlayers,
		Status:     string(room.Status),
		CreatedAt:  room.CreatedAt,
	}

	if room.PasswordHash != nil {
		row.PasswordHash = sql.NullString{String: *room.PasswordHash, Valid: true}
	}

	return row
}

// ParticipantRow represents a database row for room_participants table
type ParticipantRow struct {
	RoomID   uuid.UUID
	UserID   uuid.UUID
	Nickname string
	IsReady  bool
	JoinedAt time.Time
}

// ToEntity converts DB row to domain entity
func (r *ParticipantRow) ToEntity() *entity.Participant {
	return &entity.Participant{
		UserID:   value.UserID(r.UserID),
		Nickname: r.Nickname,
		IsReady:  r.IsReady,
		JoinedAt: r.JoinedAt,
	}
}

// ParticipantRowFromEntity creates a row from domain entity
func ParticipantRowFromEntity(roomID value.RoomID, p *entity.Participant) *ParticipantRow {
	return &ParticipantRow{
		RoomID:   roomID.UUID(),
		UserID:   p.UserID.UUID(),
		Nickname: p.Nickname,
		IsReady:  p.IsReady,
		JoinedAt: p.JoinedAt,
	}
}
