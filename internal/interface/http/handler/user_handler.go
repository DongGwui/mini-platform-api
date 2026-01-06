package handler

import (
	"encoding/json"
	"net/http"

	"github.com/mini-platform/api/internal/application/dto"
	userUC "github.com/mini-platform/api/internal/application/usecase/user"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/interface/http/response"
	"github.com/mini-platform/api/internal/interface/middleware"
)

// UserHandler handles user endpoints
type UserHandler struct {
	getProfileUC    *userUC.GetProfileUseCase
	updateProfileUC *userUC.UpdateProfileUseCase
	getStatsUC      *userUC.GetStatsUseCase
}

// NewUserHandler creates a new user handler
func NewUserHandler(
	getProfileUC *userUC.GetProfileUseCase,
	updateProfileUC *userUC.UpdateProfileUseCase,
	getStatsUC *userUC.GetStatsUseCase,
) *UserHandler {
	return &UserHandler{
		getProfileUC:    getProfileUC,
		updateProfileUC: updateProfileUC,
		getStatsUC:      getStatsUC,
	}
}

// GetProfile handles GET /users/{id}
// Returns the profile of a specific user
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("id")
	if userIDStr == "" {
		response.BadRequest(w, "user id is required")
		return
	}

	userID, err := value.ParseUserID(userIDStr)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.GetProfileRequest{
		UserID: userID,
	}

	resp, err := h.getProfileUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// GetMyProfile handles GET /users/me
// Returns the profile of the currently authenticated user
func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r.Context())
	if userIDStr == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	userID, err := value.ParseUserID(userIDStr)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.GetProfileRequest{
		UserID: userID,
	}

	resp, err := h.getProfileUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// UpdateProfile handles PATCH /users/me
// Updates the profile of the currently authenticated user
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r.Context())
	if userIDStr == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	// Check if user is a guest
	if middleware.IsGuest(r.Context()) {
		response.Forbidden(w, "guests cannot update profile")
		return
	}

	userID, err := value.ParseUserID(userIDStr)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	var req dto.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	req.UserID = userID

	resp, err := h.updateProfileUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// GetMyStats handles GET /users/me/stats
// Returns the game statistics of the currently authenticated user
func (h *UserHandler) GetMyStats(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r.Context())
	if userIDStr == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	userID, err := value.ParseUserID(userIDStr)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.GetUserStatsRequest{
		UserID: userID,
	}

	resp, err := h.getStatsUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// GetUserStats handles GET /users/{id}/stats
// Returns the game statistics of a specific user
func (h *UserHandler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("id")
	if userIDStr == "" {
		response.BadRequest(w, "user id is required")
		return
	}

	userID, err := value.ParseUserID(userIDStr)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.GetUserStatsRequest{
		UserID: userID,
	}

	resp, err := h.getStatsUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}
