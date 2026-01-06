---
allowed-tools: Bash(git diff:*), Bash(git log:*), Bash(git status:*), Bash(git show:*), Read, Edit
description: 최근 코드 변경사항을 분석하여 CLAUDE.md 문서를 갱신합니다
argument-hint: "[커밋 수 또는 추가 컨텍스트]"
---

# CLAUDE.md 문서 갱신

## 현재 Git 상태

**최근 커밋:**
!`git log --oneline -10`

**현재 브랜치:**
!`git branch --show-current`

**작업 상태:**
!`git status --short`

## 최근 변경 내용

**스테이징된 변경:**
!`git diff --staged --stat`

**미스테이징 변경:**
!`git diff HEAD --stat`

## 작업 지시사항

위의 최근 변경사항과 사용자가 제공한 추가 컨텍스트("$ARGUMENTS")를 바탕으로 CLAUDE.md 파일을 갱신하세요.

### 갱신 절차

1. **현재 CLAUDE.md 읽기**: 먼저 현재 문서 구조와 내용을 파악
2. **변경사항 분석**: 최근 커밋에서 문서화가 필요한 변경사항 식별
3. **선택적 갱신**: 아래 항목 중 변경이 필요한 부분만 수정

### 갱신 대상 항목

변경된 레이어에 해당하는 문서만 갱신하세요:

**루트 CLAUDE.md:**
- 프로젝트 구조, 기술 스택, 환경 변수, 빌드/테스트 명령어

**domain/CLAUDE.md:**
- 엔티티, 값 객체, 리포지토리 인터페이스, 도메인 에러

**application/CLAUDE.md:**
- DTO, Notification Port, UseCase 추가/변경

**infrastructure/CLAUDE.md:**
- PostgreSQL Repository, Redis Cache, JWT/OAuth 서비스

**interface/CLAUDE.md (추후):**
- HTTP Handler, WebSocket Hub, Middleware

### 갱신 규칙

- 기존 문서 구조와 스타일 유지
- 한국어로 작성
- 불필요한 변경 금지 (변경이 필요한 부분만 수정)
- 코드 예시는 실제 프로젝트 코드 기반으로 작성
- 간결하고 명확하게 작성

### 참고 파일

프로젝트 루트 경로: `/Users/yang-donggwui/projects/mini-platform/mini-platform-api`

**문서 구조 (레이어별):**
- `/CLAUDE.md` - 루트 (프로젝트 개요, 아키텍처, 기술 스택)
- `/internal/domain/CLAUDE.md` - Domain Layer (엔티티, 값 객체, 리포지토리 인터페이스)
- `/internal/application/CLAUDE.md` - Application Layer (DTO, 포트, 유스케이스)
- `/internal/infrastructure/CLAUDE.md` - Infrastructure Layer (PostgreSQL, Redis, Auth)
- `/internal/interface/CLAUDE.md` - Interface Layer (HTTP, WebSocket) *추후 생성*
