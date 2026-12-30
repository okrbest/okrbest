---
description: "메신저 → 인사 자동 로그인 (okrbest 쪽) 과제 목록"
---

# Tasks: 메신저 → 인사 자동 로그인 (okrbest 쪽)

**Input**: `specs/037-hr-sso/` 의 plan.md · spec.md · research.md · data-model.md · contracts/hr-api.md

**Tests**: 원칙 III 과 오케스트레이터 지시에 따라 모든 단위가 실패 시험을 먼저 쓴다. 실패 출력은 `evidence/` 에 남긴다.

**Organization**: 구현 계획 5절 순서의 단위(O1 → O2·O3 → O4 → O5·O6 → O7 → O8)로 단계를 나눈다. 단위마다
리뷰 합의와 commit 으로 끝낸다. 사용자 이야기 표지는 spec.md 의 US1~US4 다.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup — 기준선

- [X] T001 서버 기준선 저장: `cd server && make check-style` 와 대상 패키지 시험(`./public/model/ ./config/ ./channels/api4/ -run 'TestConfig|TestGetClientConfig|TestHR'`) 출력을 `specs/037-hr-sso/evidence/baseline-server.txt` 에
- [X] T002 [P] 웹앱 기준선 저장: `cd webapp && npm run check` · `npm run check-types` 출력을 `specs/037-hr-sso/evidence/baseline-webapp.txt` 에

---

## Phase 2: O1 설정 (US1 기반)

**Goal**: `HRIntegrationSettings{Enable, SiteURL}` 과 검사, 시스템 관리자만 바꾸기, 비밀 · 준비 판정 한곳.

- [X] T003 [US1] 실패 시험: `server/public/model/hr_integration_test.go` 에 `TestHRIntegrationSettingsIsValid`(꺼짐이면 아무 주소나 통과 · 켜짐+`http://hr.example.com` 거절 · `https://hr.example.com` 통과 · `http://localhost:3743` · `http://127.0.0.1` 통과 · 빈 주소 · 경로 · 쿼리 거절)와 기본값(`Enable=false`) 시험. data-model.md `HRIntegrationSettings.Enable` · `HRIntegrationSettings.SiteURL` 을 따른다
- [X] T004 [US1] 실패 시험: `server/public/model/hr_integration_test.go` 에 비밀 판정(빈 값 · 공백 = 없음)과 `HRIntegrationSettings.IsReady()` 시험(data-model.md 「준비 판정」)
- [X] T005 [US1] 실패 시험: `server/channels/api4/hr_integration_test.go` 에 `TestHRIntegrationConfigWritePermission`(PUT `/config` · PUT `/config/patch` 둘 다) — 시스템 콘솔 쓰기 권한(`sysconsole_write_integrations_cors`)을 가진 비관리자가 `HRIntegrationSettings.SiteURL` 을 바꿔도 바뀌지 않고, 시스템 관리자는 바꾼다
- [X] T006 [US1] 구현: `server/public/model/config.go` 에 `HRIntegrationSettings` · `SetDefaults` · `isValid` 와 `Config` 필드 · 등록, `server/public/model/hr_integration.go`(새 파일)에 환경값 이름 · 비밀 읽기 · 준비 판정(열쇠 이름은 O4 에서), `server/i18n/{en,ko}.json` 오류 문구
- [X] T007 [P] [US1] `webapp/platform/types/src/config.ts` 에 `HRIntegrationSettings` 타입과 `ClientConfig.HRIntegrationEnabled`
- [X] T008 게이트 · 리뷰 · commit(O1) — `e09dcb10e1`

---

## Phase 3: O2·O3 관리 화면 + 클라이언트 설정 (US1)

- [X] T009 [US1] 실패 시험: `server/config/client_test.go` 에 `TestGetClientConfigHRIntegration` — 꺼짐 · 주소 없음 · 비밀 없음 각각 `"false"`, 모두 있으면 `"true"`, 주소와 비밀 값이 어떤 키에도 없다. 제한 설정(`GenerateLimitedClientConfig`)에는 키가 없고, 두 설정 모두에 주소 · 비밀이 없다(실패: `evidence/o3-red.txt`, 누출 변이: `o23-fix-red.txt`)
- [X] T010 [P] [US1] 실패 시험: `webapp/channels/src/components/admin_console/admin_definition_hr_integration.test.tsx` 에 「인사 연동」 화면 정의가 통합 아래 있고 `integrations/cors` 리소스 열쇠를 쓰는지, 시스템 관리자 + CORS 쓰기일 때만 편집되는지(실패: `evidence/o2-red.txt`)
- [X] T011 [US1] 구현: `server/config/client.go` `GenerateClientConfig` 에 `HRIntegrationEnabled`
- [X] T012 [US1] 구현: `webapp/channels/src/components/admin_console/admin_definition.tsx` 에 「인사 연동」(사용 여부 bool · 인사 주소 text, `RESOURCE_KEYS.INTEGRATIONS.CORS`), `webapp/channels/src/i18n/{en,ko}.json`
- [X] T013 UI 검토: `check-design-skills.sh` 결과 — `ui-ux-pro-max` OK, `frontend-design` · `web-design-guidelines` 없음.
  오케스트레이터 결정(질문 2 ①)으로 설치하지 않고 **스킬 없이 동등 검토**했다. 범위: `admin_definition.tsx` 의 `hr_integration`
  정의와 공통 렌더러(`schema_admin_settings.tsx` 의 bool · text 칸). 결과: 라벨 끝 쌀점 · 도움말 · 예시 자리표시가 이웃 칸(CORS ·
  Embedding)과 같은 형식, 편집 잠금은 `ServiceSettings.SiteURL` 과 같은 조건, 접근성은 공통 컴포넌트가 처리(새 마크업 없음).
  한국어 문구는 리뷰 지적으로 카탈로그 관례(「활성화하면」 · 「환경 변수」 · 조사 붙여 쓰기)에 맞췄다.
  **브라우저 확인은 미검증** — 「함께 확인」(Playwright)에서 본다.
- [X] T014 게이트 · 리뷰 · commit(O2·O3) — `cfcd0e6ef8`

---

## Phase 4: O4 저장 (US2 · US4 기반)

- [X] T015 [US2] 실패 시험: `server/channels/app/hr_integration_test.go`(새 파일 — plan 구조에 app 층 파일을 더했다) 에 `TestHRLinkKeyStorage` · `TestHRLinkKeyRequiresActiveUser` · `TestHRState` · `TestPermanentDeleteUserRemovesHRLink`(data-model.md 「연결 열쇠」 · 「state」). 실패: `evidence/o4-red.txt` · `o4-fix-red.txt` · `o4-r3-red.txt`
- [X] T016 [US2] 구현: `server/public/model/token.go` `TokenTypeHRState = "hr_state"`, `model.HRLinkSystemKey`, `server/channels/app/hr_integration.go`(state 생성 · 한 번 꺼내기 · 형식 검사 · 열쇠 읽기 · 저장 전 활성 사용자 확인 · 삭제), `server/channels/app/user.go` `permanentDeleteUserData` 에서 `HRLink_<userId>` 삭제
- [X] T017 게이트 · 리뷰 · commit(O4) — 리뷰 3회, 3차 새 지적 2건은 질문 3 ① 로 4차 없이 반영

---

## Phase 5: O5·O6 API + 감사 (US2 · US3 · US4)

- [X] T018 [US2] 실패 시험: `server/channels/api4/hr_integration_test.go` — 가짜 인사(`httptest`)로 `TestHROpen*` · `TestHRCallback*`(contracts/hr-api.md 의 모든 분기, 6절 항목)
- [X] T019 [US2] 구현: `server/channels/api4/hr_integration.go`(새 파일) `InitHRIntegration` · `openHR` · `hrCallback` · 인사 호출(리디렉션 금지 · 5초), `server/channels/api4/api.go` 등록
- [X] T020 [P] [US4] 구현: `server/public/model/audit_events.go` 에 `AuditEventLinkHR` · `AuditEventOpenHR`, 핸들러에서 감사 기록
- [X] T021 [US2] `server/i18n/{en,ko}.json` 오류 문구
- [X] T022 게이트 · 리뷰 · commit(O5·O6) — 리뷰 3회. 질문 4 ①(다시 읽고 비교), 질문 5 ①(3차 사소 3건 반영). 계획 밖 추가: 통합 세션 거절(FR-017)

---

## Phase 6: O7 메뉴 (US1 · US3)

- [X] T023 [US3] 실패 시험: `webapp/platform/client/src/client4.test.ts` 에 `openHR` 이 `POST /api/v4/hr/open`, 팀 사이드바 · 좁은 화면 메뉴 시험(켜짐일 때만 보임, 누르면 빈 탭 → `opener=null` → 주소 설정, 실패 시 탭 닫기, 탭이 막히면 API 를 부르지 않고 알림). 파일: `client4.test.ts` · `actions/hr_integration.test.ts` · `team_sidebar.test.tsx` · `mobile_sidebar_right_items.test.tsx`. 실패: `evidence/o7-red.txt`
- [X] T024 [US3] 구현: `webapp/platform/client/src/client4.ts` `openHR`, 공통 열기 함수, `team_sidebar` 버튼, `mobile_sidebar_right_items` 메뉴 항목, `webapp/channels/src/i18n/{en,ko}.json`. 공통 열기 함수는 `actions/hr_integration.ts` `openHR`, 레일 버튼은 `team_sidebar/components/rail_hr_button.tsx`(동작이라 링크가 아닌 `button`, `_team-sidebar.scss` 에 버튼 초기화)
- [X] T025 UI 검토 — `web-design-guidelines` 스킬이 없어 **스킬 없이 동등 검토**(질문 2 ①). 범위: `rail_hr_button.tsx` · `team_sidebar.tsx` · `mobile_sidebar_right_items.tsx` · `actions/hr_integration.ts` · `_team-sidebar.scss` 의 `.rail-product-button`.
  결과: 동작은 `button type='button'`(링크 아님), 이름은 보이는 라벨(인사/HR), 아이콘은 `aria-hidden`, 키보드는 기본 버튼 동작(Enter · Space), 포커스 · hover 는 제품 버튼과 같은 규칙, 활성 표시 없음(화면을 옮기지 않으므로).
  좁은 화면은 공통 `Menu.ItemAction`. 오류는 기존 InfoToast(아래 가운데). 팝업이 막히면 이유를 알린다. 새 토큰 없음 — 버튼 초기화만 더했다.
  좁은 화면 아이콘(`icon-account-multiple-outline`)은 「멤버 보기/관리」(둘 중 하나만 보인다)와 같다 — 라벨이 달라 구분되고 레일과 같은 그림이라 그대로 둔다(O7 리뷰 2차, 선택 개선).
  한계: 「새 탭으로 열림」을 라벨에 따로 알리지 않는다(Channels 등 레일 버튼과 같은 형식 유지). **브라우저 확인은 미검증** — 「함께 확인」(Playwright)에서 넓은 · 좁은 화면을 본다.
- [X] T026 게이트 · 리뷰 · commit(O7) — 리뷰 3회, 3차에서 새 문제 없음. 범위 밖: 오류별 문구(501 · 502 구분), 데스크톱 앱 확인, `Client4` 의 `charset` 처리

---

## Phase 7: O8 시험 마무리

- [X] T027 6절 okrbest 시험 항목 대응표를 아래에 채우고, 빠진 항목의 시험을 `server/channels/api4/hr_integration_test.go` · `server/config/client_test.go` 에 보탠다(사용자 API 응답에 열쇠 없음 포함)
- [X] T028 전체 게이트를 다시 돌려 기준선 diff 를 `evidence/` 에 남긴다 — model · config ok, app 실패 6줄 · api4 실패 19줄은 기준 commit `aa97d35d95` 에서도 같다(SMTP · S3 없는 환경, 북마크 시험 1개 포함). `o8-gate-server.txt` · `o8-gate-server-api4.txt` · `baseline-server-*-fail.txt`, check-style 0 issues
- [X] T029 리뷰 · commit(O8) — 리뷰 3회, 3차 뒤 문서 사소 1건(Q3 서브셸)만 반영

---

## Phase 8: 마감

- [X] T030 개발 서버를 띄워 「함께 확인」 준비 방법을 quickstart.md Q4 와 보고 파일 `## 완료` 에 적는다

## Phase 9: O9 연결 열쇠를 HRLinks 표로 옮긴다 (US2 · US4, 2026-12-31 추가)

**까닭**: `Systems` 는 서버 전역 값의 자리다(research.md R4). 브랜치 `feature/hr-links-table`(develop 에서 갈라짐).

- [X] T031 실패 시험: `storetest/hr_link_store.go` `TestHRLinkStore`, `sqlstore/hr_link_store_test.go` `TestMigration000250`, `app/hr_integration_test.go` 가 `HRLinks` 를 보게 고침. 실패: `evidence/o9-red.txt`(컴파일 실패)
- [X] T032 구현: 이주 `000250_create_hrlinks`, `model.HRLink`, `HRLinkStore`(Get · Upsert · Delete · DeleteIfMatches), app 층 교체, `model.HRLinkSystemKey` 삭제, `migrations.list` · store layers · mocks 재생성
- [X] T033 게이트: 새 시험과 `TestHR*` · `TestPermanentDeleteUser*` 통과(`o9-green-*.txt`), 저장소 패키지 실패 목록이 기준과 같음(`o9-gate-stores.txt`), `make check-style` 0 issues(`o9-gate-checkstyle.txt`). app · api4 는 관련 시험만 돌렸다
- [X] T034 이주 실주행: 올리기 · 옛 바이너리로 되돌리기 · 내리기(`evidence/o9-migration.txt`)
- [X] T036 상호 검증 반영(Codex GPT-6.3 Astra · Claude Fable 5.2, 3회. 마지막 판정은 둘 다 병합 가능): `users(id)` 외래 키 `ON DELETE CASCADE`, 지워진 사용자에게 늦게 온 저장은 400, `UpdateAt` 역행 막기, 시험 보강(봇 삭제 · 저장 경합 · 같은 열쇠의 사용자 격리 · JSON 비노출 · 임시 DB 정리). 실패: `evidence/o9-fix-red.txt`
- [X] T035 개발 서버 배포 뒤 `Systems` 의 옛 행을 지우고 다시 연결해 본다(quickstart.md Q5). 2026-12-31 개발 서버(`418bacc688`)에 배포한 뒤 사용자가 직접 확인: 옛 행 0건, 「인사」 재연결 정상

**적어 둘 것**: superpowers 스킬이 이 세션에 없어 호출하지 못했다. 실패 시험 먼저 · 기준선 비교는 직접 지켰다.
시험으로 고정하지 않은 것: `Get` 이 주 DB 를 읽는 것(시험 환경에 복제 지연이 없다), 조건부 삭제가 한 문장인 것(순차 시험만 있다).
별도 작업: `renumber-migration.sh` 가 macOS 기본 `find` 에서 번호 충돌을 놓친다. `TestRetry` 는 `NotificationHistory` 모의 객체가 없어 기준에서도 실패한다.

## 6절 대응표

| 6절 항목 | 시험 | 결과 |
|---|---|---|
| 꺼져 있거나 비밀이 없으면 `open` · `callback` 이 거절하고 `HRIntegrationEnabled` 가 거짓 | api4 `TestHRDisabled`(꺼짐 · 비밀 없음 → 501, 인사 호출 0, 설정 "false"), config `TestGetClientConfigHRIntegration`(꺼짐 · 주소 없음 · 비밀 없음 → "false"), model `TestHRIntegrationSettingsIsReady` | 통과 |
| 남의 · 10분 지난 · 한 번 쓴 `state`, 다른 종류 토큰(초대 · 비밀번호 재설정)은 `callback` 이 거절 | api4 `TestHRCallbackRejectsBadState`(남의 것 · 11분 · 없는 값 · 재설정 · 팀 초대 · 게스트 초대 → 400, 인사 호출 0, 몸에 state · code 없음), `TestHRCallbackLinks/한_번_쓴_state_는_거절한다`, app `TestHRState` | 통과 |
| 클라이언트 설정 · 사용자 API 응답 어디에도 연결 열쇠와 비밀이 없다 | api4 `TestHRKeyNotExposed`(본인 · 다른 사용자 · 시스템 관리자 세션 각각으로 `/users/me` · `/users/{id}` · `/users/username/{u}` · `/users` · `POST /users/ids` · `POST /users/search` · 환경설정 · 클라이언트 설정 · ping, 관리자 `/config`. 누출 변이 두 가지(`getUser` · `SanitizeProfile`)로 실패 확인 `evidence/o8-red.txt`), config `TestGetClientConfigHRIntegration`(full · limited 모두 주소 · 비밀 없음) | 통과 |
| ③ 이 `401 unlinked` 면 열쇠를 지우고 ① 주소, `403` · `404` · `500` · 시간 초과 · 3xx 에는 열쇠가 남는다 | api4 `TestHROpenUnlinkedDeletesKey`, `TestHROpenKeepsKeyOnFailure`(400 · 403 · 404 · 500 · 다른 401 · 중복 키 · 64KiB 초과 · 잘못된 입장권 · 시간 초과), `TestHRDoesNotFollowRedirects/open`, `TestHROpenStaleUnlinkedKeepsNewKey` | 통과 |
| `callback` 에서 ② 가 `401` 을 줘도 있던 열쇠는 남는다 | api4 `TestHRCallbackKeepsKeyOnFailure/401_unlinked`(외 400 · 403 · 500 · 잘못된 열쇠 · 64KiB 초과) | 통과 |
| 인사가 다른 원점으로 3xx 를 주면 그 원점은 요청을 받지 않는다 | api4 `TestHRDoesNotFollowRedirects`(open · callback, 다른 원점 요청 0회) | 통과 |
| `http://` 운영 주소는 설정 검사에서 거절, 시스템 관리자가 아니면 주소를 바꿀 수 없다 | model `TestHRIntegrationSettingsIsValid` · `TestConfigIsValidChecksHRIntegration`, api4 `TestHRIntegrationConfigWritePermission`(비관리자 PUT · PATCH 무시, 관리자 http 주소 400) | 통과 |

## 결과 기록

| 항목 | 명령 | 결과 | 증거 |
|---|---|---|---|
| 6절 okrbest 시험 | quickstart Q1 | 7개 항목 모두 통과(위 대응표) | `o8-green.txt` · `o56-fix-green.txt` · `o8-red.txt` |
| 웹앱 시험 | quickstart Q2 | 53 + client4 31 PASS | `o7-jest.txt` |
| 서버 게이트 | `make check-style`, `go test` model · config · app · api4 | 0 issues. 실패 목록이 기준 commit 과 같다(새 실패 0) | `o8-gate-checkstyle.txt` · `o8-gate-server.txt` · `o8-gate-server-api4.txt` · `baseline-server-*-fail.txt` |
| 웹앱 게이트 | `npm run check` · `check-types` | 실패 목록이 기준선과 같다 | `o7-gate-webapp.fail.txt` · `baseline-webapp.fail.txt` |
| 종단(API) | quickstart Q4, 개발 서버 + 가짜 인사 | 19/19 통과, DB 열쇠가 로그 · 감사에 0 | `t030-quickstart.txt` |
| 종단(브라우저) | quickstart Q4 4단계 | **미실행** — 「함께 확인」에서 진짜 인사와 함께 본다 | — |

## Dependencies

O1 → O2·O3 → O4 → O5·O6 → O8. O7 은 O3(클라이언트 설정 키) 뒤 아무 때나. 단위 안에서는 시험 → 구현 → 게이트 → 리뷰 → commit.

## Implementation Strategy

MVP 는 O1~O5(서버가 6절 시험을 통과). O7 메뉴로 사용자가 쓸 수 있게 되고, O8 로 6절 대응을 닫는다.
