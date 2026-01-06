package repository

import (
	"context"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// RoomFilter defines filter options for room queries
type RoomFilter struct {
	GameType *value.GameTypeID
	Status   *value.RoomStatus
	HostID   *value.UserID
}

// RoomRepository defines the interface for room data operations
type RoomRepository interface {
	// Create creates a new room
	Create(ctx context.Context, room *entity.Room) error

	// FindByID finds a room by ID
	FindByID(ctx context.Context, id value.RoomID) (*entity.Room, error)

	// FindByFilter finds rooms by filter with pagination
	FindByFilter(ctx context.Context, filter RoomFilter, limit, offset int) ([]*entity.Room, error)

	// CountByFilter counts rooms matching the filter
	CountByFilter(ctx context.Context, filter RoomFilter) (int64, error)

	// FindByStatus finds rooms by status with pagination
	FindByStatus(ctx context.Context, status value.RoomStatus, limit, offset int) ([]*entity.Room, error)

	// FindByGameType finds rooms by game type with pagination
	FindByGameType(ctx context.Context, gameType value.GameTypeID, limit, offset int) ([]*entity.Room, error)

	// FindWaitingRooms finds all waiting rooms with pagination
	FindWaitingRooms(ctx context.Context, limit, offset int) ([]*entity.Room, error)

	// Update updates a room
	Update(ctx context.Context, room *entity.Room) error

	// UpdateStatus updates a room's status
	UpdateStatus(ctx context.Context, id value.RoomID, status value.RoomStatus) error

	// Delete deletes a room
	Delete(ctx context.Context, id value.RoomID) error

	// Participant operations

	// AddParticipant adds a participant to a room
	AddParticipant(ctx context.Context, roomID value.RoomID, participant *entity.Participant) error

	// RemoveParticipant removes a participant from a room
	RemoveParticipant(ctx context.Context, roomID value.RoomID, userID value.UserID) error

	// UpdateParticipantReady updates a participant's ready status
	UpdateParticipantReady(ctx context.Context, roomID value.RoomID, userID value.UserID, ready bool) error

	// FindParticipants finds all participants in a room
	FindParticipants(ctx context.Context, roomID value.RoomID) ([]entity.Participant, error)

	// User's current room

	// FindByUserID finds the room a user is currently in
	FindByUserID(ctx context.Context, userID value.UserID) (*entity.Room, error)

	// Host operations

	// TransferHost transfers host to another participant
	TransferHost(ctx context.Context, roomID value.RoomID, newHostID value.UserID) error
}
