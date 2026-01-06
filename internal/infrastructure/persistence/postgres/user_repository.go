package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/infrastructure/persistence/model"
	"github.com/mini-platform/api/internal/shared/errors"
)

// PostgresUserRepository implements repository.UserRepository
type PostgresUserRepository struct {
	db *pgxpool.Pool
}

// NewPostgresUserRepository creates a new PostgreSQL user repository
func NewPostgresUserRepository(db *pgxpool.Pool) repository.UserRepository {
	return &PostgresUserRepository{db: db}
}

// Create creates a new user
func (r *PostgresUserRepository) Create(ctx context.Context, user *entity.User) error {
	row := model.UserRowFromEntity(user)

	query := `
		INSERT INTO users (id, nickname, profile_image, status, created_at, updated_at, last_login_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		row.ID,
		row.Nickname,
		row.ProfileImage,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
		row.LastLoginAt,
	)

	return err
}

// FindByID finds a user by ID
func (r *PostgresUserRepository) FindByID(ctx context.Context, id value.UserID) (*entity.User, error) {
	query := `
		SELECT id, nickname, profile_image, status, created_at, updated_at, last_login_at
		FROM users
		WHERE id = $1
	`

	var row model.UserRow
	err := r.db.QueryRow(ctx, query, id.UUID()).Scan(
		&row.ID,
		&row.Nickname,
		&row.ProfileImage,
		&row.Status,
		&row.CreatedAt,
		&row.UpdatedAt,
		&row.LastLoginAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	user := row.ToEntity()

	// Load OAuth accounts
	oauthAccounts, err := r.FindOAuthAccounts(ctx, id)
	if err != nil {
		return nil, err
	}
	user.OAuthAccounts = oauthAccounts

	return user, nil
}

// FindByOAuth finds a user by OAuth provider and provider ID
func (r *PostgresUserRepository) FindByOAuth(ctx context.Context, provider value.OAuthProvider, providerID string) (*entity.User, error) {
	query := `
		SELECT u.id, u.nickname, u.profile_image, u.status, u.created_at, u.updated_at, u.last_login_at
		FROM users u
		JOIN user_oauth_accounts o ON u.id = o.user_id
		WHERE o.provider = $1 AND o.provider_id = $2
	`

	var row model.UserRow
	err := r.db.QueryRow(ctx, query, string(provider), providerID).Scan(
		&row.ID,
		&row.Nickname,
		&row.ProfileImage,
		&row.Status,
		&row.CreatedAt,
		&row.UpdatedAt,
		&row.LastLoginAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	user := row.ToEntity()

	// Load OAuth accounts
	oauthAccounts, err := r.FindOAuthAccounts(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	user.OAuthAccounts = oauthAccounts

	return user, nil
}

// Update updates a user
func (r *PostgresUserRepository) Update(ctx context.Context, user *entity.User) error {
	row := model.UserRowFromEntity(user)

	query := `
		UPDATE users
		SET nickname = $2, profile_image = $3, status = $4, updated_at = $5, last_login_at = $6
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		row.ID,
		row.Nickname,
		row.ProfileImage,
		row.Status,
		row.UpdatedAt,
		row.LastLoginAt,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

// Delete deletes a user
func (r *PostgresUserRepository) Delete(ctx context.Context, id value.UserID) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

// AddOAuthAccount adds an OAuth account to a user
func (r *PostgresUserRepository) AddOAuthAccount(ctx context.Context, account *entity.OAuthAccount) error {
	row := model.OAuthAccountRowFromEntity(account)

	query := `
		INSERT INTO user_oauth_accounts (id, user_id, provider, provider_id, provider_email, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(ctx, query,
		row.ID,
		row.UserID,
		row.Provider,
		row.ProviderID,
		row.ProviderEmail,
		row.CreatedAt,
	)

	return err
}

// RemoveOAuthAccount removes an OAuth account from a user
func (r *PostgresUserRepository) RemoveOAuthAccount(ctx context.Context, accountID value.OAuthAccountID) error {
	query := `DELETE FROM user_oauth_accounts WHERE id = $1`

	result, err := r.db.Exec(ctx, query, accountID.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

// UpdateLastLogin updates the last login timestamp
func (r *PostgresUserRepository) UpdateLastLogin(ctx context.Context, id value.UserID) error {
	query := `
		UPDATE users
		SET last_login_at = $2, updated_at = $2
		WHERE id = $1
	`

	now := time.Now()
	result, err := r.db.Exec(ctx, query, id.UUID(), now)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

// FindOAuthAccounts finds all OAuth accounts for a user
func (r *PostgresUserRepository) FindOAuthAccounts(ctx context.Context, userID value.UserID) ([]entity.OAuthAccount, error) {
	query := `
		SELECT id, user_id, provider, provider_id, provider_email, created_at
		FROM user_oauth_accounts
		WHERE user_id = $1
	`

	rows, err := r.db.Query(ctx, query, userID.UUID())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []entity.OAuthAccount
	for rows.Next() {
		var row model.OAuthAccountRow
		err := rows.Scan(
			&row.ID,
			&row.UserID,
			&row.Provider,
			&row.ProviderID,
			&row.ProviderEmail,
			&row.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, *row.ToEntity())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

// PostgresGuestSessionRepository implements repository.GuestSessionRepository
type PostgresGuestSessionRepository struct {
	db *pgxpool.Pool
}

// NewPostgresGuestSessionRepository creates a new PostgreSQL guest session repository
func NewPostgresGuestSessionRepository(db *pgxpool.Pool) repository.GuestSessionRepository {
	return &PostgresGuestSessionRepository{db: db}
}

// Create creates a new guest session
func (r *PostgresGuestSessionRepository) Create(ctx context.Context, session *entity.GuestSession) error {
	row := model.GuestSessionRowFromEntity(session)

	query := `
		INSERT INTO guest_sessions (id, temp_nickname, created_at, expires_at)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.Exec(ctx, query,
		row.ID,
		row.TempNickname,
		row.CreatedAt,
		row.ExpiresAt,
	)

	return err
}

// FindByID finds a guest session by ID
func (r *PostgresGuestSessionRepository) FindByID(ctx context.Context, id value.GuestSessionID) (*entity.GuestSession, error) {
	query := `
		SELECT id, temp_nickname, created_at, expires_at
		FROM guest_sessions
		WHERE id = $1
	`

	var row model.GuestSessionRow
	err := r.db.QueryRow(ctx, query, id.UUID()).Scan(
		&row.ID,
		&row.TempNickname,
		&row.CreatedAt,
		&row.ExpiresAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrGuestSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	return row.ToEntity(), nil
}

// Delete deletes a guest session
func (r *PostgresGuestSessionRepository) Delete(ctx context.Context, id value.GuestSessionID) error {
	query := `DELETE FROM guest_sessions WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id.UUID())
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrGuestSessionNotFound
	}

	return nil
}

// DeleteExpired deletes all expired guest sessions
func (r *PostgresGuestSessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM guest_sessions WHERE expires_at < NOW()`

	result, err := r.db.Exec(ctx, query)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}

// Extend extends a guest session's expiry
func (r *PostgresGuestSessionRepository) Extend(ctx context.Context, id value.GuestSessionID, newExpiresAt interface{}) error {
	expiresAt, ok := newExpiresAt.(time.Time)
	if !ok {
		return errors.ErrGuestSessionNotFound
	}

	query := `
		UPDATE guest_sessions
		SET expires_at = $2
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id.UUID(), expiresAt)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.ErrGuestSessionNotFound
	}

	return nil
}
