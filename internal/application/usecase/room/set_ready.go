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

// SetReadyUseCase handles setting ready status
type SetReadyUseCase struct {
	roomRepo repository.RoomRepository
	notifier port.RoomNotifier
}

// NewSetReadyUseCase creates a new set ready use case
func NewSetReadyUseCase(
	roomRepo repository.RoomRepository,
	notifier port.RoomNotifier,
) *SetReadyUseCase {
	return &SetReadyUseCase{
		roomRepo: roomRepo,
		notifier: notifier,
	}
}

// Execute sets a player's ready status
func (uc *SetReadyUseCase) Execute(ctx context.Context, req dto.SetReadyRequest) (*dto.SetReadyResponse, error) {
	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	// Check room status
	if room.Status != value.RoomStatusWaiting {
		return nil, errors.ErrRoomNotWaiting
	}

	// Check if user is in the room
	if room.GetParticipant(req.UserID) == nil {
		return nil, errors.ErrNotInRoom
	}

	// Set ready status in entity
	if err := room.SetParticipantReady(req.UserID, req.Ready); err != nil {
		return nil, err
	}

	// Update in database
	if err := uc.roomRepo.UpdateParticipantReady(ctx, req.RoomID, req.UserID, req.Ready); err != nil {
		return nil, fmt.Errorf("failed to update ready status: %w", err)
	}

	// Notify room members
	if uc.notifier != nil {
		_ = uc.notifier.NotifyReadyChanged(ctx, room.ID, req.UserID, req.Ready)
	}

	return &dto.SetReadyResponse{
		Ready:    req.Ready,
		CanStart: room.CanStart(2), // Default minimum 2 players
	}, nil
}

// TransferHostUseCase handles transferring host to another player
type TransferHostUseCase struct {
	roomRepo repository.RoomRepository
	notifier port.RoomNotifier
}

// NewTransferHostUseCase creates a new transfer host use case
func NewTransferHostUseCase(
	roomRepo repository.RoomRepository,
	notifier port.RoomNotifier,
) *TransferHostUseCase {
	return &TransferHostUseCase{
		roomRepo: roomRepo,
		notifier: notifier,
	}
}

// Execute transfers host to another player
func (uc *TransferHostUseCase) Execute(ctx context.Context, req dto.TransferHostRequest) error {
	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return err
	}

	// Verify requester is current host
	if !room.IsHost(req.CurrentHost) {
		return errors.ErrNotRoomHost
	}

	// Check room status
	if room.Status != value.RoomStatusWaiting {
		return errors.ErrRoomNotWaiting
	}

	// Check if new host is in the room
	if room.GetParticipant(req.NewHostID) == nil {
		return errors.ErrNotInRoom
	}

	// Cannot transfer to self
	if req.CurrentHost == req.NewHostID {
		return fmt.Errorf("cannot transfer host to yourself")
	}

	// Transfer host
	if err := uc.roomRepo.TransferHost(ctx, req.RoomID, req.NewHostID); err != nil {
		return fmt.Errorf("failed to transfer host: %w", err)
	}

	// Notify room members
	if uc.notifier != nil {
		_ = uc.notifier.NotifyHostChanged(ctx, room.ID, req.NewHostID)
	}

	return nil
}
