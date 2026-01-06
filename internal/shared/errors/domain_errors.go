package errors

import "errors"

// Entity validation errors
var (
	ErrInvalidNickname   = errors.New("nickname must be 2-20 characters")
	ErrInvalidMaxPlayers = errors.New("max players must be between game's min and max")
	ErrInvalidRoomTitle  = errors.New("room title must be 1-50 characters")
	ErrInvalidPassword   = errors.New("password must be 4-20 characters")
)

// Room errors
var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomFull          = errors.New("room is full")
	ErrRoomNotWaiting    = errors.New("room is not in waiting status")
	ErrAlreadyInRoom     = errors.New("user is already in a room")
	ErrNotInRoom         = errors.New("user is not in the room")
	ErrCannotStartGame   = errors.New("game cannot be started")
	ErrNotRoomHost       = errors.New("only host can perform this action")
	ErrPasswordRequired  = errors.New("password is required for this room")
	ErrWrongPassword     = errors.New("incorrect room password")
	ErrMinPlayersNotMet  = errors.New("minimum players not met")
	ErrNotAllPlayersReady = errors.New("not all players are ready")
)

// User errors
var (
	ErrUserNotFound          = errors.New("user not found")
	ErrUserInactive          = errors.New("user is inactive")
	ErrUserBanned            = errors.New("user is banned")
	ErrDuplicateUser         = errors.New("user already exists")
	ErrNicknameAlreadyExists = errors.New("nickname already exists")
)

// Auth errors
var (
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenBlacklisted   = errors.New("token has been revoked")
	ErrSessionExpired     = errors.New("session expired")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrOAuthFailed        = errors.New("OAuth authentication failed")
)

// Game errors
var (
	ErrGameNotFound       = errors.New("game not found")
	ErrGameTypeNotActive  = errors.New("game type is not active")
	ErrInvalidPlayerCount = errors.New("invalid player count for this game")
	ErrNotYourTurn        = errors.New("it's not your turn")
	ErrInvalidGameAction  = errors.New("invalid game action")
	ErrGameAlreadyStarted = errors.New("game has already started")
	ErrGameNotStarted     = errors.New("game has not started yet")
	ErrGameAlreadyEnded   = errors.New("game has already ended")
)

// Guest session errors
var (
	ErrGuestSessionNotFound = errors.New("guest session not found")
	ErrGuestSessionExpired  = errors.New("guest session expired")
)

// Matchmaking errors
var (
	ErrAlreadyInQueue   = errors.New("already in matchmaking queue")
	ErrNotInQueue       = errors.New("not in matchmaking queue")
	ErrMatchmakingFailed = errors.New("matchmaking failed")
)
