package dto

import (
	"time"

	"github.com/mini-platform/api/internal/domain/value"
)

// OAuthLoginRequest represents OAuth login request
type OAuthLoginRequest struct {
	Provider value.OAuthProvider `json:"provider"`
	Code     string              `json:"code"`
	State    string              `json:"state"`
}

// OAuthLoginResponse represents OAuth login response
type OAuthLoginResponse struct {
	User         UserResponse  `json:"user"`
	Tokens       TokenResponse `json:"tokens"`
	IsNewUser    bool          `json:"is_new_user"`
}

// GuestLoginRequest represents guest login request
type GuestLoginRequest struct {
	Nickname string `json:"nickname"`
}

// GuestLoginResponse represents guest login response
type GuestLoginResponse struct {
	GuestID   string        `json:"guest_id"`
	Nickname  string        `json:"nickname"`
	Tokens    TokenResponse `json:"tokens"`
	ExpiresAt time.Time     `json:"expires_at"`
}

// RefreshTokenRequest represents token refresh request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// TokenResponse represents token pair response
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// LogoutRequest represents logout request
type LogoutRequest struct {
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	LogoutAll    bool   `json:"logout_all,omitempty"`
}

// OAuthURLRequest represents request for OAuth URL
type OAuthURLRequest struct {
	Provider    value.OAuthProvider `json:"provider"`
	RedirectURI string              `json:"redirect_uri,omitempty"`
}

// OAuthURLResponse represents OAuth authorization URL
type OAuthURLResponse struct {
	URL   string `json:"url"`
	State string `json:"state"`
}

// AuthContext represents authenticated user context
type AuthContext struct {
	UserID   *value.UserID
	GuestID  *value.GuestSessionID
	IsGuest  bool
	Nickname string
	TokenID  string
}

// GetIdentifier returns user or guest ID as string
func (c *AuthContext) GetIdentifier() string {
	if c.IsGuest && c.GuestID != nil {
		return c.GuestID.String()
	}
	if c.UserID != nil {
		return c.UserID.String()
	}
	return ""
}
