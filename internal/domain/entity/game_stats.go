package entity

import "github.com/mini-platform/api/internal/domain/value"

// UserGameStats represents a user's statistics for a specific game type
type UserGameStats struct {
	UserID     value.UserID
	GameType   value.GameTypeID
	PlayCount  int
	WinCount   int
	ExtraStats map[string]interface{}
}

// NewUserGameStats creates new user game stats
func NewUserGameStats(userID value.UserID, gameType value.GameTypeID) *UserGameStats {
	return &UserGameStats{
		UserID:     userID,
		GameType:   gameType,
		PlayCount:  0,
		WinCount:   0,
		ExtraStats: make(map[string]interface{}),
	}
}

// WinRate calculates the win rate as a percentage
func (s *UserGameStats) WinRate() float64 {
	if s.PlayCount == 0 {
		return 0
	}
	return float64(s.WinCount) / float64(s.PlayCount) * 100
}

// WinRatio calculates the win ratio (0.0 to 1.0)
func (s *UserGameStats) WinRatio() float64 {
	if s.PlayCount == 0 {
		return 0
	}
	return float64(s.WinCount) / float64(s.PlayCount)
}

// RecordGame records a game result
func (s *UserGameStats) RecordGame(won bool) {
	s.PlayCount++
	if won {
		s.WinCount++
	}
}

// RecordWin records a win
func (s *UserGameStats) RecordWin() {
	s.PlayCount++
	s.WinCount++
}

// RecordLoss records a loss
func (s *UserGameStats) RecordLoss() {
	s.PlayCount++
}

// SetExtraStat sets an extra stat value
func (s *UserGameStats) SetExtraStat(key string, value interface{}) {
	if s.ExtraStats == nil {
		s.ExtraStats = make(map[string]interface{})
	}
	s.ExtraStats[key] = value
}

// GetExtraStat gets an extra stat value
func (s *UserGameStats) GetExtraStat(key string) (interface{}, bool) {
	if s.ExtraStats == nil {
		return nil, false
	}
	val, ok := s.ExtraStats[key]
	return val, ok
}

// IncrementExtraStat increments a numeric extra stat
func (s *UserGameStats) IncrementExtraStat(key string, delta int) {
	if s.ExtraStats == nil {
		s.ExtraStats = make(map[string]interface{})
	}

	current, ok := s.ExtraStats[key]
	if !ok {
		s.ExtraStats[key] = delta
		return
	}

	switch v := current.(type) {
	case int:
		s.ExtraStats[key] = v + delta
	case float64:
		s.ExtraStats[key] = v + float64(delta)
	default:
		s.ExtraStats[key] = delta
	}
}
