package value

import "errors"

// Value object validation errors
var (
	ErrInvalidUserID         = errors.New("invalid user ID")
	ErrInvalidRoomID         = errors.New("invalid room ID")
	ErrInvalidGuestSessionID = errors.New("invalid guest session ID")
	ErrInvalidOAuthAccountID = errors.New("invalid OAuth account ID")
	ErrInvalidOAuthProvider  = errors.New("invalid OAuth provider")
	ErrInvalidGameType       = errors.New("invalid game type")
)
