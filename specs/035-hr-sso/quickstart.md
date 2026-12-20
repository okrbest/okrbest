# 검증 가이드: 메신저 → 인사 자동 로그인 (okrbest 쪽)

**기능**: [spec.md](spec.md) · **계약**: [contracts/hr-api.md](contracts/hr-api.md)

각 시험은 구현 전에 한 번(실패), 구현 뒤에 한 번(통과) 돌리고 출력을 `evidence/` 에 남긴다.

## 선행 조건

- 작업 브랜치 `feature/hr-sso`
- 서버 시험용 DB: 기존 개발 환경(`make start-docker` 의 PostgreSQL)

## Q1. 서버 시험 (6절 okrbest 시험)

```bash
cd server
go test ./public/model/ -run 'TestHRIntegration' -count=1
go test ./config/ -run 'TestGetClientConfig' -count=1
go test ./channels/api4/ -run 'TestHR' -count=1
go test ./channels/app/ -run 'TestPermanentDeleteUser' -count=1
```

기대: 모두 `ok`. 6절 항목과 시험 이름의 대응은 tasks.md 의 「6절 대응표」에 있다.

## Q2. 웹앱 시험

```bash
cd webapp/channels
npx jest src/components/team_sidebar src/components/mobile_sidebar_right src/components/admin_console/admin_definition
```

## Q3. 게이트

```bash
cd server && make check-style
cd webapp && npm run check && npm run check-types
```

기준선 대비 새 실패가 없어야 한다(`evidence/baseline-*.txt`).

## Q4. 개발 서버 (「함께 확인」용)

완료 단계에서 실제로 띄워 보고 명령 · 포트 · 환경값 이름을 이 절과 보고 파일에 적는다.
