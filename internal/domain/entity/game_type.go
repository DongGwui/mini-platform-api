package entity

import "github.com/mini-platform/api/internal/domain/value"

// GameType represents a type of game available on the platform
type GameType struct {
	ID          value.GameTypeID
	Name        string
	MinPlayers  int
	MaxPlayers  int
	Description string
	IsActive    bool
}

// NewGameType creates a new game type
func NewGameType(id value.GameTypeID, name string, minPlayers, maxPlayers int, description string, isActive bool) *GameType {
	return &GameType{
		ID:          id,
		Name:        name,
		MinPlayers:  minPlayers,
		MaxPlayers:  maxPlayers,
		Description: description,
		IsActive:    isActive,
	}
}

// ValidatePlayerCount checks if the player count is valid for this game type
func (g *GameType) ValidatePlayerCount(count int) bool {
	return count >= g.MinPlayers && count <= g.MaxPlayers
}

// CanPlay checks if the game can be played (is active)
func (g *GameType) CanPlay() bool {
	return g.IsActive
}

// DefaultGameTypes returns the default game types
func DefaultGameTypes() []*GameType {
	return []*GameType{
		{
			ID:          value.GameTypeDalmuti,
			Name:        "달무티",
			MinPlayers:  4,
			MaxPlayers:  8,
			Description: "계급 카드 게임",
			IsActive:    true,
		},
		{
			ID:          value.GameTypeLoveLetter,
			Name:        "러브레터",
			MinPlayers:  2,
			MaxPlayers:  4,
			Description: "추리 카드 게임",
			IsActive:    false,
		},
		{
			ID:          value.GameTypeBang,
			Name:        "뱅",
			MinPlayers:  4,
			MaxPlayers:  7,
			Description: "서부 정체 숨김 게임",
			IsActive:    false,
		},
		{
			ID:          value.GameTypeDobble,
			Name:        "도블",
			MinPlayers:  2,
			MaxPlayers:  8,
			Description: "실시간 심볼 찾기",
			IsActive:    false,
		},
		{
			ID:          value.GameTypeBlitz,
			Name:        "블리츠",
			MinPlayers:  2,
			MaxPlayers:  4,
			Description: "실시간 카드 매칭",
			IsActive:    false,
		},
	}
}
