package router

import (
	"net/http"

	"github.com/mini-platform/api/internal/interface/http/handler"
	"github.com/mini-platform/api/internal/interface/http/response"
	"github.com/mini-platform/api/internal/interface/middleware"
)

// Config holds router configuration
type Config struct {
	AuthHandler *handler.AuthHandler
	UserHandler *handler.UserHandler
	RoomHandler *handler.RoomHandler
	AuthMW      *middleware.AuthMiddleware
}

// New creates a new HTTP router with all routes configured
func New(cfg Config) http.Handler {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, map[string]string{"status": "ok"})
	})

	// Auth routes (public)
	mux.HandleFunc("GET /api/v1/auth/{provider}", cfg.AuthHandler.GetOAuthURL)
	mux.HandleFunc("GET /api/v1/auth/{provider}/callback", cfg.AuthHandler.OAuthCallback)
	mux.HandleFunc("POST /api/v1/auth/guest", cfg.AuthHandler.GuestLogin)
	mux.HandleFunc("POST /api/v1/auth/refresh", cfg.AuthHandler.RefreshToken)

	// Auth routes (protected)
	mux.Handle("POST /api/v1/auth/logout", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.AuthHandler.Logout)))
	mux.Handle("GET /api/v1/auth/me", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.AuthHandler.GetMe)))

	// User routes (protected)
	mux.Handle("GET /api/v1/users/me", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.UserHandler.GetMyProfile)))
	mux.Handle("PATCH /api/v1/users/me", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.UserHandler.UpdateProfile)))
	mux.Handle("GET /api/v1/users/me/stats", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.UserHandler.GetMyStats)))

	// User routes (public)
	mux.HandleFunc("GET /api/v1/users/{id}", cfg.UserHandler.GetProfile)
	mux.HandleFunc("GET /api/v1/users/{id}/stats", cfg.UserHandler.GetUserStats)

	// Room routes (public)
	mux.HandleFunc("GET /api/v1/rooms", cfg.RoomHandler.ListRooms)
	mux.HandleFunc("GET /api/v1/rooms/{id}", cfg.RoomHandler.GetRoom)

	// Room routes (protected)
	mux.Handle("POST /api/v1/rooms", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.CreateRoom)))
	mux.Handle("POST /api/v1/rooms/{id}/join", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.JoinRoom)))
	mux.Handle("POST /api/v1/rooms/{id}/leave", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.LeaveRoom)))
	mux.Handle("POST /api/v1/rooms/{id}/ready", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.SetReady)))
	mux.Handle("POST /api/v1/rooms/{id}/start", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.StartGame)))
	mux.Handle("POST /api/v1/rooms/{id}/transfer-host", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.TransferHost)))
	mux.Handle("POST /api/v1/rooms/{id}/kick", cfg.AuthMW.Authenticate(http.HandlerFunc(cfg.RoomHandler.KickPlayer)))

	// Apply global middleware
	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.Recovery(h)
	h = middleware.RequestID(h)
	h = middleware.CORSDefault()(h)

	return h
}
