package dto

import (
	"time"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// UserResponse represents user data in response
type UserResponse struct {
	ID            string               `json:"id"`
	Nickname      string               `json:"nickname"`
	ProfileImage  string               `json:"profile_image,omitempty"`
	Status        string               `json:"status"`
	CreatedAt     time.Time            `json:"created_at"`
	LastLoginAt   *time.Time           `json:"last_login_at,omitempty"`
	OAuthAccounts []OAuthAccountResponse `json:"oauth_accounts,omitempty"`
}

// OAuthAccountResponse represents OAuth account in response
type OAuthAccountResponse struct {
	ID        string `json:"id"`
	Provider  string `json:"provider"`
	Email     string `json:"email,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// UserResponseFromEntity creates UserResponse from entity
func UserResponseFromEntity(user *entity.User) UserResponse {
	profileImage := ""
	if user.ProfileImage != nil {
		profileImage = *user.ProfileImage
	}

	response := UserResponse{
		ID:           user.ID.String(),
		Nickname:     user.Nickname,
		ProfileImage: profileImage,
		Status:       string(user.Status),
		CreatedAt:    user.CreatedAt,
		LastLoginAt:  user.LastLoginAt,
	}

	for _, acc := range user.OAuthAccounts {
		email := ""
		if acc.ProviderEmail != nil {
			email = *acc.ProviderEmail
		}
		response.OAuthAccounts = append(response.OAuthAccounts, OAuthAccountResponse{
			ID:        acc.ID.String(),
			Provider:  string(acc.Provider),
			Email:     email,
			CreatedAt: acc.CreatedAt,
		})
	}

	return response
}

// GetProfileRequest represents get profile request
type GetProfileRequest struct {
	UserID value.UserID
}

// GetProfileResponse represents get profile response
type GetProfileResponse struct {
	User UserResponse `json:"user"`
}

// UpdateProfileRequest represents update profile request
type UpdateProfileRequest struct {
	UserID       value.UserID
	Nickname     *string `json:"nickname,omitempty"`
	ProfileImage *string `json:"profile_image,omitempty"`
}

// UpdateProfileResponse represents update profile response
type UpdateProfileResponse struct {
	User UserResponse `json:"user"`
}

// GetUserStatsRequest represents get user stats request
type GetUserStatsRequest struct {
	UserID   value.UserID
	GameType *value.GameTypeID
}

// UserGameStatsResponse represents user game stats in response
type UserGameStatsResponse struct {
	GameType   string                 `json:"game_type"`
	PlayCount  int                    `json:"play_count"`
	WinCount   int                    `json:"win_count"`
	WinRate    float64                `json:"win_rate"`
	ExtraStats map[string]interface{} `json:"extra_stats,omitempty"`
}

// GetUserStatsResponse represents get user stats response
type GetUserStatsResponse struct {
	UserID string                  `json:"user_id"`
	Stats  []UserGameStatsResponse `json:"stats"`
}

// UserGameStatsResponseFromEntity creates response from entity
func UserGameStatsResponseFromEntity(stats *entity.UserGameStats) UserGameStatsResponse {
	winRate := 0.0
	if stats.PlayCount > 0 {
		winRate = float64(stats.WinCount) / float64(stats.PlayCount) * 100
	}

	return UserGameStatsResponse{
		GameType:   string(stats.GameType),
		PlayCount:  stats.PlayCount,
		WinCount:   stats.WinCount,
		WinRate:    winRate,
		ExtraStats: stats.ExtraStats,
	}
}

// LinkOAuthRequest represents OAuth account linking request
type LinkOAuthRequest struct {
	UserID   value.UserID
	Provider value.OAuthProvider
	Code     string
}

// UnlinkOAuthRequest represents OAuth account unlinking request
type UnlinkOAuthRequest struct {
	UserID    value.UserID
	AccountID value.OAuthAccountID
}
