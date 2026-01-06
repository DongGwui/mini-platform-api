---
allowed-tools: Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*)
description: 변경사항을 분석하고 커밋 메시지를 작성하여 커밋합니다
argument-hint: "[추가 컨텍스트]"
---

# Git 커밋

## 현재 상태

**브랜치:**
!`git branch --show-current`

**작업 상태:**
!`git status --short`

**스테이징된 변경:**
!`git diff --staged --stat`

**미스테이징 변경:**
!`git diff --stat`

## 최근 커밋 스타일

!`git log --oneline -5`

## 작업 지시사항

위의 변경사항과 추가 컨텍스트("$ARGUMENTS")를 분석하여 커밋을 수행하세요.

### 커밋 절차

1. **변경사항 분석**: 어떤 파일이 변경되었고 무엇이 바뀌었는지 파악
2. **커밋 메시지 작성**:
   - Conventional Commits 형식 사용 (`feat:`, `fix:`, `refactor:`, `docs:`, `chore:` 등)
   - 한국어로 간결하게 작성
   - 최근 커밋 스타일 참고
3. **사용자 확인**: 커밋 전 메시지 확인 요청
4. **커밋 실행**: 승인 후 커밋

### 커밋 메시지 형식

```
<type>: <subject>

[optional body]

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```

### 타입 가이드

- `feat`: 새로운 기능
- `fix`: 버그 수정
- `refactor`: 리팩토링 (기능 변경 없음)
- `docs`: 문서 변경
- `chore`: 빌드, 설정 등 기타 변경
- `test`: 테스트 추가/수정
- `style`: 코드 포맷팅

### 주의사항

- `.env`, 인증 정보 등 민감한 파일은 커밋하지 않음
- 커밋 전 반드시 사용자에게 메시지 확인 요청
- `--amend`나 `--force` 사용 금지
