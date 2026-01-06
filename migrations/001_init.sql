-- Migration: 001_init
-- Description: Initial database schema for board game platform

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname      VARCHAR(20) NOT NULL,
    profile_image VARCHAR(500),
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    last_login_at TIMESTAMPTZ,
    status        VARCHAR(20) DEFAULT 'active'
);

CREATE INDEX IF NOT EXISTS idx_users_nickname ON users(nickname);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- OAuth accounts table
CREATE TABLE IF NOT EXISTS user_oauth_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider        VARCHAR(20) NOT NULL,
    provider_id     VARCHAR(100) NOT NULL,
    provider_email  VARCHAR(255),
    created_at      TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(provider, provider_id)
);

CREATE INDEX IF NOT EXISTS idx_user_oauth_accounts_user_id ON user_oauth_accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_user_oauth_accounts_provider ON user_oauth_accounts(provider, provider_id);

-- Guest sessions table
CREATE TABLE IF NOT EXISTS guest_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    temp_nickname   VARCHAR(20) NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_guest_sessions_expires_at ON guest_sessions(expires_at);

-- Game types table
CREATE TABLE IF NOT EXISTS game_types (
    id            VARCHAR(30) PRIMARY KEY,
    name          VARCHAR(50) NOT NULL,
    min_players   INT NOT NULL,
    max_players   INT NOT NULL,
    description   TEXT,
    is_active     BOOLEAN DEFAULT true
);

-- Insert default game types
INSERT INTO game_types (id, name, min_players, max_players, description, is_active) VALUES
    ('dalmuti', '달무티', 4, 8, '계급 카드 게임', true),
    ('loveletter', '러브레터', 2, 4, '추리 카드 게임', false),
    ('bang', '뱅', 4, 7, '서부 정체 숨김 게임', false),
    ('dobble', '도블', 2, 8, '실시간 심볼 찾기', false),
    ('blitz', '블리츠', 2, 4, '실시간 카드 매칭', false)
ON CONFLICT (id) DO NOTHING;

-- Rooms table
CREATE TABLE IF NOT EXISTS rooms (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_type     VARCHAR(30) REFERENCES game_types(id),
    host_id       UUID REFERENCES users(id),
    title         VARCHAR(50) NOT NULL,
    password_hash VARCHAR(100),
    max_players   INT NOT NULL,
    status        VARCHAR(20) DEFAULT 'waiting',
    created_at    TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT valid_max_players CHECK (max_players >= 2 AND max_players <= 8)
);

CREATE INDEX IF NOT EXISTS idx_rooms_game_type ON rooms(game_type);
CREATE INDEX IF NOT EXISTS idx_rooms_status ON rooms(status);
CREATE INDEX IF NOT EXISTS idx_rooms_created_at ON rooms(created_at DESC);

-- Room participants table
CREATE TABLE IF NOT EXISTS room_participants (
    room_id       UUID REFERENCES rooms(id) ON DELETE CASCADE,
    user_id       UUID REFERENCES users(id),
    nickname      VARCHAR(20) NOT NULL,
    is_ready      BOOLEAN DEFAULT false,
    joined_at     TIMESTAMPTZ DEFAULT NOW(),

    PRIMARY KEY (room_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_room_participants_room_id ON room_participants(room_id);
CREATE INDEX IF NOT EXISTS idx_room_participants_user_id ON room_participants(user_id);

-- User game stats table
CREATE TABLE IF NOT EXISTS user_game_stats (
    user_id     UUID REFERENCES users(id) ON DELETE CASCADE,
    game_type   VARCHAR(30) REFERENCES game_types(id),
    play_count  INT DEFAULT 0,
    win_count   INT DEFAULT 0,
    extra_stats JSONB DEFAULT '{}',

    PRIMARY KEY (user_id, game_type)
);

-- Game logs table
CREATE TABLE IF NOT EXISTS game_logs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_type    VARCHAR(30) NOT NULL,
    room_id      UUID,
    started_at   TIMESTAMPTZ NOT NULL,
    ended_at     TIMESTAMPTZ,
    player_count INT NOT NULL,
    result       JSONB NOT NULL,
    players      JSONB NOT NULL,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_game_logs_game_type ON game_logs(game_type);
CREATE INDEX IF NOT EXISTS idx_game_logs_created_at ON game_logs(created_at DESC);

-- Updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply updated_at trigger to users table
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
