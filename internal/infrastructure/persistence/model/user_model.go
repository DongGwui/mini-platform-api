package model

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// UserRow represents a database row for users table
type UserRow struct {
	ID           uuid.UUID
	Nickname     string
	ProfileImage sql.NullString
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastLoginAt  sql.NullTime
}

// ToEntity converts DB row to domain entity
func (r *UserRow) ToEntity() *entity.User {
	user := entity.NewUserWithID(
		value.UserID(r.ID),
		r.Nickname,
		value.UserStatus(r.Status),
		r.CreatedAt,
		r.UpdatedAt,
	)

	if r.ProfileImage.Valid {
		user.ProfileImage = &r.ProfileImage.String
	}
	if r.LastLoginAt.Valid {
		user.LastLoginAt = &r.LastLoginAt.Time
	}

	return user
}

// UserRowFromEntity creates a row from domain entity
func UserRowFromEntity(user *entity.User) *UserRow {
	row := &UserRow{
		ID:        user.ID.UUID(),
		Nickname:  user.Nickname,
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	if user.ProfileImage != nil {
		row.ProfileImage = sql.NullString{String: *user.ProfileImage, Valid: true}
	}
	if user.LastLoginAt != nil {
		row.LastLoginAt = sql.NullTime{Time: *user.LastLoginAt, Valid: true}
	}

	return row
}

// OAuthAccountRow represents a database row for user_oauth_accounts table
type OAuthAccountRow struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Provider      string
	ProviderID    string
	ProviderEmail sql.NullString
	CreatedAt     time.Time
}

// ToEntity converts DB row to domain entity
func (r *OAuthAccountRow) ToEntity() *entity.OAuthAccount {
	account := &entity.OAuthAccount{
		ID:         value.OAuthAccountID(r.ID),
		UserID:     value.UserID(r.UserID),
		Provider:   value.OAuthProvider(r.Provider),
		ProviderID: r.ProviderID,
		CreatedAt:  r.CreatedAt,
	}

	if r.ProviderEmail.Valid {
		account.ProviderEmail = &r.ProviderEmail.String
	}

	return account
}

// OAuthAccountRowFromEntity creates a row from domain entity
func OAuthAccountRowFromEntity(account *entity.OAuthAccount) *OAuthAccountRow {
	row := &OAuthAccountRow{
		ID:         account.ID.UUID(),
		UserID:     account.UserID.UUID(),
		Provider:   string(account.Provider),
		ProviderID: account.ProviderID,
		CreatedAt:  account.CreatedAt,
	}

	if account.ProviderEmail != nil {
		row.ProviderEmail = sql.NullString{String: *account.ProviderEmail, Valid: true}
	}

	return row
}

// GuestSessionRow represents a database row for guest_sessions table
type GuestSessionRow struct {
	ID           uuid.UUID
	TempNickname string
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// ToEntity converts DB row to domain entity
func (r *GuestSessionRow) ToEntity() *entity.GuestSession {
	return entity.NewGuestSessionWithID(
		value.GuestSessionID(r.ID),
		r.TempNickname,
		r.CreatedAt,
		r.ExpiresAt,
	)
}

// GuestSessionRowFromEntity creates a row from domain entity
func GuestSessionRowFromEntity(session *entity.GuestSession) *GuestSessionRow {
	return &GuestSessionRow{
		ID:           session.ID.UUID(),
		TempNickname: session.TempNickname,
		CreatedAt:    session.CreatedAt,
		ExpiresAt:    session.ExpiresAt,
	}
}
