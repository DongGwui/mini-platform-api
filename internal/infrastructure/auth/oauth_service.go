package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/mini-platform/api/internal/domain/value"
)

// OAuthUserInfo represents user info from OAuth provider
type OAuthUserInfo struct {
	Provider      value.OAuthProvider
	ProviderID    string
	Email         string
	Name          string
	ProfileImage  string
}

// OAuthConfig holds OAuth configuration for multiple providers
type OAuthConfig struct {
	Google  ProviderConfig
	Discord ProviderConfig
}

// ProviderConfig holds configuration for a single OAuth provider
type ProviderConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// OAuthService handles OAuth authentication
type OAuthService struct {
	configs map[value.OAuthProvider]*oauth2.Config
}

// NewOAuthService creates a new OAuth service
func NewOAuthService(config OAuthConfig) *OAuthService {
	service := &OAuthService{
		configs: make(map[value.OAuthProvider]*oauth2.Config),
	}

	// Google OAuth config
	if config.Google.ClientID != "" {
		service.configs[value.OAuthProviderGoogle] = &oauth2.Config{
			ClientID:     config.Google.ClientID,
			ClientSecret: config.Google.ClientSecret,
			RedirectURL:  config.Google.RedirectURL,
			Scopes:       config.Google.Scopes,
			Endpoint:     google.Endpoint,
		}
		if len(config.Google.Scopes) == 0 {
			service.configs[value.OAuthProviderGoogle].Scopes = []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			}
		}
	}

	// Discord OAuth config
	if config.Discord.ClientID != "" {
		service.configs[value.OAuthProviderDiscord] = &oauth2.Config{
			ClientID:     config.Discord.ClientID,
			ClientSecret: config.Discord.ClientSecret,
			RedirectURL:  config.Discord.RedirectURL,
			Scopes:       config.Discord.Scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/api/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
		}
		if len(config.Discord.Scopes) == 0 {
			service.configs[value.OAuthProviderDiscord].Scopes = []string{"identify", "email"}
		}
	}

	return service
}

// GetAuthURL returns the OAuth authorization URL for a provider
func (s *OAuthService) GetAuthURL(provider value.OAuthProvider, state string) (string, error) {
	config, ok := s.configs[provider]
	if !ok {
		return "", fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	return config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// ExchangeCode exchanges an authorization code for user info
func (s *OAuthService) ExchangeCode(ctx context.Context, provider value.OAuthProvider, code string) (*OAuthUserInfo, error) {
	config, ok := s.configs[provider]
	if !ok {
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	token, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	return s.fetchUserInfo(ctx, provider, token)
}

// ValidateToken validates an OAuth token and returns user info
func (s *OAuthService) ValidateToken(ctx context.Context, provider value.OAuthProvider, accessToken string) (*OAuthUserInfo, error) {
	token := &oauth2.Token{AccessToken: accessToken}
	return s.fetchUserInfo(ctx, provider, token)
}

// IsProviderSupported checks if a provider is configured
func (s *OAuthService) IsProviderSupported(provider value.OAuthProvider) bool {
	_, ok := s.configs[provider]
	return ok
}

// GetSupportedProviders returns list of configured providers
func (s *OAuthService) GetSupportedProviders() []value.OAuthProvider {
	providers := make([]value.OAuthProvider, 0, len(s.configs))
	for provider := range s.configs {
		providers = append(providers, provider)
	}
	return providers
}

// Internal methods

func (s *OAuthService) fetchUserInfo(ctx context.Context, provider value.OAuthProvider, token *oauth2.Token) (*OAuthUserInfo, error) {
	switch provider {
	case value.OAuthProviderGoogle:
		return s.fetchGoogleUserInfo(ctx, token)
	case value.OAuthProviderDiscord:
		return s.fetchDiscordUserInfo(ctx, token)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

func (s *OAuthService) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*OAuthUserInfo, error) {
	config := s.configs[value.OAuthProviderGoogle]
	client := config.Client(ctx, token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user info: status %d, body: %s", resp.StatusCode, body)
	}

	var googleUser struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		VerifiedEmail bool   `json:"verified_email"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &OAuthUserInfo{
		Provider:     value.OAuthProviderGoogle,
		ProviderID:   googleUser.ID,
		Email:        googleUser.Email,
		Name:         googleUser.Name,
		ProfileImage: googleUser.Picture,
	}, nil
}

func (s *OAuthService) fetchDiscordUserInfo(ctx context.Context, token *oauth2.Token) (*OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://discord.com/api/users/@me", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user info: status %d, body: %s", resp.StatusCode, body)
	}

	var discordUser struct {
		ID            string `json:"id"`
		Username      string `json:"username"`
		Discriminator string `json:"discriminator"`
		Email         string `json:"email"`
		Avatar        string `json:"avatar"`
		GlobalName    string `json:"global_name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&discordUser); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	// Build profile image URL
	var profileImage string
	if discordUser.Avatar != "" {
		profileImage = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", discordUser.ID, discordUser.Avatar)
	}

	// Use global name if available, otherwise username
	name := discordUser.GlobalName
	if name == "" {
		name = discordUser.Username
	}

	return &OAuthUserInfo{
		Provider:     value.OAuthProviderDiscord,
		ProviderID:   discordUser.ID,
		Email:        discordUser.Email,
		Name:         name,
		ProfileImage: profileImage,
	}, nil
}

// StateGenerator generates and validates OAuth state tokens
type StateGenerator struct {
	secretKey string
}

// NewStateGenerator creates a new state generator
func NewStateGenerator(secretKey string) *StateGenerator {
	return &StateGenerator{secretKey: secretKey}
}

// Generate creates a new state token
func (g *StateGenerator) Generate() (string, error) {
	tokenID, err := generateTokenID()
	if err != nil {
		return "", err
	}
	return tokenID, nil
}
