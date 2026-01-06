package room

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/application/port"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
)

// JoinRoomUseCase handles joining a room
type JoinRoomUseCase struct {
	roomRepo repository.RoomRepository
	notifier port.RoomNotifier
}

// NewJoinRoomUseCase creates a new join room use case
func NewJoinRoomUseCase(
	roomRepo repository.RoomRepository,
	notifier port.RoomNotifier,
) *JoinRoomUseCase {
	return &JoinRoomUseCase{
		roomRepo: roomRepo,
		notifier: notifier,
	}
}

// Execute joins a user to a room
func (uc *JoinRoomUseCase) Execute(ctx context.Context, req dto.JoinRoomRequest) (*dto.JoinRoomResponse, error) {
	// Check if user is already in a room
	existingRoom, err := uc.roomRepo.FindByUserID(ctx, req.UserID)
	if err != nil && err != errors.ErrRoomNotFound {
		return nil, fmt.Errorf("failed to check existing room: %w", err)
	}
	if existingRoom != nil {
		if existingRoom.ID == req.RoomID {
			// Already in this room, return current state
			return &dto.JoinRoomResponse{
				Room: dto.RoomResponseFromEntity(existingRoom),
			}, nil
		}
		return nil, errors.ErrAlreadyInRoom
	}

	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	// Check room status
	if room.Status != value.RoomStatusWaiting {
		return nil, errors.ErrRoomNotWaiting
	}

	// Check if room is full
	if room.IsFull() {
		return nil, errors.ErrRoomFull
	}

	// Verify password if room has one
	if room.IsPrivate() {
		if !room.VerifyPassword(req.Password) {
			return nil, errors.ErrWrongPassword
		}
	}

	// Add participant to room (AddParticipant takes userID and nickname)
	if err := room.AddParticipant(req.UserID, req.Nickname); err != nil {
		return nil, err
	}

	// Save participant - we need to get the Participant struct
	participant := room.GetParticipant(req.UserID)
	if participant == nil {
		return nil, fmt.Errorf("failed to get participant after adding")
	}

	if err := uc.roomRepo.AddParticipant(ctx, req.RoomID, participant); err != nil {
		return nil, fmt.Errorf("failed to save participant: %w", err)
	}

	// Reload room to get updated state
	room, err = uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	// Notify room members
	if uc.notifier != nil {
		_ = uc.notifier.NotifyPlayerJoined(ctx, room.ID, req.UserID, req.Nickname)
	}

	return &dto.JoinRoomResponse{
		Room: dto.RoomResponseFromEntity(room),
	}, nil
}
