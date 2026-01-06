package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/mini-platform/api/internal/domain/value"
)

// GameLogID represents a game log's unique identifier
type GameLogID uuid.UUID

// NewGameLogID creates a new GameLogID
func NewGameLogID() GameLogID {
	return GameLogID(uuid.New())
}

// String returns string representation of GameLogID
func (id GameLogID) String() string {
	return uuid.UUID(id).String()
}

// UUID returns the underlying uuid.UUID
func (id GameLogID) UUID() uuid.UUID {
	return uuid.UUID(id)
}

// GameLog represents a completed game's log
type GameLog struct {
	ID          GameLogID
	GameType    value.GameTypeID
	RoomID      *value.RoomID
	StartedAt   time.Time
	EndedAt     *time.Time
	PlayerCount int
	Result      GameResult
	Players     []GameLogPlayer
	CreatedAt   time.Time
}

// GameResult represents the result of a game
type GameResult struct {
	Rankings []PlayerRanking        `json:"rankings"`
	Scores   map[string]int         `json:"scores,omitempty"`
	Extra    map[string]interface{} `json:"extra,omitempty"`
}

// PlayerRanking represents a player's ranking in a game
type PlayerRanking struct {
	UserID   value.UserID `json:"user_id"`
	Nickname string       `json:"nickname"`
	Rank     int          `json:"rank"`
	Score    int          `json:"score,omitempty"`
}

// GameLogPlayer represents a player in a game log
type GameLogPlayer struct {
	UserID   value.UserID `json:"user_id"`
	Nickname string       `json:"nickname"`
	IsGuest  bool         `json:"is_guest"`
}

// NewGameLog creates a new game log
func NewGameLog(gameType value.GameTypeID, roomID *value.RoomID, playerCount int, players []GameLogPlayer) *GameLog {
	now := time.Now()
	return &GameLog{
		ID:          NewGameLogID(),
		GameType:    gameType,
		RoomID:      roomID,
		StartedAt:   now,
		PlayerCount: playerCount,
		Players:     players,
		CreatedAt:   now,
	}
}

// EndGame ends the game and records the result
func (g *GameLog) EndGame(result GameResult) {
	now := time.Now()
	g.EndedAt = &now
	g.Result = result
}

// Duration returns the duration of the game
func (g *GameLog) Duration() time.Duration {
	if g.EndedAt == nil {
		return time.Since(g.StartedAt)
	}
	return g.EndedAt.Sub(g.StartedAt)
}

// IsFinished checks if the game is finished
func (g *GameLog) IsFinished() bool {
	return g.EndedAt != nil
}

// GetWinner returns the winner of the game (rank 1)
func (g *GameLog) GetWinner() *PlayerRanking {
	for _, r := range g.Result.Rankings {
		if r.Rank == 1 {
			return &r
		}
	}
	return nil
}

// GetPlayerRanking returns a specific player's ranking
func (g *GameLog) GetPlayerRanking(userID value.UserID) *PlayerRanking {
	for _, r := range g.Result.Rankings {
		if r.UserID == userID {
			return &r
		}
	}
	return nil
}

// HasPlayer checks if a player was in this game
func (g *GameLog) HasPlayer(userID value.UserID) bool {
	for _, p := range g.Players {
		if p.UserID == userID {
			return true
		}
	}
	return false
}
