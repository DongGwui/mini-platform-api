package user

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
)

// GetProfileUseCase handles getting user profile
type GetProfileUseCase struct {
	userRepo repository.UserRepository
}

// NewGetProfileUseCase creates a new get profile use case
func NewGetProfileUseCase(userRepo repository.UserRepository) *GetProfileUseCase {
	return &GetProfileUseCase{userRepo: userRepo}
}

// Execute gets user profile
func (uc *GetProfileUseCase) Execute(ctx context.Context, req dto.GetProfileRequest) (*dto.GetProfileResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	return &dto.GetProfileResponse{
		User: dto.UserResponseFromEntity(user),
	}, nil
}
