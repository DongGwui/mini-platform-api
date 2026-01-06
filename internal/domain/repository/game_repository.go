package repository

import (
	"context"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// GameTypeRepository defines the interface for game type data operations
type GameTypeRepository interface {
	// FindAll finds all game types
	FindAll(ctx context.Context) ([]*entity.GameType, error)

	// FindByID finds a game type by ID
	FindByID(ctx context.Context, id value.GameTypeID) (*entity.GameType, error)

	// FindActive finds all active game types
	FindActive(ctx context.Context) ([]*entity.GameType, error)
}

// GameStatsRepository defines the interface for game statistics data operations
type GameStatsRepository interface {
	// FindByUserAndGame finds stats for a specific user and game type
	FindByUserAndGame(ctx context.Context, userID value.UserID, gameType value.GameTypeID) (*entity.UserGameStats, error)

	// FindByUser finds all stats for a user
	FindByUser(ctx context.Context, userID value.UserID) ([]*entity.UserGameStats, error)

	// Upsert creates or updates game stats
	Upsert(ctx context.Context, stats *entity.UserGameStats) error

	// IncrementPlayCount increments play count for a user and game type
	IncrementPlayCount(ctx context.Context, userID value.UserID, gameType value.GameTypeID) error

	// IncrementWinCount increments win count for a user and game type
	IncrementWinCount(ctx context.Context, userID value.UserID, gameType value.GameTypeID) error

	// RecordGame records a game result for a user
	RecordGame(ctx context.Context, userID value.UserID, gameType value.GameTypeID, won bool) error
}

// GameLogRepository defines the interface for game log data operations
type GameLogRepository interface {
	// Create creates a new game log
	Create(ctx context.Context, log *entity.GameLog) error

	// FindByID finds a game log by ID
	FindByID(ctx context.Context, id entity.GameLogID) (*entity.GameLog, error)

	// FindByUser finds game logs for a user with pagination
	FindByUser(ctx context.Context, userID value.UserID, limit, offset int) ([]*entity.GameLog, error)

	// FindByRoom finds game logs for a room
	FindByRoom(ctx context.Context, roomID value.RoomID) ([]*entity.GameLog, error)

	// FindByGameType finds game logs for a game type with pagination
	FindByGameType(ctx context.Context, gameType value.GameTypeID, limit, offset int) ([]*entity.GameLog, error)

	// CountByUser counts game logs for a user
	CountByUser(ctx context.Context, userID value.UserID) (int64, error)

	// Update updates a game log
	Update(ctx context.Context, log *entity.GameLog) error
}
