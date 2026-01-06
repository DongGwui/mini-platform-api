package handler

import (
	"encoding/json"
	"net/http"

	"github.com/mini-platform/api/internal/application/dto"
	authUC "github.com/mini-platform/api/internal/application/usecase/auth"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/infrastructure/auth"
	"github.com/mini-platform/api/internal/interface/http/response"
	"github.com/mini-platform/api/internal/interface/middleware"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	oauthLoginUC   *authUC.OAuthLoginUseCase
	guestLoginUC   *authUC.GuestLoginUseCase
	refreshTokenUC *authUC.RefreshTokenUseCase
	logoutUC       *authUC.LogoutUseCase
	oauthService   *auth.OAuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(
	oauthLoginUC *authUC.OAuthLoginUseCase,
	guestLoginUC *authUC.GuestLoginUseCase,
	refreshTokenUC *authUC.RefreshTokenUseCase,
	logoutUC *authUC.LogoutUseCase,
	oauthService *auth.OAuthService,
) *AuthHandler {
	return &AuthHandler{
		oauthLoginUC:   oauthLoginUC,
		guestLoginUC:   guestLoginUC,
		refreshTokenUC: refreshTokenUC,
		logoutUC:       logoutUC,
		oauthService:   oauthService,
	}
}

// GetOAuthURL handles GET /auth/{provider}
// Returns the OAuth authorization URL for the specified provider
func (h *AuthHandler) GetOAuthURL(w http.ResponseWriter, r *http.Request) {
	providerStr := r.PathValue("provider")
	state := r.URL.Query().Get("state")

	if state == "" {
		response.BadRequest(w, "state parameter is required")
		return
	}

	provider := value.OAuthProvider(providerStr)
	if !provider.IsValid() {
		response.BadRequest(w, "invalid OAuth provider")
		return
	}

	url, err := h.oauthService.GetAuthURL(provider, state)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	response.Success(w, map[string]string{
		"url": url,
	})
}

// OAuthCallback handles GET /auth/{provider}/callback
// Exchanges the authorization code for tokens and creates/logs in the user
func (h *AuthHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	providerStr := r.PathValue("provider")
	code := r.URL.Query().Get("code")

	if code == "" {
		response.BadRequest(w, "authorization code is required")
		return
	}

	provider := value.OAuthProvider(providerStr)
	if !provider.IsValid() {
		response.BadRequest(w, "invalid OAuth provider")
		return
	}

	req := dto.OAuthLoginRequest{
		Provider: provider,
		Code:     code,
	}

	resp, err := h.oauthLoginUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// GuestLogin handles POST /auth/guest
// Creates a guest session with a temporary nickname
func (h *AuthHandler) GuestLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.GuestLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Nickname == "" {
		response.BadRequest(w, "nickname is required")
		return
	}

	resp, err := h.guestLoginUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, resp)
}

// RefreshToken handles POST /auth/refresh
// Refreshes the access token using a valid refresh token
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		response.BadRequest(w, "refresh_token is required")
		return
	}

	resp, err := h.refreshTokenUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// Logout handles POST /auth/logout
// Invalidates the current access and refresh tokens
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		response.Unauthorized(w, "not authenticated")
		return
	}

	var req dto.LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// RefreshToken is optional in body
		req.RefreshToken = ""
	}

	// Extract access token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		req.AccessToken = authHeader[7:]
	}

	err := h.logoutUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.NoContent(w)
}

// GetMe handles GET /auth/me
// Returns the current authenticated user's information
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		response.Unauthorized(w, "not authenticated")
		return
	}

	response.Success(w, map[string]interface{}{
		"userId":   claims.UserID,
		"nickname": claims.Nickname,
		"isGuest":  claims.IsGuest,
	})
}
