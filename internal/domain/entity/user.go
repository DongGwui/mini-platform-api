package entity

import (
	"time"
	"unicode/utf8"

	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
)

// User represents a registered user
type User struct {
	ID            value.UserID
	Nickname      string
	ProfileImage  *string
	Status        value.UserStatus
	OAuthAccounts []OAuthAccount
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastLoginAt   *time.Time
}

// OAuthAccount represents an OAuth provider account linked to a user
type OAuthAccount struct {
	ID            value.OAuthAccountID
	UserID        value.UserID
	Provider      value.OAuthProvider
	ProviderID    string
	ProviderEmail *string
	CreatedAt     time.Time
}

// NewUser creates a new user with validation
func NewUser(nickname string) (*User, error) {
	if err := ValidateNickname(nickname); err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		ID:            value.NewUserID(),
		Nickname:      nickname,
		Status:        value.UserStatusActive,
		OAuthAccounts: []OAuthAccount{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// NewUserWithID creates a new user with a specific ID (for reconstruction from DB)
func NewUserWithID(id value.UserID, nickname string, status value.UserStatus, createdAt, updatedAt time.Time) *User {
	return &User{
		ID:            id,
		Nickname:      nickname,
		Status:        status,
		OAuthAccounts: []OAuthAccount{},
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
	}
}

// UpdateNickname updates the user's nickname
func (u *User) UpdateNickname(nickname string) error {
	if err := ValidateNickname(nickname); err != nil {
		return err
	}
	u.Nickname = nickname
	u.UpdatedAt = time.Now()
	return nil
}

// UpdateProfileImage updates the user's profile image
func (u *User) UpdateProfileImage(imageURL *string) {
	u.ProfileImage = imageURL
	u.UpdatedAt = time.Now()
}

// AddOAuthAccount adds an OAuth account to the user
func (u *User) AddOAuthAccount(account OAuthAccount) {
	u.OAuthAccounts = append(u.OAuthAccounts, account)
}

// HasOAuthProvider checks if user has a specific OAuth provider linked
func (u *User) HasOAuthProvider(provider value.OAuthProvider) bool {
	for _, acc := range u.OAuthAccounts {
		if acc.Provider == provider {
			return true
		}
	}
	return false
}

// RecordLogin updates the last login timestamp
func (u *User) RecordLogin() {
	now := time.Now()
	u.LastLoginAt = &now
	u.UpdatedAt = now
}

// IsActive checks if the user is active
func (u *User) IsActive() bool {
	return u.Status == value.UserStatusActive
}

// CanLogin checks if the user can login
func (u *User) CanLogin() bool {
	return u.Status.CanLogin()
}

// Deactivate deactivates the user
func (u *User) Deactivate() {
	u.Status = value.UserStatusInactive
	u.UpdatedAt = time.Now()
}

// Ban bans the user
func (u *User) Ban() {
	u.Status = value.UserStatusBanned
	u.UpdatedAt = time.Now()
}

// Activate activates the user
func (u *User) Activate() {
	u.Status = value.UserStatusActive
	u.UpdatedAt = time.Now()
}

// ValidateNickname validates a nickname
func ValidateNickname(nickname string) error {
	length := utf8.RuneCountInString(nickname)
	if length < 2 || length > 20 {
		return errors.ErrInvalidNickname
	}
	return nil
}

// NewOAuthAccount creates a new OAuth account
func NewOAuthAccount(userID value.UserID, provider value.OAuthProvider, providerID string, email *string) *OAuthAccount {
	return &OAuthAccount{
		ID:            value.NewOAuthAccountID(),
		UserID:        userID,
		Provider:      provider,
		ProviderID:    providerID,
		ProviderEmail: email,
		CreatedAt:     time.Now(),
	}
}
