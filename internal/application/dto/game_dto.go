package dto

import (
	"time"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// GameTypeResponse represents game type in response
type GameTypeResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MinPlayers  int    `json:"min_players"`
	MaxPlayers  int    `json:"max_players"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"is_active"`
}

// GameTypeResponseFromEntity creates GameTypeResponse from entity
func GameTypeResponseFromEntity(gt *entity.GameType) GameTypeResponse {
	return GameTypeResponse{
		ID:          string(gt.ID),
		Name:        gt.Name,
		MinPlayers:  gt.MinPlayers,
		MaxPlayers:  gt.MaxPlayers,
		Description: gt.Description,
		IsActive:    gt.IsActive,
	}
}

// ListGameTypesResponse represents game type list response
type ListGameTypesResponse struct {
	GameTypes []GameTypeResponse `json:"game_types"`
}

// GameLogResponse represents game log in response
type GameLogResponse struct {
	ID          string               `json:"id"`
	GameType    string               `json:"game_type"`
	RoomID      string               `json:"room_id,omitempty"`
	StartedAt   time.Time            `json:"started_at"`
	EndedAt     *time.Time           `json:"ended_at,omitempty"`
	PlayerCount int                  `json:"player_count"`
	Result      GameResultResponse   `json:"result"`
	Players     []GamePlayerResponse `json:"players"`
	CreatedAt   time.Time            `json:"created_at"`
}

// GameResultResponse represents game result in response
type GameResultResponse struct {
	Rankings  []PlayerRankingResponse    `json:"rankings,omitempty"`
	Scores    map[string]int             `json:"scores,omitempty"`
	ExtraData map[string]interface{}     `json:"extra_data,omitempty"`
}

// PlayerRankingResponse represents player ranking in response
type PlayerRankingResponse struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Rank     int    `json:"rank"`
	Score    int    `json:"score,omitempty"`
}

// GamePlayerResponse represents player in game log
type GamePlayerResponse struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	IsGuest  bool   `json:"is_guest"`
}

// GameLogResponseFromEntity creates GameLogResponse from entity
func GameLogResponseFromEntity(log *entity.GameLog) GameLogResponse {
	response := GameLogResponse{
		ID:          log.ID.String(),
		GameType:    string(log.GameType),
		StartedAt:   log.StartedAt,
		EndedAt:     log.EndedAt,
		PlayerCount: log.PlayerCount,
		CreatedAt:   log.CreatedAt,
		Result: GameResultResponse{
			Scores:    log.Result.Scores,
			ExtraData: log.Result.Extra,
		},
	}

	// Convert rankings
	for _, r := range log.Result.Rankings {
		response.Result.Rankings = append(response.Result.Rankings, PlayerRankingResponse{
			UserID:   r.UserID.String(),
			Nickname: r.Nickname,
			Rank:     r.Rank,
			Score:    r.Score,
		})
	}

	if log.RoomID != nil {
		response.RoomID = log.RoomID.String()
	}

	for _, p := range log.Players {
		response.Players = append(response.Players, GamePlayerResponse{
			UserID:   p.UserID.String(),
			Nickname: p.Nickname,
			IsGuest:  p.IsGuest,
		})
	}

	return response
}

// ListGameLogsRequest represents game log list request
type ListGameLogsRequest struct {
	UserID   *value.UserID
	GameType *value.GameTypeID
	Page     int
	PageSize int
}

// ListGameLogsResponse represents game log list response
type ListGameLogsResponse struct {
	Logs       []GameLogResponse `json:"logs"`
	TotalCount int64             `json:"total_count"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// GameActionRequest represents a game action from player
type GameActionRequest struct {
	RoomID value.RoomID
	UserID value.UserID
	Action string                 `json:"action"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// GameActionResponse represents game action response
type GameActionResponse struct {
	Success   bool                   `json:"success"`
	GameState map[string]interface{} `json:"game_state,omitempty"`
	NextTurn  string                 `json:"next_turn,omitempty"`
	Message   string                 `json:"message,omitempty"`
}

// GameStateResponse represents current game state
type GameStateResponse struct {
	RoomID      string                 `json:"room_id"`
	GameType    string                 `json:"game_type"`
	Phase       string                 `json:"phase"`
	CurrentTurn string                 `json:"current_turn"`
	Players     []GamePlayerState      `json:"players"`
	PublicState map[string]interface{} `json:"public_state"`
}

// GamePlayerState represents player state in game
type GamePlayerState struct {
	UserID      string                 `json:"user_id"`
	Nickname    string                 `json:"nickname"`
	IsConnected bool                   `json:"is_connected"`
	PublicData  map[string]interface{} `json:"public_data,omitempty"`
}
