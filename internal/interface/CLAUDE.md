# Interface Layer

HTTP/WebSocket 프레젠테이션 레이어. application 유스케이스 호출.

## 구조

```
interface/
├── http/
│   ├── handler/    # HTTP 핸들러
│   ├── response/   # 응답 헬퍼
│   └── router/     # 라우터 설정
├── middleware/     # 미들웨어
└── websocket/      # WebSocket (Phase 5)
```

## HTTP Handlers (`http/handler/`)

| 핸들러 | 엔드포인트 | 설명 |
|--------|------------|------|
| `AuthHandler` | `/api/v1/auth/*` | OAuth, 게스트 로그인, 토큰 관리 |
| `UserHandler` | `/api/v1/users/*` | 프로필, 통계 조회/수정 |
| `RoomHandler` | `/api/v1/rooms/*` | 방 CRUD, 참가, 게임 시작 |

## Middleware (`middleware/`)

| 미들웨어 | 설명 |
|----------|------|
| `AuthMiddleware` | JWT 인증, 컨텍스트에 사용자 정보 저장 |
| `CORS` | Cross-Origin 요청 허용 |
| `Logging` | 요청 로깅 (메서드, 경로, 상태, 시간) |
| `Recovery` | 패닉 복구 |
| `RequestID` | 요청 ID 생성/전파 |

### 인증 컨텍스트 접근

```go
userID := middleware.GetUserID(ctx)
claims := middleware.GetClaims(ctx)
isGuest := middleware.IsGuest(ctx)
nickname := middleware.GetNickname(ctx)
```

## Response Helpers (`http/response/`)

```go
response.Success(w, data)           // 200 OK
response.Created(w, data)           // 201 Created
response.NoContent(w)               // 204 No Content
response.WithMeta(w, data, meta)    // 200 with pagination
response.BadRequest(w, msg)         // 400
response.Unauthorized(w, msg)       // 401
response.NotFound(w, msg)           // 404
response.FromError(w, err)          // 도메인 에러 → HTTP 응답 매핑
```

## API Endpoints

### Auth
- `GET /api/v1/auth/{provider}` - OAuth URL 조회
- `GET /api/v1/auth/{provider}/callback` - OAuth 콜백
- `POST /api/v1/auth/guest` - 게스트 로그인
- `POST /api/v1/auth/refresh` - 토큰 갱신
- `POST /api/v1/auth/logout` - 로그아웃 (인증 필요)
- `GET /api/v1/auth/me` - 현재 사용자 정보 (인증 필요)

### Users
- `GET /api/v1/users/me` - 내 프로필 (인증 필요)
- `PATCH /api/v1/users/me` - 프로필 수정 (인증 필요)
- `GET /api/v1/users/me/stats` - 내 통계 (인증 필요)
- `GET /api/v1/users/{id}` - 사용자 프로필
- `GET /api/v1/users/{id}/stats` - 사용자 통계

### Rooms
- `GET /api/v1/rooms` - 방 목록
- `GET /api/v1/rooms/{id}` - 방 상세
- `POST /api/v1/rooms` - 방 생성 (인증 필요)
- `POST /api/v1/rooms/{id}/join` - 방 참가 (인증 필요)
- `POST /api/v1/rooms/{id}/leave` - 방 나가기 (인증 필요)
- `POST /api/v1/rooms/{id}/ready` - 준비 상태 변경 (인증 필요)
- `POST /api/v1/rooms/{id}/start` - 게임 시작 (인증 필요, 호스트만)
- `POST /api/v1/rooms/{id}/transfer-host` - 호스트 이전 (인증 필요, 호스트만)
- `POST /api/v1/rooms/{id}/kick` - 강퇴 (인증 필요, 호스트만)

## 테스트

```bash
go test ./internal/interface/... -v -cover
```
