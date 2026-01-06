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

// PostgresGameTypeRepository implements repository.GameTypeRepository
type PostgresGameTypeRepository struct {
	db *pgxpool.Pool
}

// NewPostgresGameTypeRepository creates a new PostgreSQL game type repository
func NewPostgresGameTypeRepository(db *pgxpool.Pool) repository.GameTypeRepository {
	return &PostgresGameTypeRepository{db: db}
}

// FindAll finds all game types
func (r *PostgresGameTypeRepository) FindAll(ctx context.Context) ([]*entity.GameType, error) {
	query := `
		SELECT id, name, min_players, max_players, description, is_active
		FROM game_types
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameTypes(rows)
}

// FindByID finds a game type by ID
func (r *PostgresGameTypeRepository) FindByID(ctx context.Context, id value.GameTypeID) (*entity.GameType, error) {
	query := `
		SELECT id, name, min_players, max_players, description, is_active
		FROM game_types
		WHERE id = $1
	`

	var row model.GameTypeRow
	err := r.db.QueryRow(ctx, query, string(id)).Scan(
		&row.ID,
		&row.Name,
		&row.MinPlayers,
		&row.MaxPlayers,
		&row.Description,
		&row.IsActive,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrGameNotFound
	}
	if err != nil {
		return nil, err
	}

	return row.ToEntity(), nil
}

// FindActive finds all active game types
func (r *PostgresGameTypeRepository) FindActive(ctx context.Context) ([]*entity.GameType, error) {
	query := `
		SELECT id, name, min_players, max_players, description, is_active
		FROM game_types
		WHERE is_active = true
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameTypes(rows)
}

func (r *PostgresGameTypeRepository) scanGameTypes(rows pgx.Rows) ([]*entity.GameType, error) {
	var gameTypes []*entity.GameType
	for rows.Next() {
		var row model.GameTypeRow
		err := rows.Scan(
			&row.ID,
			&row.Name,
			&row.MinPlayers,
			&row.MaxPlayers,
			&row.Description,
			&row.IsActive,
		)
		if err != nil {
			return nil, err
		}
		gameTypes = append(gameTypes, row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return gameTypes, nil
}

// PostgresGameStatsRepository implements repository.GameStatsRepository
type PostgresGameStatsRepository struct {
	db *pgxpool.Pool
}

// NewPostgresGameStatsRepository creates a new PostgreSQL game stats repository
func NewPostgresGameStatsRepository(db *pgxpool.Pool) repository.GameStatsRepository {
	return &PostgresGameStatsRepository{db: db}
}

// FindByUserAndGame finds stats for a specific user and game type
func (r *PostgresGameStatsRepository) FindByUserAndGame(ctx context.Context, userID value.UserID, gameType value.GameTypeID) (*entity.UserGameStats, error) {
	query := `
		SELECT user_id, game_type, play_count, win_count, extra_stats
		FROM user_game_stats
		WHERE user_id = $1 AND game_type = $2
	`

	var row model.UserGameStatsRow
	err := r.db.QueryRow(ctx, query, userID.UUID(), string(gameType)).Scan(
		&row.UserID,
		&row.GameType,
		&row.PlayCount,
		&row.WinCount,
		&row.ExtraStats,
	)

	if err == pgx.ErrNoRows {
		// Return a new empty stats object
		return entity.NewUserGameStats(userID, gameType), nil
	}
	if err != nil {
		return nil, err
	}

	return row.ToEntity(), nil
}

// FindByUser finds all stats for a user
func (r *PostgresGameStatsRepository) FindByUser(ctx context.Context, userID value.UserID) ([]*entity.UserGameStats, error) {
	query := `
		SELECT user_id, game_type, play_count, win_count, extra_stats
		FROM user_game_stats
		WHERE user_id = $1
	`

	rows, err := r.db.Query(ctx, query, userID.UUID())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statsList []*entity.UserGameStats
	for rows.Next() {
		var row model.UserGameStatsRow
		err := rows.Scan(
			&row.UserID,
			&row.GameType,
			&row.PlayCount,
			&row.WinCount,
			&row.ExtraStats,
		)
		if err != nil {
			return nil, err
		}
		statsList = append(statsList, row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return statsList, nil
}

// Upsert creates or updates game stats
func (r *PostgresGameStatsRepository) Upsert(ctx context.Context, stats *entity.UserGameStats) error {
	row, err := model.UserGameStatsRowFromEntity(stats)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO user_game_stats (user_id, game_type, play_count, win_count, extra_stats)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, game_type) DO UPDATE SET
			play_count = $3,
			win_count = $4,
			extra_stats = $5
	`

	_, err = r.db.Exec(ctx, query,
		row.UserID,
		row.GameType,
		row.PlayCount,
		row.WinCount,
		row.ExtraStats,
	)

	return err
}

// IncrementPlayCount increments play count for a user and game type
func (r *PostgresGameStatsRepository) IncrementPlayCount(ctx context.Context, userID value.UserID, gameType value.GameTypeID) error {
	query := `
		INSERT INTO user_game_stats (user_id, game_type, play_count, win_count, extra_stats)
		VALUES ($1, $2, 1, 0, '{}')
		ON CONFLICT (user_id, game_type) DO UPDATE SET
			play_count = user_game_stats.play_count + 1
	`

	_, err := r.db.Exec(ctx, query, userID.UUID(), string(gameType))
	return err
}

// IncrementWinCount increments win count for a user and game type
func (r *PostgresGameStatsRepository) IncrementWinCount(ctx context.Context, userID value.UserID, gameType value.GameTypeID) error {
	query := `
		INSERT INTO user_game_stats (user_id, game_type, play_count, win_count, extra_stats)
		VALUES ($1, $2, 1, 1, '{}')
		ON CONFLICT (user_id, game_type) DO UPDATE SET
			play_count = user_game_stats.play_count + 1,
			win_count = user_game_stats.win_count + 1
	`

	_, err := r.db.Exec(ctx, query, userID.UUID(), string(gameType))
	return err
}

// RecordGame records a game result for a user
func (r *PostgresGameStatsRepository) RecordGame(ctx context.Context, userID value.UserID, gameType value.GameTypeID, won bool) error {
	if won {
		return r.IncrementWinCount(ctx, userID, gameType)
	}
	return r.IncrementPlayCount(ctx, userID, gameType)
}

// PostgresGameLogRepository implements repository.GameLogRepository
type PostgresGameLogRepository struct {
	db *pgxpool.Pool
}

// NewPostgresGameLogRepository creates a new PostgreSQL game log repository
func NewPostgresGameLogRepository(db *pgxpool.Pool) repository.GameLogRepository {
	return &PostgresGameLogRepository{db: db}
}

// Create creates a new game log
func (r *PostgresGameLogRepository) Create(ctx context.Context, log *entity.GameLog) error {
	row, err := model.GameLogRowFromEntity(log)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO game_logs (id, game_type, room_id, started_at, ended_at, player_count, result, players, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err = r.db.Exec(ctx, query,
		row.ID,
		row.GameType,
		row.RoomID,
		row.StartedAt,
		row.EndedAt,
		row.PlayerCount,
		row.Result,
		row.Players,
		row.CreatedAt,
	)

	return err
}

// FindByID finds a game log by ID
func (r *PostgresGameLogRepository) FindByID(ctx context.Context, id entity.GameLogID) (*entity.GameLog, error) {
	query := `
		SELECT id, game_type, room_id, started_at, ended_at, player_count, result, players, created_at
		FROM game_logs
		WHERE id = $1
	`

	var row model.GameLogRow
	err := r.db.QueryRow(ctx, query, id.UUID()).Scan(
		&row.ID,
		&row.GameType,
		&row.RoomID,
		&row.StartedAt,
		&row.EndedAt,
		&row.PlayerCount,
		&row.Result,
		&row.Players,
		&row.CreatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrGameNotFound
	}
	if err != nil {
		return nil, err
	}

	return row.ToEntity(), nil
}

// FindByUser finds game logs for a user with pagination
func (r *PostgresGameLogRepository) FindByUser(ctx context.Context, userID value.UserID, limit, offset int) ([]*entity.GameLog, error) {
	// Search in the players JSONB array for matching user_id
	query := `
		SELECT id, game_type, room_id, started_at, ended_at, player_count, result, players, created_at
		FROM game_logs
		WHERE players @> $1::jsonb
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	// Create JSON array with the user_id to search for
	searchJSON := `[{"user_id":"` + userID.String() + `"}]`

	rows, err := r.db.Query(ctx, query, searchJSON, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameLogs(rows)
}

// FindByRoom finds game logs for a room
func (r *PostgresGameLogRepository) FindByRoom(ctx context.Context, roomID value.RoomID) ([]*entity.GameLog, error) {
	query := `
		SELECT id, game_type, room_id, started_at, ended_at, player_count, result, players, created_at
		FROM game_logs
		WHERE room_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, roomID.UUID())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameLogs(rows)
}

// FindByGameType finds game logs for a game type with pagination
func (r *PostgresGameLogRepository) FindByGameType(ctx context.Context, gameType value.GameTypeID, limit, offset int) ([]*entity.GameLog, error) {
	query := `
		SELECT id, game_type, room_id, started_at, ended_at, player_count, result, players, created_at
		FROM game_logs
		WHERE game_type = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, string(gameType), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameLogs(rows)
}

// CountByUser counts game logs for a user
func (r *PostgresGameLogRepository) CountByUser(ctx context.Context, userID value.UserID) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM game_logs
		WHERE players @> $1::jsonb
	`

	searchJSON := `[{"user_id":"` + userID.String() + `"}]`

	var count int64
	err := r.db.QueryRow(ctx, query, searchJSON).Scan(&count)
	return count, err
}

// Update updates a game log
func (r *PostgresGameLogRepository) Update(ctx context.Context, log *entity.GameLog) error {
	row, err := model.GameLogRowFromEntity(log)
	if err != nil {
		return err
	}

	query := `
		UPDATE game_logs
		SET ended_at = $2, result = $3, players = $4
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		row.ID,
		row.EndedAt,
		row.Result,
		row.Players,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrGameNotFound
	}

	return nil
}

func (r *PostgresGameLogRepository) scanGameLogs(rows pgx.Rows) ([]*entity.GameLog, error) {
	var logs []*entity.GameLog
	for rows.Next() {
		var row model.GameLogRow
		err := rows.Scan(
			&row.ID,
			&row.GameType,
			&row.RoomID,
			&row.StartedAt,
			&row.EndedAt,
			&row.PlayerCount,
			&row.Result,
			&row.Players,
			&row.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}
