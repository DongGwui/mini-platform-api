package repository

import (
	"context"

	"github.com/mini-platform/api/internal/domain/entity"
	"github.com/mini-platform/api/internal/domain/value"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *entity.User) error

	// FindByID finds a user by ID
	FindByID(ctx context.Context, id value.UserID) (*entity.User, error)

	// FindByOAuth finds a user by OAuth provider and provider ID
	FindByOAuth(ctx context.Context, provider value.OAuthProvider, providerID string) (*entity.User, error)

	// Update updates a user
	Update(ctx context.Context, user *entity.User) error

	// Delete deletes a user
	Delete(ctx context.Context, id value.UserID) error

	// AddOAuthAccount adds an OAuth account to a user
	AddOAuthAccount(ctx context.Context, account *entity.OAuthAccount) error

	// RemoveOAuthAccount removes an OAuth account from a user
	RemoveOAuthAccount(ctx context.Context, accountID value.OAuthAccountID) error

	// UpdateLastLogin updates the last login timestamp
	UpdateLastLogin(ctx context.Context, id value.UserID) error

	// FindOAuthAccounts finds all OAuth accounts for a user
	FindOAuthAccounts(ctx context.Context, userID value.UserID) ([]entity.OAuthAccount, error)
}

// GuestSessionRepository defines the interface for guest session data operations
type GuestSessionRepository interface {
	// Create creates a new guest session
	Create(ctx context.Context, session *entity.GuestSession) error

	// FindByID finds a guest session by ID
	FindByID(ctx context.Context, id value.GuestSessionID) (*entity.GuestSession, error)

	// Delete deletes a guest session
	Delete(ctx context.Context, id value.GuestSessionID) error

	// DeleteExpired deletes all expired guest sessions
	DeleteExpired(ctx context.Context) (int64, error)

	// Extend extends a guest session's expiry
	Extend(ctx context.Context, id value.GuestSessionID, newExpiresAt interface{}) error
}
