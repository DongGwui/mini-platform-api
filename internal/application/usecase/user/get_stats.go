package user

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
)

// GetStatsUseCase handles getting user game statistics
type GetStatsUseCase struct {
	statsRepo repository.GameStatsRepository
}

// NewGetStatsUseCase creates a new get stats use case
func NewGetStatsUseCase(statsRepo repository.GameStatsRepository) *GetStatsUseCase {
	return &GetStatsUseCase{statsRepo: statsRepo}
}

// Execute gets user game statistics
func (uc *GetStatsUseCase) Execute(ctx context.Context, req dto.GetUserStatsRequest) (*dto.GetUserStatsResponse, error) {
	var statsResponses []dto.UserGameStatsResponse

	if req.GameType != nil {
		// Get stats for specific game type
		stats, err := uc.statsRepo.FindByUserAndGame(ctx, req.UserID, *req.GameType)
		if err != nil {
			return nil, fmt.Errorf("failed to get game stats: %w", err)
		}
		statsResponses = append(statsResponses, dto.UserGameStatsResponseFromEntity(stats))
	} else {
		// Get all stats for user
		statsList, err := uc.statsRepo.FindByUser(ctx, req.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to get user stats: %w", err)
		}
		for _, stats := range statsList {
			statsResponses = append(statsResponses, dto.UserGameStatsResponseFromEntity(stats))
		}
	}

	return &dto.GetUserStatsResponse{
		UserID: req.UserID.String(),
		Stats:  statsResponses,
	}, nil
}
