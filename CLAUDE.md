# Mini Platform API

멀티플레이어 보드게임 플랫폼 백엔드 API

## 기술 스택

- **언어**: Go 1.24
- **웹 프레임워크**: net/http (표준 라이브러리)
- **데이터베이스**: PostgreSQL (pgx/v5), Redis (go-redis/v9)
- **인증**: JWT (golang-jwt/jwt/v5), OAuth2 (Google, Discord)
- **테스트**: testing + testify

## 아키텍처

DDD 스타일 클린 아키텍처 (4 Layers):

```
internal/
├── domain/          # Layer 1: 핵심 비즈니스 로직
├── application/     # Layer 2: 유스케이스
├── infrastructure/  # Layer 3: 외부 어댑터
└── interface/       # Layer 4: 프레젠테이션
```

각 레이어별 상세 문서는 해당 디렉토리의 `CLAUDE.md` 참고.

## 개발 명령어

```bash
go build ./...                           # 빌드
go test ./internal/... -v -cover         # 테스트
go run cmd/server/main.go                # 서버 실행
```

## 환경 변수

`.env.example` 참고. 주요 변수:
- `DATABASE_URL`, `REDIS_URL`: DB 연결
- `JWT_SECRET`: 토큰 서명
- `GOOGLE_CLIENT_ID/SECRET`, `DISCORD_CLIENT_ID/SECRET`: OAuth

## 구현 진행 상황

- [x] Phase 1-3: Domain, Infrastructure, Application Layer
- [x] Phase 4: Interface Layer (HTTP Handlers, Middleware, Router)
- [ ] Phase 5-7: WebSocket, Game Engine, E2E Testing
