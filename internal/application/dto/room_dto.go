package dto

import (
	"time"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// CreateRoomRequest represents room creation request
type CreateRoomRequest struct {
	HostID     value.UserID
	HostName   string
	GameType   value.GameTypeID `json:"game_type"`
	Title      string           `json:"title"`
	Password   string           `json:"password,omitempty"`
	MaxPlayers int              `json:"max_players"`
}

// CreateRoomResponse represents room creation response
type CreateRoomResponse struct {
	Room RoomResponse `json:"room"`
}

// JoinRoomRequest represents room join request
type JoinRoomRequest struct {
	RoomID   value.RoomID
	UserID   value.UserID
	Nickname string
	Password string `json:"password,omitempty"`
}

// JoinRoomResponse represents room join response
type JoinRoomResponse struct {
	Room RoomResponse `json:"room"`
}

// LeaveRoomRequest represents room leave request
type LeaveRoomRequest struct {
	RoomID value.RoomID
	UserID value.UserID
}

// LeaveRoomResponse represents room leave response
type LeaveRoomResponse struct {
	Success     bool   `json:"success"`
	RoomDeleted bool   `json:"room_deleted,omitempty"`
	NewHostID   string `json:"new_host_id,omitempty"`
}

// SetReadyRequest represents ready status change request
type SetReadyRequest struct {
	RoomID value.RoomID
	UserID value.UserID
	Ready  bool `json:"ready"`
}

// SetReadyResponse represents ready status change response
type SetReadyResponse struct {
	Ready    bool `json:"ready"`
	CanStart bool `json:"can_start"`
}

// ListRoomsRequest represents room listing request
type ListRoomsRequest struct {
	GameType *value.GameTypeID   `json:"game_type,omitempty"`
	Status   *value.RoomStatus   `json:"status,omitempty"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

// ListRoomsResponse represents room listing response
type ListRoomsResponse struct {
	Rooms      []RoomSummaryResponse `json:"rooms"`
	TotalCount int64                 `json:"total_count"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// GetRoomRequest represents get room request
type GetRoomRequest struct {
	RoomID value.RoomID
}

// GetRoomResponse represents get room response
type GetRoomResponse struct {
	Room RoomResponse `json:"room"`
}

// RoomResponse represents full room data in response
type RoomResponse struct {
	ID           string                `json:"id"`
	GameType     string                `json:"game_type"`
	HostID       string                `json:"host_id"`
	Title        string                `json:"title"`
	HasPassword  bool                  `json:"has_password"`
	MaxPlayers   int                   `json:"max_players"`
	Status       string                `json:"status"`
	CreatedAt    time.Time             `json:"created_at"`
	Participants []ParticipantResponse `json:"participants"`
	CanStart     bool                  `json:"can_start"`
}

// RoomSummaryResponse represents room summary in list
type RoomSummaryResponse struct {
	ID              string    `json:"id"`
	GameType        string    `json:"game_type"`
	HostID          string    `json:"host_id"`
	HostNickname    string    `json:"host_nickname"`
	Title           string    `json:"title"`
	HasPassword     bool      `json:"has_password"`
	CurrentPlayers  int       `json:"current_players"`
	MaxPlayers      int       `json:"max_players"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

// ParticipantResponse represents participant data in response
type ParticipantResponse struct {
	UserID   string    `json:"user_id"`
	Nickname string    `json:"nickname"`
	IsReady  bool      `json:"is_ready"`
	IsHost   bool      `json:"is_host"`
	JoinedAt time.Time `json:"joined_at"`
}

// RoomResponseFromEntity creates RoomResponse from entity
func RoomResponseFromEntity(room *entity.Room) RoomResponse {
	response := RoomResponse{
		ID:          room.ID.String(),
		GameType:    string(room.GameType),
		HostID:      room.HostID.String(),
		Title:       room.Title,
		HasPassword: room.IsPrivate(),
		MaxPlayers:  room.MaxPlayers,
		Status:      string(room.Status),
		CreatedAt:   room.CreatedAt,
		CanStart:    room.CanStart(2), // Default minimum is 2 players
	}

	for _, p := range room.Participants {
		response.Participants = append(response.Participants, ParticipantResponse{
			UserID:   p.UserID.String(),
			Nickname: p.Nickname,
			IsReady:  p.IsReady,
			IsHost:   room.IsHost(p.UserID),
			JoinedAt: p.JoinedAt,
		})
	}

	return response
}

// RoomSummaryFromEntity creates RoomSummaryResponse from entity
func RoomSummaryFromEntity(room *entity.Room) RoomSummaryResponse {
	hostNickname := ""
	for _, p := range room.Participants {
		if room.IsHost(p.UserID) {
			hostNickname = p.Nickname
			break
		}
	}

	return RoomSummaryResponse{
		ID:             room.ID.String(),
		GameType:       string(room.GameType),
		HostID:         room.HostID.String(),
		HostNickname:   hostNickname,
		Title:          room.Title,
		HasPassword:    room.IsPrivate(),
		CurrentPlayers: room.CurrentPlayerCount(),
		MaxPlayers:     room.MaxPlayers,
		Status:         string(room.Status),
		CreatedAt:      room.CreatedAt,
	}
}

// KickPlayerRequest represents kick player request
type KickPlayerRequest struct {
	RoomID       value.RoomID
	HostID       value.UserID
	TargetUserID value.UserID
}

// TransferHostRequest represents host transfer request
type TransferHostRequest struct {
	RoomID      value.RoomID
	CurrentHost value.UserID
	NewHostID   value.UserID `json:"new_host_id"`
}

// StartGameRequest represents game start request
type StartGameRequest struct {
	RoomID value.RoomID
	HostID value.UserID
}

// StartGameResponse represents game start response
type StartGameResponse struct {
	GameLogID string `json:"game_log_id"`
	Started   bool   `json:"started"`
}
