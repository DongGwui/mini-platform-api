package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/infrastructure/persistence/model"
	"github.com/mini-platform/api/internal/shared/errors"
)

// PostgresRoomRepository implements repository.RoomRepository
type PostgresRoomRepository struct {
	db *pgxpool.Pool
}

// NewPostgresRoomRepository creates a new PostgreSQL room repository
func NewPostgresRoomRepository(db *pgxpool.Pool) repository.RoomRepository {
	return &PostgresRoomRepository{db: db}
}

// Create creates a new room with the host as the first participant
func (r *PostgresRoomRepository) Create(ctx context.Context, room *entity.Room) error {
	return NewTxManager(r.db).WithTx(ctx, func(tx pgx.Tx) error {
		// Insert room
		row := model.RoomRowFromEntity(room)
		roomQuery := `
			INSERT INTO rooms (id, game_type, host_id, title, password_hash, max_players, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err := tx.Exec(ctx, roomQuery,
			row.ID,
			row.GameType,
			row.HostID,
			row.Title,
			row.PasswordHash,
			row.MaxPlayers,
			row.Status,
			row.CreatedAt,
		)
		if err != nil {
			return err
		}

		// Insert participants
		for _, p := range room.Participants {
			pRow := model.ParticipantRowFromEntity(room.ID, &p)
			participantQuery := `
				INSERT INTO room_participants (room_id, user_id, nickname, is_ready, joined_at)
				VALUES ($1, $2, $3, $4, $5)
			`
			_, err := tx.Exec(ctx, participantQuery,
				pRow.RoomID,
				pRow.UserID,
				pRow.Nickname,
				pRow.IsReady,
				pRow.JoinedAt,
			)
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// FindByID finds a room by ID
func (r *PostgresRoomRepository) FindByID(ctx context.Context, id value.RoomID) (*entity.Room, error) {
	query := `
		SELECT id, game_type, host_id, title, password_hash, max_players, status, created_at
		FROM rooms
		WHERE id = $1
	`

	var row model.RoomRow
	err := r.db.QueryRow(ctx, query, id.UUID()).Scan(
		&row.ID,
		&row.GameType,
		&row.HostID,
		&row.Title,
		&row.PasswordHash,
		&row.MaxPlayers,
		&row.Status,
		&row.CreatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}

	room := row.ToEntity()

	// Load participants
	participants, err := r.FindParticipants(ctx, id)
	if err != nil {
		return nil, err
	}
	room.Participants = participants

	return room, nil
}

// FindByFilter finds rooms by filter with pagination
func (r *PostgresRoomRepository) FindByFilter(ctx context.Context, filter repository.RoomFilter, limit, offset int) ([]*entity.Room, error) {
	query := `
		SELECT id, game_type, host_id, title, password_hash, max_players, status, created_at
		FROM rooms
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if filter.GameType != nil {
		query += ` AND game_type = $` + itoa(argIndex)
		args = append(args, string(*filter.GameType))
		argIndex++
	}

	if filter.Status != nil {
		query += ` AND status = $` + itoa(argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.HostID != nil {
		query += ` AND host_id = $` + itoa(argIndex)
		args = append(args, filter.HostID.UUID())
		argIndex++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + itoa(argIndex) + ` OFFSET $` + itoa(argIndex+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRooms(ctx, rows)
}

// CountByFilter counts rooms matching the filter
func (r *PostgresRoomRepository) CountByFilter(ctx context.Context, filter repository.RoomFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM rooms WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if filter.GameType != nil {
		query += ` AND game_type = $` + itoa(argIndex)
		args = append(args, string(*filter.GameType))
		argIndex++
	}

	if filter.Status != nil {
		query += ` AND status = $` + itoa(argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.HostID != nil {
		query += ` AND host_id = $` + itoa(argIndex)
		args = append(args, filter.HostID.UUID())
	}

	var count int64
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

// FindByStatus finds rooms by status with pagination
func (r *PostgresRoomRepository) FindByStatus(ctx context.Context, status value.RoomStatus, limit, offset int) ([]*entity.Room, error) {
	filter := repository.RoomFilter{Status: &status}
	return r.FindByFilter(ctx, filter, limit, offset)
}

// FindByGameType finds rooms by game type with pagination
func (r *PostgresRoomRepository) FindByGameType(ctx context.Context, gameType value.GameTypeID, limit, offset int) ([]*entity.Room, error) {
	filter := repository.RoomFilter{GameType: &gameType}
	return r.FindByFilter(ctx, filter, limit, offset)
}

// FindWaitingRooms finds all waiting rooms with pagination
func (r *PostgresRoomRepository) FindWaitingRooms(ctx context.Context, limit, offset int) ([]*entity.Room, error) {
	status := value.RoomStatusWaiting
	return r.FindByStatus(ctx, status, limit, offset)
}

// Update updates a room
func (r *PostgresRoomRepository) Update(ctx context.Context, room *entity.Room) error {
	row := model.RoomRowFromEntity(room)

	query := `
		UPDATE rooms
		SET game_type = $2, host_id = $3, title = $4, password_hash = $5, max_players = $6, status = $7
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		row.ID,
		row.GameType,
		row.HostID,
		row.Title,
		row.PasswordHash,
		row.MaxPlayers,
		row.Status,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrRoomNotFound
	}

	return nil
}

// UpdateStatus updates a room's status
func (r *PostgresRoomRepository) UpdateStatus(ctx context.Context, id value.RoomID, status value.RoomStatus) error {
	query := `UPDATE rooms SET status = $2 WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id.UUID(), string(status))
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrRoomNotFound
	}

	return nil
}

// Delete deletes a room
func (r *PostgresRoomRepository) Delete(ctx context.Context, id value.RoomID) error {
	query := `DELETE FROM rooms WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrRoomNotFound
	}

	return nil
}

// AddParticipant adds a participant to a room
func (r *PostgresRoomRepository) AddParticipant(ctx context.Context, roomID value.RoomID, participant *entity.Participant) error {
	row := model.ParticipantRowFromEntity(roomID, participant)

	query := `
		INSERT INTO room_participants (room_id, user_id, nickname, is_ready, joined_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(ctx, query,
		row.RoomID,
		row.UserID,
		row.Nickname,
		row.IsReady,
		row.JoinedAt,
	)

	return err
}

// RemoveParticipant removes a participant from a room
func (r *PostgresRoomRepository) RemoveParticipant(ctx context.Context, roomID value.RoomID, userID value.UserID) error {
	query := `DELETE FROM room_participants WHERE room_id = $1 AND user_id = $2`

	result, err := r.db.Exec(ctx, query, roomID.UUID(), userID.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotInRoom
	}

	return nil
}

// UpdateParticipantReady updates a participant's ready status
func (r *PostgresRoomRepository) UpdateParticipantReady(ctx context.Context, roomID value.RoomID, userID value.UserID, ready bool) error {
	query := `
		UPDATE room_participants
		SET is_ready = $3
		WHERE room_id = $1 AND user_id = $2
	`

	result, err := r.db.Exec(ctx, query, roomID.UUID(), userID.UUID(), ready)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotInRoom
	}

	return nil
}

// FindParticipants finds all participants in a room
func (r *PostgresRoomRepository) FindParticipants(ctx context.Context, roomID value.RoomID) ([]entity.Participant, error) {
	query := `
		SELECT room_id, user_id, nickname, is_ready, joined_at
		FROM room_participants
		WHERE room_id = $1
		ORDER BY joined_at ASC
	`

	rows, err := r.db.Query(ctx, query, roomID.UUID())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []entity.Participant
	for rows.Next() {
		var row model.ParticipantRow
		err := rows.Scan(
			&row.RoomID,
			&row.UserID,
			&row.Nickname,
			&row.IsReady,
			&row.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		participants = append(participants, *row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return participants, nil
}

// FindByUserID finds the room a user is currently in
func (r *PostgresRoomRepository) FindByUserID(ctx context.Context, userID value.UserID) (*entity.Room, error) {
	query := `
		SELECT r.id, r.game_type, r.host_id, r.title, r.password_hash, r.max_players, r.status, r.created_at
		FROM rooms r
		JOIN room_participants p ON r.id = p.room_id
		WHERE p.user_id = $1 AND r.status IN ('waiting', 'playing')
	`

	var row model.RoomRow
	err := r.db.QueryRow(ctx, query, userID.UUID()).Scan(
		&row.ID,
		&row.GameType,
		&row.HostID,
		&row.Title,
		&row.PasswordHash,
		&row.MaxPlayers,
		&row.Status,
		&row.CreatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}

	room := row.ToEntity()

	// Load participants
	participants, err := r.FindParticipants(ctx, room.ID)
	if err != nil {
		return nil, err
	}
	room.Participants = participants

	return room, nil
}

// TransferHost transfers host to another participant
func (r *PostgresRoomRepository) TransferHost(ctx context.Context, roomID value.RoomID, newHostID value.UserID) error {
	query := `UPDATE rooms SET host_id = $2 WHERE id = $1`

	result, err := r.db.Exec(ctx, query, roomID.UUID(), newHostID.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrRoomNotFound
	}

	return nil
}

// Helper functions

func (r *PostgresRoomRepository) scanRooms(ctx context.Context, rows pgx.Rows) ([]*entity.Room, error) {
	var rooms []*entity.Room
	for rows.Next() {
		var row model.RoomRow
		err := rows.Scan(
			&row.ID,
			&row.GameType,
			&row.HostID,
			&row.Title,
			&row.PasswordHash,
			&row.MaxPlayers,
			&row.Status,
			&row.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		room := row.ToEntity()

		// Load participants for each room
		participants, err := r.FindParticipants(ctx, room.ID)
		if err != nil {
			return nil, err
		}
		room.Participants = participants

		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	// For numbers >= 10, use simple conversion
	result := ""
	for i > 0 {
		result = string(rune('0'+i%10)) + result
		i /= 10
	}
	return result
}
