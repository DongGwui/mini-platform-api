package room

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/application/port"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/shared/errors"
)

// CreateRoomUseCase handles room creation
type CreateRoomUseCase struct {
	roomRepo     repository.RoomRepository
	gameTypeRepo repository.GameTypeRepository
	notifier     port.RoomNotifier
}

// NewCreateRoomUseCase creates a new create room use case
func NewCreateRoomUseCase(
	roomRepo repository.RoomRepository,
	gameTypeRepo repository.GameTypeRepository,
	notifier port.RoomNotifier,
) *CreateRoomUseCase {
	return &CreateRoomUseCase{
		roomRepo:     roomRepo,
		gameTypeRepo: gameTypeRepo,
		notifier:     notifier,
	}
}

// Execute creates a new room
func (uc *CreateRoomUseCase) Execute(ctx context.Context, req dto.CreateRoomRequest) (*dto.CreateRoomResponse, error) {
	// Check if user is already in a room
	existingRoom, err := uc.roomRepo.FindByUserID(ctx, req.HostID)
	if err != nil && err != errors.ErrRoomNotFound {
		return nil, fmt.Errorf("failed to check existing room: %w", err)
	}
	if existingRoom != nil {
		return nil, errors.ErrAlreadyInRoom
	}

	// Validate game type exists and is active
	gameType, err := uc.gameTypeRepo.FindByID(ctx, req.GameType)
	if err != nil {
		return nil, fmt.Errorf("invalid game type: %w", err)
	}
	if !gameType.IsActive {
		return nil, fmt.Errorf("game type is not active")
	}

	// Validate max players is within game type limits
	if req.MaxPlayers < gameType.MinPlayers || req.MaxPlayers > gameType.MaxPlayers {
		return nil, fmt.Errorf("max players must be between %d and %d for %s",
			gameType.MinPlayers, gameType.MaxPlayers, gameType.Name)
	}

	// Create room (correct parameter order: gameType, hostID, title, maxPlayers)
	room, err := entity.NewRoom(req.GameType, req.HostID, req.Title, req.MaxPlayers)
	if err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}

	// Set password if provided
	if req.Password != "" {
		if err := room.SetPassword(req.Password); err != nil {
			return nil, fmt.Errorf("failed to set password: %w", err)
		}
	}

	// Add host as first participant (AddParticipant takes userID and nickname)
	if err := room.AddParticipant(req.HostID, req.HostName); err != nil {
		return nil, fmt.Errorf("failed to add host as participant: %w", err)
	}

	// Save room
	if err := uc.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to save room: %w", err)
	}

	// Notify about room creation (for lobby list updates)
	if uc.notifier != nil {
		_ = uc.notifier.NotifyRoomCreated(ctx, room.ID)
	}

	return &dto.CreateRoomResponse{
		Room: dto.RoomResponseFromEntity(room),
	}, nil
}
