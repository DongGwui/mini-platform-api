package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	authUC "github.com/mini-platform/api/internal/application/usecase/auth"
	roomUC "github.com/mini-platform/api/internal/application/usecase/room"
	userUC "github.com/mini-platform/api/internal/application/usecase/user"
	"github.com/mini-platform/api/internal/domain/repository"
	"github.com/mini-platform/api/internal/infrastructure/auth"
	redisCache "github.com/mini-platform/api/internal/infrastructure/cache/redis"
	"github.com/mini-platform/api/internal/infrastructure/persistence/postgres"
	"github.com/mini-platform/api/internal/interface/http/handler"
	"github.com/mini-platform/api/internal/interface/http/router"
	"github.com/mini-platform/api/internal/interface/middleware"
)

// Container holds all application dependencies
type Container struct {
	// Database connections
	DB    *pgxpool.Pool
	Redis *redis.Client

	// Infrastructure services
	JWTService     *auth.JWTService
	OAuthService   *auth.OAuthService
	SessionCache   *redisCache.RedisSessionCache
	TokenBlacklist *redisCache.TokenBlacklist

	// Repositories (interfaces)
	UserRepo      repository.UserRepository
	RoomRepo      repository.RoomRepository
	GameTypeRepo  repository.GameTypeRepository
	GameStatsRepo repository.GameStatsRepository
	GameLogRepo   repository.GameLogRepository
	GuestRepo     repository.GuestSessionRepository

	// Use Cases - Auth
	OAuthLoginUC   *authUC.OAuthLoginUseCase
	GuestLoginUC   *authUC.GuestLoginUseCase
	RefreshTokenUC *authUC.RefreshTokenUseCase
	LogoutUC       *authUC.LogoutUseCase

	// Use Cases - User
	GetProfileUC    *userUC.GetProfileUseCase
	UpdateProfileUC *userUC.UpdateProfileUseCase
	GetStatsUC      *userUC.GetStatsUseCase

	// Use Cases - Room
	CreateRoomUC   *roomUC.CreateRoomUseCase
	JoinRoomUC     *roomUC.JoinRoomUseCase
	LeaveRoomUC    *roomUC.LeaveRoomUseCase
	ListRoomsUC    *roomUC.ListRoomsUseCase
	GetRoomUC      *roomUC.GetRoomUseCase
	SetReadyUC     *roomUC.SetReadyUseCase
	StartGameUC    *roomUC.StartGameUseCase
	TransferHostUC *roomUC.TransferHostUseCase
	KickPlayerUC   *roomUC.KickPlayerUseCase

	// Handlers
	AuthHandler *handler.AuthHandler
	UserHandler *handler.UserHandler
	RoomHandler *handler.RoomHandler

	// Middleware
	AuthMiddleware *middleware.AuthMiddleware
}

// NewContainer creates a new dependency container
func NewContainer(cfg *Config) (*Container, error) {
	c := &Container{}

	// Initialize database connections
	if err := c.initDatabase(cfg); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize infrastructure services
	c.initInfrastructure(cfg)

	// Initialize repositories
	c.initRepositories()

	// Initialize use cases
	c.initUseCases()

	// Initialize handlers
	c.initHandlers()

	// Initialize middleware
	c.initMiddleware()

	return c, nil
}

func (c *Container) initDatabase(cfg *Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PostgreSQL
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	c.DB = pool
	log.Println("Connected to PostgreSQL")

	// Redis
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	c.Redis = redis.NewClient(opts)

	if err := c.Redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Connected to Redis")

	return nil
}

func (c *Container) initInfrastructure(cfg *Config) {
	// JWT Service
	c.JWTService = auth.NewJWTService(auth.JWTConfig{
		SecretKey:            cfg.JWTSecret,
		AccessTokenDuration:  15 * time.Minute,
		RefreshTokenDuration: 7 * 24 * time.Hour,
		Issuer:               "mini-platform",
	})

	// OAuth Service
	c.OAuthService = auth.NewOAuthService(auth.OAuthConfig{
		Google: auth.ProviderConfig{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
		},
		Discord: auth.ProviderConfig{
			ClientID:     cfg.DiscordClientID,
			ClientSecret: cfg.DiscordClientSecret,
			RedirectURL:  cfg.DiscordRedirectURL,
		},
	})

	// Redis caches
	c.SessionCache = redisCache.NewRedisSessionCache(c.Redis)
	c.TokenBlacklist = redisCache.NewTokenBlacklist(c.Redis)
}

func (c *Container) initRepositories() {
	c.UserRepo = postgres.NewPostgresUserRepository(c.DB)
	c.RoomRepo = postgres.NewPostgresRoomRepository(c.DB)
	c.GameTypeRepo = postgres.NewPostgresGameTypeRepository(c.DB)
	c.GameStatsRepo = postgres.NewPostgresGameStatsRepository(c.DB)
	c.GameLogRepo = postgres.NewPostgresGameLogRepository(c.DB)
	c.GuestRepo = postgres.NewPostgresGuestSessionRepository(c.DB)
}

func (c *Container) initUseCases() {
	// Auth
	c.OAuthLoginUC = authUC.NewOAuthLoginUseCase(
		c.UserRepo,
		c.OAuthService,
		c.JWTService,
	)
	c.GuestLoginUC = authUC.NewGuestLoginUseCase(
		c.GuestRepo,
		c.JWTService,
	)
	c.RefreshTokenUC = authUC.NewRefreshTokenUseCase(
		c.UserRepo,
		c.GuestRepo,
		c.JWTService,
		c.TokenBlacklist,
	)
	c.LogoutUC = authUC.NewLogoutUseCase(
		c.GuestRepo,
		c.JWTService,
		c.SessionCache,
		c.TokenBlacklist,
	)

	// User
	c.GetProfileUC = userUC.NewGetProfileUseCase(c.UserRepo)
	c.UpdateProfileUC = userUC.NewUpdateProfileUseCase(c.UserRepo)
	c.GetStatsUC = userUC.NewGetStatsUseCase(c.GameStatsRepo)

	// Room (notifier is nil for now, will be set when WebSocket is implemented)
	c.CreateRoomUC = roomUC.NewCreateRoomUseCase(c.RoomRepo, c.GameTypeRepo, nil)
	c.JoinRoomUC = roomUC.NewJoinRoomUseCase(c.RoomRepo, nil)
	c.LeaveRoomUC = roomUC.NewLeaveRoomUseCase(c.RoomRepo, nil)
	c.ListRoomsUC = roomUC.NewListRoomsUseCase(c.RoomRepo)
	c.GetRoomUC = roomUC.NewGetRoomUseCase(c.RoomRepo)
	c.SetReadyUC = roomUC.NewSetReadyUseCase(c.RoomRepo, nil)
	c.StartGameUC = roomUC.NewStartGameUseCase(c.RoomRepo, c.GameTypeRepo, c.GameLogRepo, nil)
	c.TransferHostUC = roomUC.NewTransferHostUseCase(c.RoomRepo, nil)
	c.KickPlayerUC = roomUC.NewKickPlayerUseCase(c.RoomRepo, nil)
}

func (c *Container) initHandlers() {
	c.AuthHandler = handler.NewAuthHandler(
		c.OAuthLoginUC,
		c.GuestLoginUC,
		c.RefreshTokenUC,
		c.LogoutUC,
		c.OAuthService,
	)
	c.UserHandler = handler.NewUserHandler(
		c.GetProfileUC,
		c.UpdateProfileUC,
		c.GetStatsUC,
	)
	c.RoomHandler = handler.NewRoomHandler(
		c.CreateRoomUC,
		c.JoinRoomUC,
		c.LeaveRoomUC,
		c.ListRoomsUC,
		c.GetRoomUC,
		c.SetReadyUC,
		c.StartGameUC,
		c.TransferHostUC,
		c.KickPlayerUC,
	)
}

func (c *Container) initMiddleware() {
	c.AuthMiddleware = middleware.NewAuthMiddleware(c.JWTService)
}

// Router returns the configured HTTP router
func (c *Container) Router() router.Config {
	return router.Config{
		AuthHandler: c.AuthHandler,
		UserHandler: c.UserHandler,
		RoomHandler: c.RoomHandler,
		AuthMW:      c.AuthMiddleware,
	}
}

// Close closes all connections
func (c *Container) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
	if c.Redis != nil {
		c.Redis.Close()
	}
}
