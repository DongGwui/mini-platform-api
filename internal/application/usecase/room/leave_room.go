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

// LeaveRoomUseCase handles leaving a room
type LeaveRoomUseCase struct {
	roomRepo repository.RoomRepository
	notifier port.RoomNotifier
}

// NewLeaveRoomUseCase creates a new leave room use case
func NewLeaveRoomUseCase(
	roomRepo repository.RoomRepository,
	notifier port.RoomNotifier,
) *LeaveRoomUseCase {
	return &LeaveRoomUseCase{
		roomRepo: roomRepo,
		notifier: notifier,
	}
}

// Execute removes a user from a room
func (uc *LeaveRoomUseCase) Execute(ctx context.Context, req dto.LeaveRoomRequest) (*dto.LeaveRoomResponse, error) {
	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	// Check if user is in the room
	participant := room.GetParticipant(req.UserID)
	if participant == nil {
		return nil, errors.ErrNotInRoom
	}

	nickname := participant.Nickname
	isHost := room.IsHost(req.UserID)

	// Remove participant from room entity
	if err := room.RemoveParticipant(req.UserID); err != nil {
		return nil, err
	}

	// Check if room is now empty
	if room.CurrentPlayerCount() == 0 {
		// Delete the room
		if err := uc.roomRepo.Delete(ctx, req.RoomID); err != nil {
			return nil, fmt.Errorf("failed to delete room: %w", err)
		}

		// Notify room closed
		if uc.notifier != nil {
			_ = uc.notifier.NotifyRoomClosed(ctx, room.ID, "all players left")
		}

		return &dto.LeaveRoomResponse{
			Success:     true,
			RoomDeleted: true,
		}, nil
	}

	// Remove participant from database
	if err := uc.roomRepo.RemoveParticipant(ctx, req.RoomID, req.UserID); err != nil {
		return nil, fmt.Errorf("failed to remove participant: %w", err)
	}

	// If host left, transfer to next participant
	var newHostID string
	if isHost {
		// Get remaining participants and pick the first one (by join order)
		newHost := room.Participants[0]
		if err := uc.roomRepo.TransferHost(ctx, req.RoomID, newHost.UserID); err != nil {
			return nil, fmt.Errorf("failed to transfer host: %w", err)
		}
		newHostID = newHost.UserID.String()

		// Notify about host change
		if uc.notifier != nil {
			_ = uc.notifier.NotifyHostChanged(ctx, room.ID, newHost.UserID)
		}
	}

	// Notify room members about player leaving
	if uc.notifier != nil {
		_ = uc.notifier.NotifyPlayerLeft(ctx, room.ID, req.UserID, nickname)
	}

	return &dto.LeaveRoomResponse{
		Success:     true,
		RoomDeleted: false,
		NewHostID:   newHostID,
	}, nil
}

// KickPlayerUseCase handles kicking a player from a room
type KickPlayerUseCase struct {
	roomRepo repository.RoomRepository
	notifier port.RoomNotifier
}

// NewKickPlayerUseCase creates a new kick player use case
func NewKickPlayerUseCase(
	roomRepo repository.RoomRepository,
	notifier port.RoomNotifier,
) *KickPlayerUseCase {
	return &KickPlayerUseCase{
		roomRepo: roomRepo,
		notifier: notifier,
	}
}

// Execute kicks a player from a room
func (uc *KickPlayerUseCase) Execute(ctx context.Context, req dto.KickPlayerRequest) error {
	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return err
	}

	// Verify the requester is the host
	if !room.IsHost(req.HostID) {
		return errors.ErrNotRoomHost
	}

	// Check room status
	if room.Status != value.RoomStatusWaiting {
		return errors.ErrRoomNotWaiting
	}

	// Cannot kick yourself
	if req.HostID == req.TargetUserID {
		return fmt.Errorf("cannot kick yourself")
	}

	// Check if target is in the room
	target := room.GetParticipant(req.TargetUserID)
	if target == nil {
		return errors.ErrNotInRoom
	}

	nickname := target.Nickname

	// Remove participant
	if err := uc.roomRepo.RemoveParticipant(ctx, req.RoomID, req.TargetUserID); err != nil {
		return fmt.Errorf("failed to kick player: %w", err)
	}

	// Notify room members
	if uc.notifier != nil {
		_ = uc.notifier.NotifyPlayerKicked(ctx, room.ID, req.TargetUserID, nickname)
	}

	return nil
}
