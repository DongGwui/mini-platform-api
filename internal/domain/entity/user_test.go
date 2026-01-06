package entity

import (
	"testing"

	"github.com/mini-platform/api/internal/domain/value"
	"github.com/mini-platform/api/internal/shared/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	t.Run("creates user with valid nickname", func(t *testing.T) {
		user, err := NewUser("TestUser")
		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "TestUser", user.Nickname)
		assert.False(t, user.ID.IsZero())
		assert.Equal(t, value.UserStatusActive, user.Status)
		assert.NotZero(t, user.CreatedAt)
		assert.NotZero(t, user.UpdatedAt)
	})

	t.Run("creates user with Korean nickname", func(t *testing.T) {
		user, err := NewUser("테스트유저")
		require.NoError(t, err)
		assert.Equal(t, "테스트유저", user.Nickname)
	})

	t.Run("fails with too short nickname", func(t *testing.T) {
		_, err := NewUser("A")
		assert.ErrorIs(t, err, errors.ErrInvalidNickname)
	})

	t.Run("fails with too long nickname", func(t *testing.T) {
		longNickname := "ThisIsAVeryLongNicknameOver20"
		_, err := NewUser(longNickname)
		assert.ErrorIs(t, err, errors.ErrInvalidNickname)
	})

	t.Run("fails with empty nickname", func(t *testing.T) {
		_, err := NewUser("")
		assert.ErrorIs(t, err, errors.ErrInvalidNickname)
	})
}

func TestUser_UpdateNickname(t *testing.T) {
	user, _ := NewUser("OriginalName")
	originalUpdatedAt := user.UpdatedAt

	t.Run("updates nickname successfully", func(t *testing.T) {
		err := user.UpdateNickname("NewName")
		require.NoError(t, err)
		assert.Equal(t, "NewName", user.Nickname)
		assert.True(t, user.UpdatedAt.After(originalUpdatedAt) || user.UpdatedAt.Equal(originalUpdatedAt))
	})

	t.Run("fails with invalid nickname", func(t *testing.T) {
		err := user.UpdateNickname("X")
		assert.ErrorIs(t, err, errors.ErrInvalidNickname)
	})
}

func TestUser_UpdateProfileImage(t *testing.T) {
	user, _ := NewUser("TestUser")

	t.Run("sets profile image", func(t *testing.T) {
		imageURL := "https://example.com/image.jpg"
		user.UpdateProfileImage(&imageURL)
		require.NotNil(t, user.ProfileImage)
		assert.Equal(t, imageURL, *user.ProfileImage)
	})

	t.Run("clears profile image", func(t *testing.T) {
		user.UpdateProfileImage(nil)
		assert.Nil(t, user.ProfileImage)
	})
}

func TestUser_OAuthAccount(t *testing.T) {
	user, _ := NewUser("TestUser")

	t.Run("adds OAuth account", func(t *testing.T) {
		account := *NewOAuthAccount(user.ID, value.OAuthProviderGoogle, "google-123", nil)
		user.AddOAuthAccount(account)
		assert.Len(t, user.OAuthAccounts, 1)
	})

	t.Run("HasOAuthProvider returns true for existing provider", func(t *testing.T) {
		assert.True(t, user.HasOAuthProvider(value.OAuthProviderGoogle))
	})

	t.Run("HasOAuthProvider returns false for non-existing provider", func(t *testing.T) {
		assert.False(t, user.HasOAuthProvider(value.OAuthProviderDiscord))
	})
}

func TestUser_Status(t *testing.T) {
	user, _ := NewUser("TestUser")

	t.Run("IsActive returns true for active user", func(t *testing.T) {
		assert.True(t, user.IsActive())
	})

	t.Run("CanLogin returns true for active user", func(t *testing.T) {
		assert.True(t, user.CanLogin())
	})

	t.Run("Deactivate changes status to inactive", func(t *testing.T) {
		user.Deactivate()
		assert.Equal(t, value.UserStatusInactive, user.Status)
		assert.False(t, user.IsActive())
		assert.False(t, user.CanLogin())
	})

	t.Run("Ban changes status to banned", func(t *testing.T) {
		user.Activate()
		user.Ban()
		assert.Equal(t, value.UserStatusBanned, user.Status)
		assert.False(t, user.CanLogin())
	})

	t.Run("Activate changes status to active", func(t *testing.T) {
		user.Activate()
		assert.Equal(t, value.UserStatusActive, user.Status)
		assert.True(t, user.IsActive())
	})
}

func TestUser_RecordLogin(t *testing.T) {
	user, _ := NewUser("TestUser")
	assert.Nil(t, user.LastLoginAt)

	user.RecordLogin()
	require.NotNil(t, user.LastLoginAt)
	assert.NotZero(t, *user.LastLoginAt)
}

func TestValidateNickname(t *testing.T) {
	tests := []struct {
		name     string
		nickname string
		wantErr  bool
	}{
		{"valid 2 chars", "AB", false},
		{"valid 20 chars", "12345678901234567890", false},
		{"valid Korean", "한글닉네임", false},
		{"valid mixed", "Test테스트123", false},
		{"too short", "A", true},
		{"too long", "123456789012345678901", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNickname(tt.nickname)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
