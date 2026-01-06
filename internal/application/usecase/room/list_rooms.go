package room

import (
	"context"
	"fmt"

	"github.com/mini-platform/api/internal/application/dto"
	"github.com/mini-platform/api/internal/domain/repository"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// ListRoomsUseCase handles listing rooms
type ListRoomsUseCase struct {
	roomRepo repository.RoomRepository
}

// NewListRoomsUseCase creates a new list rooms use case
func NewListRoomsUseCase(roomRepo repository.RoomRepository) *ListRoomsUseCase {
	return &ListRoomsUseCase{roomRepo: roomRepo}
}

// Execute lists rooms with filters and pagination
func (uc *ListRoomsUseCase) Execute(ctx context.Context, req dto.ListRoomsRequest) (*dto.ListRoomsResponse, error) {
	// Normalize pagination
	page := req.Page
	if page < 1 {
		page = 1
	}

	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	offset := (page - 1) * pageSize

	// Build filter
	filter := repository.RoomFilter{
		GameType: req.GameType,
		Status:   req.Status,
	}

	// Get total count
	totalCount, err := uc.roomRepo.CountByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count rooms: %w", err)
	}

	// Get rooms
	rooms, err := uc.roomRepo.FindByFilter(ctx, filter, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list rooms: %w", err)
	}

	// Convert to response
	roomSummaries := make([]dto.RoomSummaryResponse, 0, len(rooms))
	for _, room := range rooms {
		roomSummaries = append(roomSummaries, dto.RoomSummaryFromEntity(room))
	}

	// Calculate total pages
	totalPages := int(totalCount) / pageSize
	if int(totalCount)%pageSize > 0 {
		totalPages++
	}

	return &dto.ListRoomsResponse{
		Rooms:      roomSummaries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetRoomUseCase handles getting a single room
type GetRoomUseCase struct {
	roomRepo repository.RoomRepository
}

// NewGetRoomUseCase creates a new get room use case
func NewGetRoomUseCase(roomRepo repository.RoomRepository) *GetRoomUseCase {
	return &GetRoomUseCase{roomRepo: roomRepo}
}

// Execute gets a room by ID
func (uc *GetRoomUseCase) Execute(ctx context.Context, req dto.GetRoomRequest) (*dto.GetRoomResponse, error) {
	room, err := uc.roomRepo.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}

	return &dto.GetRoomResponse{
		Room: dto.RoomResponseFromEntity(room),
	}, nil
}
