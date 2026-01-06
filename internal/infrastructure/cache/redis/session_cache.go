package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/mini-platform/api/internal/domain/value"
)

const (
	// Key prefixes
	sessionPrefix      = "session:"
	userSessionPrefix  = "user_session:"
	guestSessionPrefix = "guest_session:"
	roomPresencePrefix = "room_presence:"
	userPresencePrefix = "user_presence:"

	// Default TTLs
	defaultSessionTTL      = 24 * time.Hour
	defaultGuestSessionTTL = 24 * time.Hour
	defaultPresenceTTL     = 5 * time.Minute
)

// SessionData represents stored session data
type SessionData struct {
	UserID      string `json:"user_id,omitempty"`
	GuestID     string `json:"guest_id,omitempty"`
	IsGuest     bool   `json:"is_guest"`
	Nickname    string `json:"nickname"`
	CreatedAt   int64  `json:"created_at"`
	LastSeenAt  int64  `json:"last_seen_at"`
}

// RedisSessionCache implements session caching with Redis
type RedisSessionCache struct {
	client *redis.Client
}

// NewRedisSessionCache creates a new Redis session cache
func NewRedisSessionCache(client *redis.Client) *RedisSessionCache {
	return &RedisSessionCache{client: client}
}

// SetSession stores a user session
func (c *RedisSessionCache) SetSession(ctx context.Context, sessionID string, userID value.UserID, nickname string) error {
	data := SessionData{
		UserID:     userID.String(),
		IsGuest:    false,
		Nickname:   nickname,
		CreatedAt:  time.Now().Unix(),
		LastSeenAt: time.Now().Unix(),
	}

	return c.setSessionData(ctx, sessionID, &data, defaultSessionTTL)
}

// SetGuestSession stores a guest session
func (c *RedisSessionCache) SetGuestSession(ctx context.Context, sessionID string, guestID value.GuestSessionID, nickname string) error {
	data := SessionData{
		GuestID:    guestID.String(),
		IsGuest:    true,
		Nickname:   nickname,
		CreatedAt:  time.Now().Unix(),
		LastSeenAt: time.Now().Unix(),
	}

	return c.setSessionData(ctx, sessionID, &data, defaultGuestSessionTTL)
}

// GetSession retrieves session data
func (c *RedisSessionCache) GetSession(ctx context.Context, sessionID string) (*SessionData, error) {
	key := sessionPrefix + sessionID

	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// DeleteSession removes a session
func (c *RedisSessionCache) DeleteSession(ctx context.Context, sessionID string) error {
	key := sessionPrefix + sessionID

	// Get session to find user/guest ID for cleanup
	session, err := c.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	pipe := c.client.Pipeline()
	pipe.Del(ctx, key)

	// Clean up user session mapping
	if session != nil {
		if session.IsGuest {
			pipe.Del(ctx, guestSessionPrefix+session.GuestID)
		} else {
			pipe.SRem(ctx, userSessionPrefix+session.UserID, sessionID)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// RefreshSession extends session TTL and updates last seen
func (c *RedisSessionCache) RefreshSession(ctx context.Context, sessionID string) error {
	session, err := c.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session not found")
	}

	session.LastSeenAt = time.Now().Unix()

	ttl := defaultSessionTTL
	if session.IsGuest {
		ttl = defaultGuestSessionTTL
	}

	return c.setSessionData(ctx, sessionID, session, ttl)
}

// GetUserSessions returns all session IDs for a user
func (c *RedisSessionCache) GetUserSessions(ctx context.Context, userID value.UserID) ([]string, error) {
	key := userSessionPrefix + userID.String()
	return c.client.SMembers(ctx, key).Result()
}

// DeleteAllUserSessions removes all sessions for a user
func (c *RedisSessionCache) DeleteAllUserSessions(ctx context.Context, userID value.UserID) error {
	sessions, err := c.GetUserSessions(ctx, userID)
	if err != nil {
		return err
	}

	if len(sessions) == 0 {
		return nil
	}

	pipe := c.client.Pipeline()
	for _, sessionID := range sessions {
		pipe.Del(ctx, sessionPrefix+sessionID)
	}
	pipe.Del(ctx, userSessionPrefix+userID.String())

	_, err = pipe.Exec(ctx)
	return err
}

// SetUserPresence sets user online presence in a room
func (c *RedisSessionCache) SetUserPresence(ctx context.Context, userID value.UserID, roomID value.RoomID) error {
	pipe := c.client.Pipeline()

	// Add user to room presence set
	roomKey := roomPresencePrefix + roomID.String()
	pipe.SAdd(ctx, roomKey, userID.String())
	pipe.Expire(ctx, roomKey, defaultPresenceTTL)

	// Store user's current room
	userKey := userPresencePrefix + userID.String()
	pipe.Set(ctx, userKey, roomID.String(), defaultPresenceTTL)

	_, err := pipe.Exec(ctx)
	return err
}

// RemoveUserPresence removes user presence from a room
func (c *RedisSessionCache) RemoveUserPresence(ctx context.Context, userID value.UserID, roomID value.RoomID) error {
	pipe := c.client.Pipeline()

	roomKey := roomPresencePrefix + roomID.String()
	pipe.SRem(ctx, roomKey, userID.String())

	userKey := userPresencePrefix + userID.String()
	pipe.Del(ctx, userKey)

	_, err := pipe.Exec(ctx)
	return err
}

// GetRoomPresence returns all online users in a room
func (c *RedisSessionCache) GetRoomPresence(ctx context.Context, roomID value.RoomID) ([]string, error) {
	key := roomPresencePrefix + roomID.String()
	return c.client.SMembers(ctx, key).Result()
}

// GetUserCurrentRoom returns the room a user is currently in
func (c *RedisSessionCache) GetUserCurrentRoom(ctx context.Context, userID value.UserID) (*value.RoomID, error) {
	key := userPresencePrefix + userID.String()

	roomIDStr, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	roomID, err := value.ParseRoomID(roomIDStr)
	if err != nil {
		return nil, err
	}

	return &roomID, nil
}

// RefreshPresence extends presence TTL
func (c *RedisSessionCache) RefreshPresence(ctx context.Context, userID value.UserID, roomID value.RoomID) error {
	pipe := c.client.Pipeline()

	roomKey := roomPresencePrefix + roomID.String()
	pipe.Expire(ctx, roomKey, defaultPresenceTTL)

	userKey := userPresencePrefix + userID.String()
	pipe.Expire(ctx, userKey, defaultPresenceTTL)

	_, err := pipe.Exec(ctx)
	return err
}

// Internal helper methods

func (c *RedisSessionCache) setSessionData(ctx context.Context, sessionID string, data *SessionData, ttl time.Duration) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	key := sessionPrefix + sessionID
	pipe := c.client.Pipeline()
	pipe.Set(ctx, key, jsonData, ttl)

	// Maintain user/guest session mapping
	if data.IsGuest {
		pipe.Set(ctx, guestSessionPrefix+data.GuestID, sessionID, ttl)
	} else {
		pipe.SAdd(ctx, userSessionPrefix+data.UserID, sessionID)
		pipe.Expire(ctx, userSessionPrefix+data.UserID, ttl)
	}

	_, err = pipe.Exec(ctx)
	return err
}

// TokenBlacklist manages revoked tokens
type TokenBlacklist struct {
	client *redis.Client
}

// NewTokenBlacklist creates a new token blacklist
func NewTokenBlacklist(client *redis.Client) *TokenBlacklist {
	return &TokenBlacklist{client: client}
}

// Add adds a token to the blacklist
func (b *TokenBlacklist) Add(ctx context.Context, tokenID string, expiry time.Duration) error {
	key := "blacklist:" + tokenID
	return b.client.Set(ctx, key, "1", expiry).Err()
}

// IsBlacklisted checks if a token is blacklisted
func (b *TokenBlacklist) IsBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	key := "blacklist:" + tokenID
	exists, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// RateLimiter implements rate limiting with Redis
type RateLimiter struct {
	client *redis.Client
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(client *redis.Client) *RateLimiter {
	return &RateLimiter{client: client}
}

// Allow checks if an action is allowed under rate limit
func (r *RateLimiter) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	fullKey := "ratelimit:" + key
	now := time.Now().UnixNano()
	windowStart := now - window.Nanoseconds()

	pipe := r.client.Pipeline()

	// Remove old entries
	pipe.ZRemRangeByScore(ctx, fullKey, "0", fmt.Sprintf("%d", windowStart))

	// Count current entries
	countCmd := pipe.ZCard(ctx, fullKey)

	// Add new entry
	pipe.ZAdd(ctx, fullKey, redis.Z{Score: float64(now), Member: now})

	// Set expiry
	pipe.Expire(ctx, fullKey, window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	count := countCmd.Val()
	return count < limit, nil
}

// GetRemaining returns remaining requests in the window
func (r *RateLimiter) GetRemaining(ctx context.Context, key string, limit int64, window time.Duration) (int64, error) {
	fullKey := "ratelimit:" + key
	now := time.Now().UnixNano()
	windowStart := now - window.Nanoseconds()

	// Clean old entries and count
	pipe := r.client.Pipeline()
	pipe.ZRemRangeByScore(ctx, fullKey, "0", fmt.Sprintf("%d", windowStart))
	countCmd := pipe.ZCard(ctx, fullKey)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	remaining := limit - countCmd.Val()
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}
