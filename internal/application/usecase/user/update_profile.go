package user

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
)

// UpdateProfileUseCase handles updating user profile
type UpdateProfileUseCase struct {
	userRepo repository.UserRepository
}

// NewUpdateProfileUseCase creates a new update profile use case
func NewUpdateProfileUseCase(userRepo repository.UserRepository) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{userRepo: userRepo}
}

// Execute updates user profile
func (uc *UpdateProfileUseCase) Execute(ctx context.Context, req dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Update nickname if provided
	if req.Nickname != nil {
		if err := user.UpdateNickname(*req.Nickname); err != nil {
			return nil, fmt.Errorf("failed to update nickname: %w", err)
		}
	}

	// Update profile image if provided
	if req.ProfileImage != nil {
		user.ProfileImage = req.ProfileImage
	}

	// Save changes
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return &dto.UpdateProfileResponse{
		User: dto.UserResponseFromEntity(user),
	}, nil
}
