package model

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// GameTypeRow represents a database row for game_types table
type GameTypeRow struct {
	ID          string
	Name        string
	MinPlayers  int
	MaxPlayers  int
	Description sql.NullString
	IsActive    bool
}

// ToEntity converts DB row to domain entity
func (r *GameTypeRow) ToEntity() *entity.GameType {
	description := ""
	if r.Description.Valid {
		description = r.Description.String
	}

	return entity.NewGameType(
		value.GameTypeID(r.ID),
		r.Name,
		r.MinPlayers,
		r.MaxPlayers,
		description,
		r.IsActive,
	)
}

// UserGameStatsRow represents a database row for user_game_stats table
type UserGameStatsRow struct {
	UserID     uuid.UUID
	GameType   string
	PlayCount  int
	WinCount   int
	ExtraStats []byte // JSONB
}

// ToEntity converts DB row to domain entity
func (r *UserGameStatsRow) ToEntity() *entity.UserGameStats {
	stats := entity.NewUserGameStats(
		value.UserID(r.UserID),
		value.GameTypeID(r.GameType),
	)
	stats.PlayCount = r.PlayCount
	stats.WinCount = r.WinCount

	if len(r.ExtraStats) > 0 {
		var extraStats map[string]interface{}
		if err := json.Unmarshal(r.ExtraStats, &extraStats); err == nil {
			stats.ExtraStats = extraStats
		}
	}

	return stats
}

// UserGameStatsRowFromEntity creates a row from domain entity
func UserGameStatsRowFromEntity(stats *entity.UserGameStats) (*UserGameStatsRow, error) {
	extraStatsJSON, err := json.Marshal(stats.ExtraStats)
	if err != nil {
		extraStatsJSON = []byte("{}")
	}

	return &UserGameStatsRow{
		UserID:     stats.UserID.UUID(),
		GameType:   string(stats.GameType),
		PlayCount:  stats.PlayCount,
		WinCount:   stats.WinCount,
		ExtraStats: extraStatsJSON,
	}, nil
}

// GameLogRow represents a database row for game_logs table
type GameLogRow struct {
	ID          uuid.UUID
	GameType    string
	RoomID      uuid.NullUUID
	StartedAt   time.Time
	EndedAt     sql.NullTime
	PlayerCount int
	Result      []byte // JSONB
	Players     []byte // JSONB
	CreatedAt   time.Time
}

// ToEntity converts DB row to domain entity
func (r *GameLogRow) ToEntity() *entity.GameLog {
	log := &entity.GameLog{
		ID:          entity.GameLogID(r.ID),
		GameType:    value.GameTypeID(r.GameType),
		StartedAt:   r.StartedAt,
		PlayerCount: r.PlayerCount,
		CreatedAt:   r.CreatedAt,
	}

	if r.RoomID.Valid {
		roomID := value.RoomID(r.RoomID.UUID)
		log.RoomID = &roomID
	}

	if r.EndedAt.Valid {
		log.EndedAt = &r.EndedAt.Time
	}

	// Parse result JSONB
	if len(r.Result) > 0 {
		var result entity.GameResult
		if err := json.Unmarshal(r.Result, &result); err == nil {
			log.Result = result
		}
	}

	// Parse players JSONB
	if len(r.Players) > 0 {
		var players []entity.GameLogPlayer
		if err := json.Unmarshal(r.Players, &players); err == nil {
			log.Players = players
		}
	}

	return log
}

// GameLogRowFromEntity creates a row from domain entity
func GameLogRowFromEntity(log *entity.GameLog) (*GameLogRow, error) {
	resultJSON, err := json.Marshal(log.Result)
	if err != nil {
		resultJSON = []byte("{}")
	}

	playersJSON, err := json.Marshal(log.Players)
	if err != nil {
		playersJSON = []byte("[]")
	}

	row := &GameLogRow{
		ID:          log.ID.UUID(),
		GameType:    string(log.GameType),
		StartedAt:   log.StartedAt,
		PlayerCount: log.PlayerCount,
		Result:      resultJSON,
		Players:     playersJSON,
		CreatedAt:   log.CreatedAt,
	}

	if log.RoomID != nil {
		row.RoomID = uuid.NullUUID{UUID: log.RoomID.UUID(), Valid: true}
	}

	if log.EndedAt != nil {
		row.EndedAt = sql.NullTime{Time: *log.EndedAt, Valid: true}
	}

	return row, nil
}
