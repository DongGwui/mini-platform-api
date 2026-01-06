# Implementation Plan: Board Game Platform API

**Status**: 🔄 In Progress
**Started**: 2026-01-07
**Last Updated**: 2026-01-07

---

**⚠️ CRITICAL INSTRUCTIONS**: After completing each phase:
1. ✅ Check off completed task checkboxes
2. 🧪 Run all quality gate validation commands
3. ⚠️ Verify ALL quality gate items pass
4. 📅 Update "Last Updated" date above
5. 📝 Document learnings in Notes section
6. ➡️ Only then proceed to next phase

⛔ **DO NOT skip quality gates or proceed with failing checks**

---

## 📋 Overview

### Feature Description
웹 브라우저에서 플레이 가능한 멀티플레이어 보드게임 플랫폼 API를 클린 아키텍처(DDD 스타일)로 구축합니다.

### Success Criteria
- [x] Domain Layer 구현 (엔티티, 값 객체, 리포지토리 인터페이스)
- [x] Infrastructure Layer 구현 (PostgreSQL, Redis, JWT, OAuth)
- [x] Application Layer 구현 (DTO, Port, UseCase)
- [ ] Interface Layer 구현 (HTTP Handlers, Middleware)
- [ ] WebSocket 실시간 통신 구현
- [ ] 달무티 게임 엔진 구현
- [ ] Integration & E2E 테스트 완료

### User Impact
- 실시간 멀티플레이어 보드게임 경험 제공
- OAuth 로그인으로 편리한 접근성
- 게스트 모드로 즉시 플레이 가능

---

## 🏗️ Architecture Decisions

| Decision | Rationale | Trade-offs |
|----------|-----------|------------|
| DDD Style Clean Architecture | 비즈니스 로직 분리, 테스트 용이성 | 초기 boilerplate 증가 |
| Repository Pattern | DB 추상화, mock 테스트 가능 | 추가 인터페이스 레이어 |
| Constructor Injection | 명시적 의존성, 테스트 용이 | 생성자 파라미터 증가 |
| Game Engine Interface | 다양한 게임 타입 지원 | 추상화 오버헤드 |
| WebSocket Hub Pattern | 중앙화된 연결 관리 | 메모리 관리 필요 |

---

## 📦 Dependencies

### Required Before Starting
- [x] PostgreSQL 연결 설정 (`pkg/database/postgres.go`)
- [x] Redis 연결 설정 (`pkg/database/redis.go`)
- [x] DB 스키마 마이그레이션 (`migrations/001_init.sql`)

### External Dependencies (go.mod)
```
github.com/jackc/pgx/v5          // PostgreSQL driver
github.com/redis/go-redis/v9     // Redis client
github.com/golang-jwt/jwt/v5     // JWT 토큰
github.com/gorilla/websocket     // WebSocket (Phase 5)
github.com/google/uuid           // UUID 생성
golang.org/x/oauth2              // OAuth2 클라이언트
```

---

## 🧪 Test Strategy

### Test Pyramid for This Feature
| Test Type | Coverage Target | Purpose |
|-----------|-----------------|---------|
| **Unit Tests** | ≥80% | Entity, Value Object, UseCase |
| **Integration Tests** | Critical paths | Repository, Full flow |
| **E2E Tests** | Key user flows | HTTP/WebSocket 통합 |

### Coverage Commands
```bash
# Unit tests with coverage
go test ./internal/... -v -cover -coverprofile=coverage.out

# View coverage report
go tool cover -html=coverage.out -o coverage.html

# Current coverage
# entity 65.2%, value 86.5%, auth 44.0%
```

---

## 🚀 Implementation Phases

---

### Phase 1: Domain Layer ✅
**Goal**: 핵심 도메인 엔티티, 값 객체, 리포지토리 인터페이스 정의
**Status**: ✅ Complete

#### Implemented Files

**Value Objects** (`internal/domain/value/`):
- [x] `ids.go` - UserID, RoomID, GuestSessionID
- [x] `status.go` - RoomStatus, UserStatus
- [x] `oauth.go` - OAuthProvider
- [x] `errors.go` - 도메인 에러
- [x] `ids_test.go`, `status_test.go`, `oauth_test.go`

**Entities** (`internal/domain/entity/`):
- [x] `user.go` - 사용자 엔티티
- [x] `guest.go` - 게스트 세션 엔티티
- [x] `room.go` - 방 엔티티
- [x] `participant.go` - 참가자 엔티티
- [x] `game_type.go` - 게임 타입 엔티티
- [x] `game_stats.go` - 게임 통계 엔티티
- [x] `game_log.go` - 게임 로그 엔티티
- [x] `user_test.go`, `guest_test.go`, `room_test.go`

**Repository Interfaces** (`internal/domain/repository/`):
- [x] `user_repository.go`
- [x] `room_repository.go`
- [x] `game_repository.go`

**Shared Errors** (`internal/shared/errors/`):
- [x] `domain_errors.go`

#### Quality Gate ✅
- [x] 빌드 성공
- [x] 테스트 통과 (entity 65.2%, value 86.5%)

---

### Phase 2: Infrastructure Layer ✅
**Goal**: Repository 인터페이스의 PostgreSQL/Redis 구현
**Status**: ✅ Complete

#### Implemented Files

**DB Models** (`internal/infrastructure/persistence/model/`):
- [x] `user_model.go` - UserRow, OAuthAccountRow, GuestSessionRow
- [x] `room_model.go` - RoomRow, ParticipantRow
- [x] `game_model.go` - GameTypeRow, UserGameStatsRow, GameLogRow

**PostgreSQL Repositories** (`internal/infrastructure/persistence/postgres/`):
- [x] `user_repository.go` - PostgresUserRepository
- [x] `room_repository.go` - PostgresRoomRepository
- [x] `game_repository.go` - PostgresGameTypeRepository, PostgresGameStatsRepository, PostgresGameLogRepository
- [x] `transaction.go` - TxManager

**Redis Cache** (`internal/infrastructure/cache/redis/`):
- [x] `session_cache.go` - RedisSessionCache, TokenBlacklist, RateLimiter

**Auth Services** (`internal/infrastructure/auth/`):
- [x] `jwt_service.go` - JWTService
- [x] `oauth_service.go` - OAuthService
- [x] `jwt_service_test.go`

#### Quality Gate ✅
- [x] 빌드 성공
- [x] 테스트 통과 (auth 44.0%)

---

### Phase 3: Application Layer ✅
**Goal**: 비즈니스 유스케이스 구현
**Status**: ✅ Complete

#### Implemented Files

**DTOs** (`internal/application/dto/`):
- [x] `auth_dto.go` - OAuth/Guest 로그인, 토큰
- [x] `user_dto.go` - 프로필, 통계
- [x] `room_dto.go` - 방 CRUD
- [x] `game_dto.go` - 게임 타입, 로그, 액션

**Notification Ports** (`internal/application/port/`):
- [x] `notification_port.go` - RoomNotifier, GameNotifier, ChatNotifier, UserNotifier

**Auth UseCases** (`internal/application/usecase/auth/`):
- [x] `oauth_login.go` - OAuthLoginUseCase
- [x] `guest_login.go` - GuestLoginUseCase
- [x] `refresh_token.go` - RefreshTokenUseCase
- [x] `logout.go` - LogoutUseCase

**User UseCases** (`internal/application/usecase/user/`):
- [x] `get_profile.go` - GetProfileUseCase
- [x] `update_profile.go` - UpdateProfileUseCase
- [x] `get_stats.go` - GetStatsUseCase

**Room UseCases** (`internal/application/usecase/room/`):
- [x] `create_room.go` - CreateRoomUseCase
- [x] `join_room.go` - JoinRoomUseCase
- [x] `leave_room.go` - LeaveRoomUseCase, KickPlayerUseCase
- [x] `list_rooms.go` - ListRoomsUseCase, GetRoomUseCase
- [x] `set_ready.go` - SetReadyUseCase, TransferHostUseCase
- [x] `start_game.go` - StartGameUseCase

#### Quality Gate ✅
- [x] 빌드 성공
- [x] 모든 UseCase 구현 완료

---

### Phase 4: Interface Layer (HTTP Handlers)
**Goal**: HTTP API 엔드포인트 구현
**Status**: ⏳ Pending

#### Tasks

**🔴 RED: Write Failing Tests First**
- [ ] **Test 4.1**: Auth Handler 테스트
  - File: `internal/interface/http/handler/auth_handler_test.go`
  - 테스트: OAuth 콜백, 게스트 로그인, 토큰 갱신, 로그아웃

- [ ] **Test 4.2**: Room Handler 테스트
  - File: `internal/interface/http/handler/room_handler_test.go`
  - 테스트: 방 생성, 참가, 나가기, 목록 조회

**🟢 GREEN: Implement to Make Tests Pass**
- [ ] **Task 4.3**: Response Helpers 구현
  - File: `internal/interface/http/response/response.go`

- [ ] **Task 4.4**: Middleware 구현
  - File: `internal/interface/middleware/auth_middleware.go`
  - File: `internal/interface/middleware/cors_middleware.go`
  - File: `internal/interface/middleware/error_middleware.go`

- [ ] **Task 4.5**: HTTP Handlers 구현
  - File: `internal/interface/http/handler/auth_handler.go`
  - File: `internal/interface/http/handler/user_handler.go`
  - File: `internal/interface/http/handler/room_handler.go`
  - File: `internal/interface/http/handler/game_handler.go`

- [ ] **Task 4.6**: Router 구현
  - File: `internal/interface/http/router/router.go`

- [ ] **Task 4.7**: DI Container 및 main.go 리팩토링
  - File: `cmd/server/container.go`
  - File: `cmd/server/main.go`

**🔵 REFACTOR**
- [ ] **Task 4.8**: 에러 매핑, 응답 형식 통일

#### Quality Gate ✋
```bash
go test ./internal/interface/http/... -v -cover
curl http://localhost:8080/health
```

**Checklist:**
- [ ] 모든 API 엔드포인트 동작 확인
- [ ] 인증 미들웨어 동작 확인
- [ ] 에러 응답 형식 일관성

---

### Phase 5: WebSocket & Real-time Features
**Goal**: WebSocket Hub 및 실시간 통신 구현
**Status**: ⏳ Pending

#### Tasks

**🔴 RED: Write Failing Tests First**
- [ ] **Test 5.1**: WebSocket Hub 테스트
  - File: `internal/interface/websocket/hub_test.go`

- [ ] **Test 5.2**: Client 테스트
  - File: `internal/interface/websocket/client_test.go`

**🟢 GREEN: Implement to Make Tests Pass**
- [ ] **Task 5.3**: WebSocket Messages 정의
  - File: `internal/interface/websocket/message.go`

- [ ] **Task 5.4**: WebSocket Hub 구현
  - File: `internal/interface/websocket/hub.go`

- [ ] **Task 5.5**: WebSocket Client 구현
  - File: `internal/interface/websocket/client.go`

- [ ] **Task 5.6**: Message Handler 구현
  - File: `internal/interface/websocket/handler/room_handler.go`
  - File: `internal/interface/websocket/handler/chat_handler.go`

- [ ] **Task 5.7**: Notifier Adapter 구현
  - File: `internal/interface/websocket/adapter/notifier_adapter.go`

- [ ] **Task 5.8**: WebSocket HTTP Handler 구현
  - File: `internal/interface/http/handler/ws_handler.go`

**🔵 REFACTOR**
- [ ] **Task 5.9**: Heartbeat, 재연결 로직 추가

#### Quality Gate ✋
```bash
go test ./internal/interface/websocket/... -v -cover
```

**Checklist:**
- [ ] 다중 클라이언트 연결 테스트
- [ ] 방 입장/퇴장 브로드캐스트 확인
- [ ] 채팅 메시지 전송 확인

---

### Phase 6: Dalmuti Game Engine
**Goal**: 달무티 게임 로직 구현
**Status**: ⏳ Pending

#### Tasks

**🔴 RED: Write Failing Tests First**
- [ ] **Test 6.1**: Card 테스트
  - File: `internal/games/dalmuti/card_test.go`
  - 테스트: 덱 생성, 카드 비교

- [ ] **Test 6.2**: Engine 테스트
  - File: `internal/games/dalmuti/engine_test.go`
  - 테스트: Initialize, ValidateAction, ApplyAction

- [ ] **Test 6.3**: 전체 게임 시나리오 테스트
  - File: `internal/games/dalmuti/scenario_test.go`

**🟢 GREEN: Implement to Make Tests Pass**
- [ ] **Task 6.4**: Game Engine Interface 정의
  - File: `internal/games/engine/game_engine.go`
  - File: `internal/games/engine/registry.go`

- [ ] **Task 6.5**: Dalmuti Cards 구현
  - File: `internal/games/dalmuti/card.go`

- [ ] **Task 6.6**: Dalmuti Player State 구현
  - File: `internal/games/dalmuti/player.go`

- [ ] **Task 6.7**: Dalmuti Game State 구현
  - File: `internal/games/dalmuti/state.go`

- [ ] **Task 6.8**: Dalmuti Actions 구현
  - File: `internal/games/dalmuti/action.go`

- [ ] **Task 6.9**: Dalmuti Engine 구현
  - File: `internal/games/dalmuti/engine.go`

- [ ] **Task 6.10**: Game UseCase 구현
  - File: `internal/application/usecase/game/game_action.go`

- [ ] **Task 6.11**: Game WebSocket Handler 구현
  - File: `internal/interface/websocket/handler/game_handler.go`

**🔵 REFACTOR**
- [ ] **Task 6.12**: 게임 로직 최적화, 엣지 케이스 처리

#### Quality Gate ✋
```bash
go test ./internal/games/... -v -cover -race
```

**Checklist:**
- [ ] 커버리지 ≥85%
- [ ] 4-8인 게임 시나리오 테스트 통과
- [ ] Race condition 없음

---

### Phase 7: Integration & E2E Testing
**Goal**: 전체 시스템 통합 테스트 및 E2E 테스트
**Status**: ⏳ Pending

#### Tasks

- [ ] **Task 7.1**: Test Utilities 구현
  - File: `test/testutil/db.go`
  - File: `test/testutil/fixtures.go`
  - File: `test/testutil/ws_client.go`

- [ ] **Task 7.2**: Integration Tests 작성
  - File: `test/integration/auth_test.go`
  - File: `test/integration/room_test.go`
  - File: `test/integration/game_flow_test.go`

- [ ] **Task 7.3**: E2E Tests 작성
  - File: `test/e2e/complete_game_test.go`
  - File: `test/e2e/websocket_test.go`

- [ ] **Task 7.4**: CI 설정
  - File: `.github/workflows/test.yml`

#### Quality Gate ✋
```bash
# 전체 테스트
go test ./... -v -cover -coverprofile=coverage.out
go tool cover -func=coverage.out | grep total

# Integration
go test -tags=integration ./test/integration/... -v

# E2E
go test -tags=e2e ./test/e2e/... -v
```

**Final Checklist:**
- [ ] 전체 커버리지 ≥80%
- [ ] 모든 API 엔드포인트 E2E 테스트 통과
- [ ] 전체 게임 플로우 테스트 통과

---

## ⚠️ Risk Assessment

| Risk | Probability | Impact | Mitigation Strategy |
|------|-------------|--------|---------------------|
| WebSocket 연결 안정성 | Medium | High | Heartbeat, 재연결 로직 구현 |
| 게임 상태 일관성 | Medium | High | DB 트랜잭션, Redis 락 사용 |
| OAuth 프로바이더 장애 | Low | Medium | 게스트 로그인 폴백 |
| 동시 방 접근 | Medium | Medium | 트랜잭션, 낙관적 락 |

---

## 🔄 Rollback Strategy

### If Phase 4 Fails
- HTTP Handler 코드 제거
- 기존 stub 라우트 유지

### If Phase 5 Fails
- WebSocket 없이 polling 방식으로 대체 가능
- HTTP API만 사용

### If Phase 6 Fails
- 게임 엔진 제외하고 로비 기능만 배포
- 추후 게임 엔진 추가

---

## 📊 Progress Tracking

### Completion Status
- **Phase 1 (Domain)**: ✅ 100%
- **Phase 2 (Infrastructure)**: ✅ 100%
- **Phase 3 (Application)**: ✅ 100%
- **Phase 4 (HTTP Interface)**: ⏳ 0%
- **Phase 5 (WebSocket)**: ⏳ 0%
- **Phase 6 (Game Engine)**: ⏳ 0%
- **Phase 7 (E2E Testing)**: ⏳ 0%

**Overall Progress**: ~43% complete (3/7 phases)

---

## 📝 Notes & Learnings

### Implementation Notes
- Entity method signature 일관성 중요 (CanStart, CurrentPlayerCount 등)
- pgconn.CommandTag vs pgx.CommandTag 구분 필요
- OAuth email은 optional이므로 *string 타입 사용

### Blockers Encountered
- **go.mod 의존성**: `go get` 으로 jwt, oauth2 패키지 추가 해결
- **Entity 메서드 시그니처**: UseCase와 Entity 간 불일치 수정

---

## 📚 References

### Project Documentation
- `/CLAUDE.md` - 프로젝트 개요
- `/internal/domain/CLAUDE.md` - Domain Layer
- `/internal/application/CLAUDE.md` - Application Layer
- `/internal/infrastructure/CLAUDE.md` - Infrastructure Layer

### Critical Files
1. `internal/domain/entity/room.go` - 핵심 비즈니스 로직
2. `internal/domain/repository/room_repository.go` - 리포지토리 인터페이스
3. `internal/application/port/notification_port.go` - 알림 포트

---

## ✅ Final Checklist

**Before marking plan as COMPLETE**:
- [ ] All phases completed with quality gates passed
- [ ] 전체 테스트 커버리지 ≥80%
- [ ] 모든 API 엔드포인트 동작 확인
- [ ] WebSocket 실시간 통신 동작 확인
- [ ] 달무티 게임 전체 플로우 테스트 완료
- [ ] Documentation 갱신 완료

---

**Plan Status**: 🔄 In Progress
**Next Action**: Phase 4 시작 - Interface Layer (HTTP Handlers)
**Blocked By**: None
