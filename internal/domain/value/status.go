package value

// RoomStatus represents the status of a room
type RoomStatus string

const (
	RoomStatusWaiting  RoomStatus = "waiting"
	RoomStatusPlaying  RoomStatus = "playing"
	RoomStatusFinished RoomStatus = "finished"
)

// IsValid checks if RoomStatus is valid
func (s RoomStatus) IsValid() bool {
	switch s {
	case RoomStatusWaiting, RoomStatusPlaying, RoomStatusFinished:
		return true
	}
	return false
}

// String returns string representation of RoomStatus
func (s RoomStatus) String() string {
	return string(s)
}

// UserStatus represents the status of a user
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
)

// IsValid checks if UserStatus is valid
func (s UserStatus) IsValid() bool {
	switch s {
	case UserStatusActive, UserStatusInactive, UserStatusBanned:
		return true
	}
	return false
}

// String returns string representation of UserStatus
func (s UserStatus) String() string {
	return string(s)
}

// CanLogin checks if user with this status can login
func (s UserStatus) CanLogin() bool {
	return s == UserStatusActive
}
