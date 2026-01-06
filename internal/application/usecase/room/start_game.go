package room

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/application/port"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
)

const defaultMinPlayers = 2

// StartGameUseCase handles starting a game
type StartGameUseCase struct {
	roomRepo     repository.RoomRepository
	gameTypeRepo repository.GameTypeRepository
	gameLogRepo  repository.GameLogRepository
	notifier     port.GameNotifier
}

// NewStartGameUseCase creates a new start game use case
func NewStartGameUseCase(
	roomRepo repository.RoomRepository,
	gameTypeRepo repository.GameTypeRepository,
	gameLogRepo repository.GameLogRepository,
	notifier port.GameNotifier,
) *StartGameUseCase {
	return &StartGameUseCase{
		roomRepo:     roomRepo,
		gameTypeRepo: gameTypeRepo,
		gameLogRepo:  gameLogRepo,
		notifier:     notifier,
	}
}

// Execute starts a game in a room
func (uc *StartGameUseCase) Execute(ctx context.Context, req dto.StartGameRequest) (*dto.StartGameResponse, error) {
	// Get the room
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	// Verify requester is host
	if !room.IsHost(req.HostID) {
		return nil, errors.ErrNotRoomHost
	}

	// Get game type for min players
	gameType, err := uc.gameTypeRepo.FindByID(ctx, room.GameType)
	minPlayers := defaultMinPlayers
	if err == nil {
		minPlayers = gameType.MinPlayers
	}

	// Check if game can start
	if !room.CanStart(minPlayers) {
		return nil, errors.ErrCannotStartGame
	}

	// Start the game (changes status to Playing)
	if err := room.StartGame(minPlayers); err != nil {
		return nil, err
	}

	// Update room status
	if err := uc.roomRepo.UpdateStatus(ctx, req.RoomID, value.RoomStatusPlaying); err != nil {
		return nil, fmt.Errorf("failed to update room status: %w", err)
	}

	// Create game log
	gameLog := createGameLog(room)
	if err := uc.gameLogRepo.Create(ctx, gameLog); err != nil {
		// Log error but continue
		// The game can still proceed even if logging fails
	}

	// Notify players
	if uc.notifier != nil {
		_ = uc.notifier.NotifyGameStarted(ctx, room.ID, gameLog.ID.String())
	}

	return &dto.StartGameResponse{
		GameLogID: gameLog.ID.String(),
		Started:   true,
	}, nil
}

func createGameLog(room *entity.Room) *entity.GameLog {
	players := make([]entity.GameLogPlayer, 0, len(room.Participants))
	for _, p := range room.Participants {
		players = append(players, entity.GameLogPlayer{
			UserID:   p.UserID,
			Nickname: p.Nickname,
			IsGuest:  false, // Will be set properly later if needed
		})
	}

	return entity.NewGameLog(
		room.GameType,
		&room.ID,
		room.CurrentPlayerCount(),
		players,
	)
}
