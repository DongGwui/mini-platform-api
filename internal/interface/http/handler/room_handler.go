package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/mini-platform/api/internal/application/dto"
	roomUC "github.com/mini-platform/api/internal/application/usecase/room"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/interface/http/response"
	"github.com/mini-platform/api/internal/interface/middleware"
)

// RoomHandler handles room endpoints
type RoomHandler struct {
	createRoomUC    *roomUC.CreateRoomUseCase
	joinRoomUC      *roomUC.JoinRoomUseCase
	leaveRoomUC     *roomUC.LeaveRoomUseCase
	listRoomsUC     *roomUC.ListRoomsUseCase
	getRoomUC       *roomUC.GetRoomUseCase
	setReadyUC      *roomUC.SetReadyUseCase
	startGameUC     *roomUC.StartGameUseCase
	transferHostUC  *roomUC.TransferHostUseCase
	kickPlayerUC    *roomUC.KickPlayerUseCase
}

// NewRoomHandler creates a new room handler
func NewRoomHandler(
	createRoomUC *roomUC.CreateRoomUseCase,
	joinRoomUC *roomUC.JoinRoomUseCase,
	leaveRoomUC *roomUC.LeaveRoomUseCase,
	listRoomsUC *roomUC.ListRoomsUseCase,
	getRoomUC *roomUC.GetRoomUseCase,
	setReadyUC *roomUC.SetReadyUseCase,
	startGameUC *roomUC.StartGameUseCase,
	transferHostUC *roomUC.TransferHostUseCase,
	kickPlayerUC *roomUC.KickPlayerUseCase,
) *RoomHandler {
	return &RoomHandler{
		createRoomUC:    createRoomUC,
		joinRoomUC:      joinRoomUC,
		leaveRoomUC:     leaveRoomUC,
		listRoomsUC:     listRoomsUC,
		getRoomUC:       getRoomUC,
		setReadyUC:      setReadyUC,
		startGameUC:     startGameUC,
		transferHostUC:  transferHostUC,
		kickPlayerUC:    kickPlayerUC,
	}
}

// CreateRoom handles POST /rooms
// Creates a new game room
func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	var req dto.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req.HostID = uid
	req.HostName = middleware.GetNickname(r.Context())

	resp, err := h.createRoomUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, resp)
}

// ListRooms handles GET /rooms
// Returns a list of available rooms with optional filters
func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	req := dto.ListRoomsRequest{
		Page:     page,
		PageSize: pageSize,
	}

	// Parse optional filters
	if gameType := query.Get("gameType"); gameType != "" {
		gt := value.GameTypeID(gameType)
		req.GameType = &gt
	}
	if status := query.Get("status"); status != "" {
		s := value.RoomStatus(status)
		req.Status = &s
	}

	resp, err := h.listRoomsUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.WithMeta(w, resp.Rooms, response.Meta{
		Page:       page,
		Limit:      pageSize,
		Total:      resp.TotalCount,
		TotalPages: resp.TotalPages,
	})
}

// GetRoom handles GET /rooms/{id}
// Returns details of a specific room
func (h *RoomHandler) GetRoom(w http.ResponseWriter, r *http.Request) {
	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	req := dto.GetRoomRequest{
		RoomID: roomID,
	}

	resp, err := h.getRoomUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// JoinRoom handles POST /rooms/{id}/join
// Joins an existing room
func (h *RoomHandler) JoinRoom(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	var body struct {
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	req := dto.JoinRoomRequest{
		RoomID:   roomID,
		UserID:   uid,
		Nickname: middleware.GetNickname(r.Context()),
		Password: body.Password,
	}

	resp, err := h.joinRoomUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// LeaveRoom handles POST /rooms/{id}/leave
// Leaves the current room
func (h *RoomHandler) LeaveRoom(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.LeaveRoomRequest{
		RoomID: roomID,
		UserID: uid,
	}

	resp, err := h.leaveRoomUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// SetReady handles POST /rooms/{id}/ready
// Sets the ready status of the current player
func (h *RoomHandler) SetReady(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	var body struct {
		Ready bool `json:"ready"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	req := dto.SetReadyRequest{
		RoomID: roomID,
		UserID: uid,
		Ready:  body.Ready,
	}

	resp, err := h.setReadyUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// StartGame handles POST /rooms/{id}/start
// Starts the game (host only)
func (h *RoomHandler) StartGame(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	req := dto.StartGameRequest{
		RoomID: roomID,
		HostID: uid,
	}

	resp, err := h.startGameUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Success(w, resp)
}

// TransferHost handles POST /rooms/{id}/transfer-host
// Transfers host to another player (host only)
func (h *RoomHandler) TransferHost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	var body struct {
		NewHostID string `json:"newHostId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	newHostID, err := value.ParseUserID(body.NewHostID)
	if err != nil {
		response.BadRequest(w, "invalid new host id")
		return
	}

	req := dto.TransferHostRequest{
		RoomID:      roomID,
		CurrentHost: uid,
		NewHostID:   newHostID,
	}

	err = h.transferHostUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.NoContent(w)
}

// KickPlayer handles POST /rooms/{id}/kick
// Kicks a player from the room (host only)
func (h *RoomHandler) KickPlayer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	roomIDStr := r.PathValue("id")
	if roomIDStr == "" {
		response.BadRequest(w, "room id is required")
		return
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		response.BadRequest(w, "invalid room id")
		return
	}

	uid, err := value.ParseUserID(userID)
	if err != nil {
		response.BadRequest(w, "invalid user id")
		return
	}

	var body struct {
		TargetUserID string `json:"targetUserId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	targetID, err := value.ParseUserID(body.TargetUserID)
	if err != nil {
		response.BadRequest(w, "invalid target user id")
		return
	}

	req := dto.KickPlayerRequest{
		RoomID:       roomID,
		HostID:       uid,
		TargetUserID: targetID,
	}

	err = h.kickPlayerUC.Execute(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.NoContent(w)
}
