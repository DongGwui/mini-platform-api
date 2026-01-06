# Domain Layer

핵심 비즈니스 로직. 외부 의존성 없음.

## 구조

```
domain/
├── entity/      # 도메인 엔티티
├── repository/  # 리포지토리 인터페이스
└── value/       # 값 객체
```

## 엔티티 (`entity/`)

| 엔티티 | 설명 | 주요 메서드 |
|--------|------|-------------|
| `User` | 사용자 | `NewUser`, `UpdateNickname`, `SetStatus` |
| `GuestSession` | 게스트 세션 | `NewGuestSession`, `IsExpired`, `Extend` |
| `Room` | 게임 방 | `AddParticipant`, `SetParticipantReady`, `CanStart`, `StartGame` |
| `Participant` | 방 참가자 | `NewParticipant`, `SetReady` |
| `GameType` | 게임 타입 정의 | `NewGameType` |
| `GameLog` | 게임 결과 로그 | `NewGameLog`, `EndGame`, `GetWinner` |
| `UserGameStats` | 사용자 통계 | `NewUserGameStats`, `RecordGame` |

## 값 객체 (`value/`)

| 값 객체 | 설명 |
|---------|------|
| `UserID`, `RoomID`, `GuestSessionID` | UUID 기반 식별자 |
| `RoomStatus` | `waiting`, `playing`, `finished` |
| `UserStatus` | `active`, `inactive`, `banned` |
| `OAuthProvider` | `google`, `discord` |

## 리포지토리 인터페이스 (`repository/`)

- `UserRepository`: 사용자 CRUD, OAuth 계정 관리
- `GuestSessionRepository`: 게스트 세션 관리
- `RoomRepository`: 방 CRUD, 참가자 관리
- `GameTypeRepository`, `GameStatsRepository`, `GameLogRepository`

## 테스트

```bash
go test ./internal/domain/... -v -cover
```

커버리지: entity 65.2%, value 86.5%
