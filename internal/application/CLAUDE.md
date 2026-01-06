# Application Layer

비즈니스 유스케이스. domain만 의존.

## 구조

```
application/
├── dto/      # Data Transfer Objects
├── port/     # 알림 포트 인터페이스
└── usecase/  # 유스케이스 구현
    ├── auth/
    ├── user/
    └── room/
```

## DTOs (`dto/`)

| 파일 | 주요 구조체 |
|------|-------------|
| `auth_dto.go` | `OAuthLoginRequest/Response`, `GuestLoginRequest/Response`, `TokenResponse` |
| `user_dto.go` | `UserResponse`, `GetProfileRequest`, `UpdateProfileRequest` |
| `room_dto.go` | `CreateRoomRequest`, `JoinRoomRequest`, `RoomResponse`, `ParticipantResponse` |
| `game_dto.go` | `GameTypeResponse`, `GameLogResponse`, `GameActionRequest` |

## Notification Ports (`port/`)

WebSocket 알림용 인터페이스:
- `RoomNotifier`: 방 이벤트 (입장, 퇴장, 준비, 호스트 변경)
- `GameNotifier`: 게임 이벤트 (시작, 상태, 턴, 종료)
- `ChatNotifier`: 채팅 메시지
- `UserNotifier`: 사용자 알림

## UseCases

### Auth (`usecase/auth/`)
| UseCase | 설명 |
|---------|------|
| `OAuthLoginUseCase` | OAuth 로그인, 신규 사용자 생성 |
| `GuestLoginUseCase` | 게스트 세션 생성 |
| `RefreshTokenUseCase` | 토큰 갱신, 블랙리스트 확인 |
| `LogoutUseCase` | 로그아웃, 토큰 무효화 |

### User (`usecase/user/`)
| UseCase | 설명 |
|---------|------|
| `GetProfileUseCase` | 프로필 조회 |
| `UpdateProfileUseCase` | 닉네임, 프로필 이미지 수정 |
| `GetStatsUseCase` | 게임 통계 조회 |

### Room (`usecase/room/`)
| UseCase | 설명 |
|---------|------|
| `CreateRoomUseCase` | 방 생성, 게임 타입 검증 |
| `JoinRoomUseCase` | 방 참가, 비밀번호 확인 |
| `LeaveRoomUseCase` | 방 나가기, 호스트 이전 |
| `SetReadyUseCase` | 준비 상태 변경 |
| `StartGameUseCase` | 게임 시작, 게임 로그 생성 |
| `ListRoomsUseCase` | 방 목록 (필터, 페이지네이션) |

## 사용 패턴

```go
uc := room.NewCreateRoomUseCase(roomRepo, gameTypeRepo, notifier)
response, err := uc.Execute(ctx, dto.CreateRoomRequest{...})
```
