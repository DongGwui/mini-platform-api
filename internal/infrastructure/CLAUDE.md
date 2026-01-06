# Infrastructure Layer

외부 시스템 어댑터. domain 리포지토리 인터페이스 구현.

## 구조

```
infrastructure/
├── persistence/
│   ├── model/     # DB Row <-> Entity 변환
│   └── postgres/  # PostgreSQL 리포지토리
├── cache/redis/   # Redis 캐시
└── auth/          # JWT, OAuth 서비스
```

## PostgreSQL (`persistence/postgres/`)

| 리포지토리 | 설명 |
|------------|------|
| `PostgresUserRepository` | 사용자 CRUD, OAuth 계정 |
| `PostgresGuestSessionRepository` | 게스트 세션 |
| `PostgresRoomRepository` | 방, 참가자 관리 (트랜잭션) |
| `PostgresGameTypeRepository` | 게임 타입 조회 |
| `PostgresGameStatsRepository` | 통계 Upsert |
| `PostgresGameLogRepository` | 게임 로그 (JSONB) |

### 트랜잭션 매니저

```go
txManager := NewTxManager(db)
err := txManager.WithTx(ctx, func(tx pgx.Tx) error {
    // 트랜잭션 내 작업
})
```

## DB Models (`persistence/model/`)

Row ↔ Entity 변환:
- `UserRow`, `OAuthAccountRow`, `GuestSessionRow`
- `RoomRow`, `ParticipantRow`
- `GameTypeRow`, `UserGameStatsRow`, `GameLogRow`

## Redis Cache (`cache/redis/`)

| 구조체 | 설명 |
|--------|------|
| `RedisSessionCache` | 세션 저장/조회, 프레즌스 관리 |
| `TokenBlacklist` | 토큰 무효화 |
| `RateLimiter` | 요청 제한 (Sliding Window) |

### 키 패턴
- `session:{id}` - 세션 데이터
- `user_session:{userId}` - 사용자별 세션 목록
- `room_presence:{roomId}` - 방 내 온라인 사용자
- `blacklist:{tokenId}` - 무효화된 토큰

## Auth (`auth/`)

### JWTService
```go
service := NewJWTService(JWTConfig{SecretKey: "...", AccessTokenDuration: 15*time.Minute})
tokenPair, _ := service.GenerateTokenPair(ctx, userID, nickname)
claims, _ := service.ValidateToken(ctx, tokenString)
```

### OAuthService
```go
service := NewOAuthService(OAuthConfig{Google: {...}, Discord: {...}})
url, _ := service.GetAuthURL(provider, state)
userInfo, _ := service.ExchangeCode(ctx, provider, code)
```

## 테스트

```bash
go test ./internal/infrastructure/auth/... -v -cover
```

커버리지: auth 44.0%
