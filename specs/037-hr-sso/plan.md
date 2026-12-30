# Implementation Plan: 메신저 → 인사 자동 로그인 (okrbest 쪽)

**Branch**: `feature/hr-sso` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)

**Input**: `specs/037-hr-sso/spec.md`, 구현 계획 `MESSENGER-SSO-PLAN.md`(newhr 저장소 `docs/00-context/`, 읽기 전용) 4절 O1~O8

## Summary

시스템 관리자가 인사 연동을 켜면 메신저에 「인사」 메뉴가 생긴다. 메신저 서버는 `POST /api/v4/hr/open`
으로 연결 열쇠가 있으면 인사 입장권 주소를, 없으면 `state` 를 붙인 인사 로그인 주소를 돌려주고,
`GET /api/v4/hr/callback` 으로 인사가 돌려보낸 코드를 연결 열쇠로 바꿔 서버 쪽에만 저장한다.
기술 결정은 구현 계획 4절 O1~O8 을 그대로 따르고, 두 서버 사이의 약속(계획 2절)은 바꾸지 않는다.

## Technical Context

**Language/Version**: Go 1.26.2(server), TypeScript 7.0 + React(webapp)

**Primary Dependencies**: 기존 것만 쓴다 — `net/http`, `httpservice.HTTPService`, `httptest`(시험), 웹앱 `Client4`

**Storage**: 기존 `Tokens` 표(새 종류 `hr_state`), 새 `HRLinks` 표(이주 `000250_create_hrlinks`, 2026-12-31 변경 — research.md R4)

**Testing**: `go test`(api4 · config · model 패키지), Jest + RTL(웹앱 메뉴 · 관리 화면)

**Target Platform**: Linux 서버 + 브라우저 웹앱(넓은 화면 · 좁은 화면)

**Project Type**: 웹 서비스(모노레포 `server/` · `webapp/`)

**Performance Goals**: 인사 호출 한 번에 5초 제한. 그 밖의 성능 목표 없음

**Constraints**: 비밀 · 열쇠 · 입장권 · 코드 · `state` 를 오류 응답과 로그에 싣지 않는다. 인사 호출은 리디렉션을 따르지 않는다. 계획 2절 약속을 바꾸지 않는다

**Scale/Scope**: 한 회사 한 인사 서버. 사용자당 열쇠 하나

## Constitution Check

*GATE: Phase 0 전에 통과, Phase 1 뒤 다시 확인.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 품질 게이트 | 통과 예정 | server `make check-style` · 관련 패키지 시험, webapp `npm run check` · `check-types` · `test`. 기준선을 구현 전에 저장한다 |
| II. npm workspaces | 해당 없음 | 의존성을 더하지 않는다 |
| III. 실패를 본 시험 | 통과 예정 | 단위마다 실패 출력을 `evidence/` 에 남긴다 |
| IV. 라이선스 | 통과 | 새 파일에 `Copyright (c) 2015-present Mattermost, Inc.` 헤더. `server/public`·`webapp/` 은 Apache-2.0 존 |
| V. i18n | 통과 예정 | 관리 화면 · 메뉴 문구와 서버 오류 문구를 `en.json` · `ko.json` 에 함께 넣는다 |
| VI. 브랜치 | 통과 | `feature/hr-sso` 에서만 편집 · commit. push · PR 은 이 작업 밖(오케스트레이터 지시) |
| VII. spec 주도 | 통과 | specify → plan → tasks → implement |
| VIII. 문체 | 통과 | 한국어 산출물 |

마이그레이션은 `000250_create_hrlinks` 하나를 더한다(CODEOWNERS 보호 경로 — PR 에 적는다). CI 설정은 건드리지 않는다.

## Project Structure

### Documentation (this feature)

```text
specs/037-hr-sso/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/hr-api.md
├── evidence/            # 실패 출력 · 기준선 · 게이트 출력
└── tasks.md
```

### Source Code (repository root)

```text
server/public/model/config.go            # O1 HRIntegrationSettings · isValid
server/public/model/token.go             # O4 TokenTypeHRState
server/public/model/audit_events.go      # O6 두 사건
server/public/model/hr_integration.go    # 환경값 이름 · 열쇠 이름 · 준비 판정(새 파일)
server/config/client.go                  # O3 HRIntegrationEnabled
server/channels/api4/hr_integration.go   # O5 open · callback(새 파일)
server/channels/api4/api.go              # O5 라우트 등록
server/channels/app/user.go              # O4 영구 삭제 때 열쇠 지우기
server/channels/db/migrations/postgres/000250_create_hrlinks.{up,down}.sql  # O9
server/channels/store/sqlstore/hr_link_store.go                            # O9 HRLinkStore
server/i18n/{en,ko}.json
webapp/platform/types/src/config.ts      # O1 타입
webapp/platform/client/src/client4.ts    # O7 openHR
webapp/channels/src/components/admin_console/admin_definition.tsx   # O2
webapp/channels/src/components/team_sidebar/…                       # O7 넓은 화면
webapp/channels/src/components/mobile_sidebar_right/…               # O7 좁은 화면
webapp/channels/src/i18n/{en,ko}.json
# 시험(O8)
server/channels/api4/hr_integration_test.go
server/config/client_test.go
server/public/model/config_test.go
```

**Structure Decision**: 포크 고유 API 는 `notification_history.go` 처럼 api4 에 새 파일 하나로 둔다. 인사 호출과
열쇠 저장은 두 엔드포인트만 쓰므로 app 층에 새 서비스를 만들지 않는다. 영구 삭제만 app 층(`user.go`)에 한 줄 더한다.

## 단위와 순서

계획 5절 순서: **O1 → O2·O3 → O4 → O5·O6 → O8**, O7 은 따로(O3 뒤 아무 때나). 각 단위는 실패 시험 →
구현 → 게이트 → 리뷰 → commit 으로 끝낸다. O8 시험은 각 단위에서 해당 시험을 먼저 쓰고, 마지막 O8 단위에서
6절 항목 표를 채우고 빠진 항목을 보탠다.

## UI 작업

O2 · O7 은 화면을 고친다. 새 화면 설계가 아니라 기존 관리 화면 정의 한 칸과 기존 메뉴 한 줄을 더하므로
`frontend-design` 은 쓰지 않는다. 구현 뒤 `web-design-guidelines` 로 변경 파일을 검토하고 결과를 tasks.md 에 남긴다.
기존 토큰 · 컴포넌트(레일 버튼 `RailProductButton` 류, `Menu.ItemAction`)를 그대로 쓴다.

## Complexity Tracking

없음.
