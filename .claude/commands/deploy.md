# /deploy - 배포 체크리스트

프로덕션 배포 전 확인 사항을 점검합니다.

## 체크리스트

### 1. 코드 검증
- [ ] 모든 테스트 통과: `go test ./...`
- [ ] 빌드 성공: `go build ./cmd/server`
- [ ] 린트 검사: `golangci-lint run`

### 2. 환경 설정
- [ ] `.env` 프로덕션 값 설정
- [ ] `GIN_MODE=release` 확인
- [ ] JWT_SECRET 32자 이상
- [ ] 강력한 비밀번호 사용

### 3. Docker 빌드
```bash
docker compose -f docker-compose.yml build
```

### 4. 배포
```bash
docker compose -f docker-compose.yml up -d
```

### 5. 검증
```bash
curl http://your-server:8080/api/health
```

### 6. MinIO 버킷 설정 (최초 1회)
```bash
docker exec blog_minio mc alias set local http://localhost:9000 minioadmin YOUR_PASSWORD
docker exec blog_minio mc mb local/blog-images
docker exec blog_minio mc anonymous set download local/blog-images
```
