---
description: "O'talk 리브랜딩 2차 구현 과제"
---

# Tasks: O'talk 리브랜딩 2차 — 외부 링크와 영문 제품명

**Input**: `specs/036-otalk-links-en-brand/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/checks.md](contracts/checks.md), [quickstart.md](quickstart.md)

**Tests**: 헌법 원칙 III에 따라 동작이 바뀌는 지점(설정 이관, 검사 스크립트, About 링크)은 테스트를 먼저 쓰고 **구현 전 실패 출력**을 남긴다. 링크 문자열 교체는 확장한 검사와 실접속 검사로 증명한다.

**Organization**: spec.md 사용자 스토리별. Phase 2의 링크 대응표가 US1·US2를 막는다. US3·US4는 Phase 1 뒤 바로 시작할 수 있다.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 다루고 미완료 과제에 의존하지 않는다
- 스크래치 경로 `$S` = `/tmp/claude-1000/s/213535514799/scratchpad/036`(세션이 바뀌면 그 세션의 스크래치)

---

## Phase 1: Setup (공통 준비)

- [X] T001 품질 게이트 기준선 — 변경 없는 상태에서 `cd webapp && npm ci`(lockfile 일치) 뒤 `npm run check`, `npm run check-types`, `cd channels && npx jest --silent --ci`, `cd server && make check-style`, `go test ./public/model/ ./channels/app/email/ ./channels/web/ -count=1`(Inbucket 켬), `make -C server i18n-verify` + i18n 나머지(node 테스트·용어집·check_rebrand·eslint·`check_icu`)를 돌려 실패 목록을 `$S/baseline-*.txt`로 저장한다(헌법 원칙 I, 035의 `normalize.sh` 방식)
      - 기준선(5fa8ccdd5a, `npm ci` 뒤): jest 스위트 26·테스트 135, tsc 4, eslint 50, Go 0(Inbucket 켬), vet 1, i18n-verify 3(nl.json), i18n 나머지·`i18n-extract:check` 통과. 035 마감(134)보다 1건 많은 것은 날짜 의존 테스트(`diff: day › … at 11:59pm`)로, 실행 시각에 따라 흔들린다
- [X] T002 [P] 시작 수치 — 웹앱 코드의 mattermost.com 주소 수(사용자 화면·관리자 화면 구분), okr.best·okrbest.com 주소 실접속 분포, en 영문 `Mattermost` 키 수(webapp·server), ko 번역 안 mattermost.com 링크 수를 `$S/baseline-counts.txt`에 기록한다
      - 링크 고유 주소 184(설정·메일 코드·번역까지 모음): 이미 정상 5, 나머지는 대응 대상. 영문 `Mattermost` 키 webapp 213(rebrand 188·keep 9·review 16), server 100(rebrand 84·keep 8·review 8). `$S/baseline-counts.txt`

---

## Phase 2: Foundational (링크 대응표 — US1·US2를 막는다)

- [X] T003 링크 해석기 — research R2·R3의 방법을 `specs/036-otalk-links-en-brand/tools/resolve_links.py`로 정리한다. 입력은 저장소에서 다시 모은 대상 주소(코드·번역·템플릿·`config.go`의 mattermost.com 주소와 200이 아닌 okr.best·okrbest.com 주소), `okrbest-docs`의 `origin/master` 페이지 목록과 `origin/feat/ko:source/redirects.py`다. 출력은 `data-model.md` 1절 `링크 대응표`의 `from`·`to`·`class`·`rule`·`status`·`files` 필드를 채운 초안이다
      - `tools/resolve_links.py`: 184개 중 60개 자동 대응. **구현 중 발견(research R2-1)**: docs.okrbest.com의 예전 경로는 제목 `Redirect`인 빈 페이지로 docs.mattermost.com에 넘긴다 — 200이어도 실패(`stub`)로 판정하게 바꿨다. PR #642에서 넣은 `install/requirements.html`도 이런 페이지였다
- [X] T004 대응표 완성 — 해석기가 못 푼 링크를 research R3의 "대응 실패 처리 규칙"과 "문서가 아닌 링크 분류"로 채워 `specs/036-otalk-links-en-brand/link-map.json`을 만든다. `data-model.md` 1절 `링크 대응표.status` 규칙(바꾼 링크는 200)과 `링크 대응표.rule` 값 목록을 지킨다. 규칙으로 정할 수 없는 링크는 목록으로 모아 사용자에게 한 번에 확인받는다
      - `tools/complete_map.py`로 `link-map.json` 완성: 확정 표(DECIDED), 원래 주소로 되돌림(REVERT), 문서 주제 대응(DOC_MAP), 유지(KEPT). 규칙 밖 판단(ABAC·자동 번역·사용자 속성 → 관리자 가이드, Intune·FIPS → 문서 첫 화면, 개발자 문서 → Mattermost 원래 주소)은 마감 보고에 모아 알린다
- [X] T005 대응표 실접속 — `link-map.json`의 `to` 전부(유지 `kept` 제외)를 다시 접속해 `status`가 모두 200인지 확인하고 출력을 남긴다
      - 바꾸는 링크 127개 전부 200이고 빈 페이지 아님, 유지 57개. `problems 0`

**Checkpoint**: 대응표 확정 — US1·US2 적용 가능

---

## Phase 3: User Story 1 - 일반 사용자가 누르는 링크가 O'talk 쪽으로 간다 (Priority: P1) 🎯 MVP

**Goal**: 로그인·About·도움말 메뉴·오류 화면·앱 다운로드 링크가 okr.best·docs.okrbest.com으로 열리고, 운영 서버는 배포만으로 전환된다

**Independent Test**: quickstart.md 3·4절

### Tests for User Story 1 ⚠️

- [X] T006 [P] [US1] 설정 이관 테스트 — `server/public/model/config_test.go`에 `TestSupportSettingsLinkDefaults`·`TestNativeAppSettingsLinkDefaults`를 contracts/checks.md 3절 표(값 없음·예전 업스트림 값·관리자 값·빈 문자열) × 8개 설정으로 작성하고 실패 출력을 남긴다. 기대값은 `data-model.md` 3절 `서버 설정 기본값과 이관`의 새 기본값과 상태 전이를 따른다
  - 증거: 구현 전 `go test ./public/model/ -run "LinkDefaults"` 16개 하위 테스트 실패(unset·upstream_default × 8개 설정). 관리자 값·빈 문자열 하위 테스트는 기존 동작이라 처음부터 통과. 구현 뒤 통과
- [X] T007 [P] [US1] About 링크 테스트 — `webapp/channels/src/components/about_build_modal/about_build_modal.test.tsx`의 이용약관·개인정보·커뮤니티 링크 단언을 확정 표 주소(`okr.best/terms-of-service`, `okr.best/privacy-policy`, `okr.best/faq`)로 바꾸고 실패 출력을 남긴다
  - 증거: 구현 전 About 테스트 3건 실패(이용약관·개인정보 링크 2건, 커뮤니티 링크 1건). T009에서 About "Learn more" 링크(`mattermost.com` → `okr.best`) 단언을 더한 뒤 예전 코드로 다시 돌려 4건 실패 확인. 새 코드에서 14건 통과

### Implementation for User Story 1

- [X] T008 [US1] 설정 기본값과 이관 — `server/public/model/config.go`의 8개 기본값 상수를 바꾸고, `SupportSettings.SetDefaults()`·`NativeAppSettings.SetDefaults()`에 예전 업스트림 기본값과 정확히 같은 값만 새 값으로 바꾸는 조건을 더한다(`// okrbest:` 마커). 예전 값은 이름 있는 상수로 둔다. T006 통과를 확인한다
  - 증거: `go test ./public/model/` ok, `go vet` 경고 없음, gofmt 깨끗. 이관 함수는 `migrateUpstreamLink`
- [X] T009 [US1] 사용자 화면 링크 상수 — `webapp/channels/src/utils/constants.tsx`의 `AboutLinks`와 사용자 화면이 쓰는 링크(About 커뮤니티, 도움말 메뉴 교육 자료 `academy.okr.best`, 앱 다운로드·데스크톱 다운로드 등)를 `link-map.json`의 `user-link` 항목대로 바꾼다. T007 통과를 확인한다
  - 증거: `apply_links.py --classes user-link,settings-default --rules decided`로 18개 파일 30줄 적용. About 링크 글자는 손으로 고쳤다(`okr.best/community/` → `okr.best/faq`, `mattermost.com` → `okr.best`). About 테스트 14건 통과
- [X] T010 [US1] 사용자 화면 하드코딩 링크 — `link-map.json`에서 `class`가 `user-link`인 나머지 항목(오류 페이지 `error_page/error_message.tsx`, 개인 토큰 `user_access_token_section.tsx`, 통합 확인 `confirm_integration.tsx`, 상업 지원 `commercial_support_modal.tsx` 등)을 적용하고 관련 Jest 테스트를 돌린다. 옛 주소를 기대하던 테스트는 바뀐 주소로 고친다
  - 증거: 같은 명령으로 다시 dry-run하면 변경 0줄. 바뀐 파일 옆 테스트 164개 스위트를 돌려 새 실패 2건(`report_a_problem.test.ts`가 404인 `okr.best/pl/report_a_problem_unlicensed` 기대, `admin_navbar_dropdown.test.tsx`가 `mattermost.com/support/` 기대)을 새 주소로 고쳤다. 나머지 실패 4개 스위트(local_storage·datetime·users·channels)는 기준선에 있던 실패다. `error_message.tsx`의 SSO 문서 링크는 `admin-doc`이라 T013에서 적용한다. 개인 토큰 API 문서·봇 계정 안내·상업 지원 문의·포럼 링크는 upstream 서비스라 `kept`로 둔다
- [X] T011 [US1] 서버 메일 링크 — `server/channels/app/email/email.go`의 앱 다운로드 대체값(`https://mattermost.com/pl/download-apps`)을 새 설정 기본값 상수로 바꾼다. 영업 문의·마켓플레이스 링크는 `link-map.json`의 `kept`로 둔다. `go test ./channels/app/email/` 통과를 확인한다
  - 증거: `TestOtalkAppDownloadFallbackInCloudWelcomeEmail`(email_branding_test.go)이 구현 전 `mattermost.com/pl/download-apps`를 찾아 실패. 대체값을 `model.NativeappSettingsDefaultAppDownloadLink`로 바꾼 뒤 `go test ./channels/app/email/` ok. 마켓플레이스·영업 문의 링크는 그대로 둔다
- [X] T012 [US1] 운영 전환 절차 — `specs/036-otalk-links-en-brand/ops-switch.md`에 (1) 새 이미지 배포만으로 이관되는 원리와 확인 명령(`mmctl config get`, `/api/v4/config/client`), (2) 배포 환경 변수 `MM_SUPPORTSETTINGS_*`·`MM_NATIVEAPPSETTINGS_*`로 링크를 덮어쓰는 서버의 확인·수정 단계, (3) 시스템 콘솔에서 확인할 화면, (4) 되돌리는 방법을 적는다
  - 증거: `ops-switch.md` 작성. 설정 저장소가 기동 뒤 바뀐 값을 다시 쓰는 근거(`server/config/store.go`)와 링크 8개가 로그인 없이 조회되는 근거(`GenerateLimitedClientConfig`)를 코드로 확인했다. `okrbest-deploy`·`okrbest-operator`에는 링크 환경 변수가 없다

**Checkpoint**: 사용자 화면 링크 정리 완료

---

## Phase 4: User Story 2 - 관리자가 보는 문서 링크가 O'talk 문서로 간다 (Priority: P2)

**Goal**: 시스템 콘솔 문서 링크가 docs.okrbest.com으로 열린다

**Independent Test**: `link-map.json`의 `admin-doc`·`permalink` 항목 실접속 + 시스템 콘솔 표본 5곳 확인

### Implementation for User Story 2

- [X] T013 [US2] 문서 링크 상수 — `webapp/channels/src/utils/constants.tsx`의 `DocLinks`·`LicenseLinks`·`HostedCustomerLinks` 등 나머지 상수를 `link-map.json`의 `admin-doc`·`permalink`·`kept` 항목대로 적용한다. Mattermost 라이선스 계약·서비스 링크는 원래 mattermost.com 주소로 되돌린다(`rule: revert-upstream`)
  - 증거: `apply_links.py --classes admin-doc,permalink --rules revert-upstream`로 50개 파일 113줄 적용(`constants.tsx` 58줄). 404이던 `okr.best/pl/*` 개발자 문서·라이선스 계약 링크 19개를 원래 mattermost.com 주소로 되돌렸다. 적용 뒤 웹앱 코드(테스트·주석 제외)에 남은 upstream 링크는 `kept` 항목과 push_settings.tsx의 공식 앱 링크 2개뿐이다
- [X] T014 [P] [US2] 시스템 콘솔 하드코딩 링크 — `components/admin_console/admin_definition.tsx`, `admin_navbar_dropdown.tsx`, `system_roles/…`, `start_trial_form_modal/air_gapped_modal.tsx` 등의 링크를 `link-map.json`대로 적용한다. 푸시 설정(`push_settings.tsx`) 링크는 `kept`
  - 증거: T013과 같은 명령으로 함께 적용했다. push_settings.tsx에서 바뀐 줄은 문서 루트 링크(`docs.mattermost.com/` → `docs.okrbest.com/`) 하나다. 공식 앱·HPNS 약관·DPA 링크는 그대로 둔다
  - 추가 감사(구현 중 발견): plan 감사가 서버 Go 코드를 보지 않아 빠진 링크 19개를 `resolve_links.py --files`로 해석해 link-map에 더했다(총 201개). 시스템 콘솔 헬스 대시보드 규칙 문서 링크 16개(admin-doc·permalink), 일반 사용자에게 보이는 미지원 브라우저 화면의 앱 다운로드·데스크톱 설치 안내 4개(user-link, FR-004), 라이선스 갱신 링크 1개(`kept`, license-vendor). 데스크톱 설치 안내는 같은 이름 페이지가 개요라 `collaborate/install-desktop-app.html`로 정했다. `go test ./platform/shared/healthcheck/... ./channels/web/` ok, 헬스 대시보드 테스트 기대값 2건(문서 주소, US3 영문)을 고쳤다. PR #642의 `unsupported_browser.html` 요구사항 링크도 stub에서 실제 페이지(`deploy/software-hardware-requirements.html#pc-web`)로 바뀌었다
  - 마감 뒤 발견: 헬스 점검 버전 규칙 4개가 공유하는 `releasesDocsURL`(`rules/version/eol.go`)이 docs.mattermost.com에 남았다. link-map에서 이 주소가 `i18n-link`로 먼저 분류돼 서버 Go 적용 때 빠졌다. `rules/docs_links_test.go`(등록된 모든 규칙의 DocsURL이 mattermost.com이 아닌지)를 먼저 실패시킨 뒤(VERSION_BEHIND·VERSION_BEHIND_ONE·VERSION_EOL·VERSION_ESR_NEAR_EOL) `docs.okrbest.com/about/mattermost-server-releases.html`로 고쳐 통과. 헬스 점검·mmctl·api4 Health 테스트 ok, check_links 67/67
- [X] T015 [US2] 관련 Jest 실행 — 바뀐 컴포넌트의 테스트와 스냅샷을 돌려, 옛 주소를 기대하던 단언만 바뀐 주소로 고친다. 고친 파일 목록을 남긴다
  - 증거: 바뀐 파일 옆 테스트와 예전 주소를 담은 테스트 176개 스위트 실행. 새 실패 4건을 새 주소로 고쳤다: `admin_definition_mobile_ephemeral_mode.test.tsx`, `admin_navbar_dropdown.test.tsx`, `feature_discovery/features/auto_translation.test.tsx`, `feature_discovery/features/mobile_security.test.tsx`. 남은 실패 2개 스위트(datetime·local_storage)는 기준선에 있던 실패다

**Checkpoint**: 관리자 문서 링크 정리 완료

---

## Phase 5: User Story 3 - 영어로 쓰는 사용자도 제품명을 O'talk으로 본다 (Priority: P2)

**Goal**: 영문 제품명 O'talk, 한국어 번역 안의 문서 링크 정리

**Independent Test**: 확장한 `check_rebrand.mjs`의 영문·링크 검사 통과, 영어 환경 화면 표본

### Implementation for User Story 3

- [X] T016 [US3] 영문 판정표 — research R5 방법으로 `specs/036-otalk-links-en-brand/en-decisions.json`을 만든다. `data-model.md` 4절 `영문 문구 판정 기록.decision` 값을 쓰고, 직접 판단 24키는 `영문 문구 판정 기록.reason`을 채운다. 직접 판단 결과를 사용자에게 보고한다
  - 증거: `tools/en_finalize.py`로 `en-decisions.json` 313키 작성 — webapp rebrand 184·manual-rebrand 16·manual-keep 5·keep 8, server rebrand 82·manual-rebrand 6·manual-keep 4·keep 8. 보호 명칭 6개(라이선스 계약, HPNS·TPNS, 고객 포털, 보안 공지, GitLab Mattermost)만 Mattermost로 남는다. 1차 예외였던 `about.enterpriseEditionLearn`은 US1에서 링크가 okr.best로 바뀌어 manual-rebrand로 돌렸다. 문구 안 링크에도 link-map을 적용했다
- [X] T017 [US3] 서버 영문 — `server/i18n/en.json`의 `rebrand`·`manual-rebrand` 키를 바꾼다. 같은 문장의 라이선스 상품·회사명은 같은 키의 ko 처리와 맞춘다
  - 증거: `tools/apply_en.py`로 server en 88키를 바꿨다. 판정표와 대조 결과 불일치 0, 예외 키 밖 Mattermost 0. 예전 문구를 담은 Go 테스트(health_dashboard·mmctl health·report)는 고정 문자열이라 그대로 통과
- [X] T018 [US3] 웹앱 영문과 코드 기본 문구 — `webapp/channels/src/i18n/en.json`의 해당 키와 그 키를 정의하는 코드의 `defaultMessage` 리터럴을 같은 값으로 바꾼다(035 T055 방식, 어포스트로피 따옴표 처리). `npm run i18n-extract` 뒤 `i18n-extract:check` 종료 코드 0을 확인한다
  - 증거: 코드 기본 문구 리터럴 206개(같은 키 중복 정의 포함)를 바꾸고 `npm run i18n-extract` → `i18n-extract:check` 종료 코드 0. 판정표와 en.json 313키 불일치 0. auto_translation.tsx의 선택지 `Mattermost Agents`와 조건식 대체 문구 2개도 Agents로 맞췄다. 예전 문구를 기대하던 Jest 8개 스위트(mobile_security, cloud_preview_announcement_bar, version_bar, cloud_preview_modal 2개, bot, linking_landing_page, site_url)를 고쳤다. eslint 오류 0. e2e 스펙 13개의 예전 문구는 고치지 않았다(미실행·미검증)
- [X] T019 [P] [US3] ko 번역 안 링크 — `server/i18n/ko.json`(17), `webapp/channels/src/i18n/ko.json`(3)의 mattermost.com 링크를 `link-map.json`의 `i18n-link` 항목대로 바꾼다. 같은 키의 en도 같은 주소로 맞춘다(웹앱은 코드 기본 문구까지)
  - 증거: `apply_links.py --include-json`으로 server en·ko 각 11줄, webapp ko 3줄. 네 카탈로그에 `kept` 밖 upstream 링크 0. 같은 키의 en·ko 링크 집합이 같다(문장 부호가 붙은 표기 차이 4건 제외). ko 오역 수정 4키(keyRemoveEntry, cloud_preview.message, listenDescription의 빠진 주어, enterpriseEditionLearn)
- [X] T020 [US3] 예외 목록 — `i18n/rebrand-exceptions.json`에 `webapp_en`·`server_en`(유지 17키 + `manual-keep`)과 `links`(유지 주소 패턴)를 더한다. `data-model.md` 2절 `예외 목록 확장`의 절·이유 값 규칙을 지킨다
  - 증거: `i18n/rebrand-exceptions.json` — webapp ko 12(보호 명칭 3키 추가, enterpriseEditionLearn 제거), server ko 10(보호 명칭 2키 추가), webapp_en 13, server_en 12, links 39. 기존 `check_rebrand.mjs` 통과(예외 22개), i18n 스크립트 테스트 98건 통과, `make i18n-verify` 실패 목록이 기준선과 같다(nl.json 중복 3건)

**Checkpoint**: 영문 제품명과 번역 안 링크 정리 완료

---

## Phase 6: User Story 4 - 링크·영문 제품명 회귀를 자동으로 잡는다 (Priority: P3)

### Tests for User Story 4 ⚠️

- [X] T021 [P] [US4] `check_rebrand` 테스트 — `i18n/scripts/check_rebrand.test.mjs`에 contracts/checks.md 1절 테스트 7경우를 더하고 실패 출력을 남긴다
  - 증거: 계약 7경우 + en 예외가 낡으면 실패하는 경우를 더했다. 구현 전 6건 실패(1·3·5·6·7번, 낡은 en 예외). 2번(예외 키 통과)·4번(주석·테스트 파일 무시)은 통과해야 하는 경우라 구현 전에도 통과 — 구현 뒤에도 통과를 유지하는지로 확인했다. 기존 테스트 "en의 Mattermost는 그냥 둔다"는 계약과 반대라 OKR.BEST만 확인하도록 고쳤다
- [X] T022 [P] [US4] `check_links` 테스트 — `i18n/scripts/check_links.test.mjs`를 contracts/checks.md 2절 테스트대로(주입한 조회 함수) 작성하고 실패 출력을 남긴다
  - 증거: 5경우(모두 200이면 0, 404면 1과 위치 출력, Redirect stub 실패, 주석 안 주소 제외, 같은 주소 한 번 조회). 구현 전 모듈이 없어 실패(`ERR_MODULE_NOT_FOUND`)

### Implementation for User Story 4

- [X] T023 [US4] `i18n/scripts/check_rebrand.mjs` 확장 — contracts/checks.md 1절 대상·예외·추가 실패 조건을 구현한다. `data-model.md` 2절 `예외 목록 확장.links` 패턴 규칙(`*`는 하위 도메인 한 단계)을 따른다. T021 통과와 실제 저장소 통과를 확인한다
  - 증거: `check_rebrand.test.mjs` 17건 통과. 실제 저장소 `check-rebrand: OK (440673개 문구, 예외 47개)`, 쓰이지 않는 `links` 패턴 0. i18n eslint 통과
- [X] T024 [US4] `i18n/scripts/check_links.mjs` 신규 — contracts/checks.md 2절대로 구현한다. T022 통과 뒤 실제 실행 출력을 남긴다(종료 코드 0)
  - 증거: `check_links.test.mjs` 5건 통과. 계약 입력에 서버 메일·미지원 브라우저·헬스 점검 Go 코드를 더했다(이번에 바꾼 링크가 있는 곳). 실제 실행 `링크 67개 중 정상 67개`, 종료 코드 0. i18n 스크립트 테스트 전체 111건 통과
- [X] T025 [P] [US4] 문서 — `spec-docs/upstream/upstream-adapted-divergences.md`에 이번 링크·영문·설정 이관 분기와 재적용 방법(해석기·`check_links`·`check_rebrand`)을, `REBRAND.md` "현재 상태"에 2차 결과와 남은 일을 적는다. `.claude|.cursor|.agents/skills/speckit-sync/SKILL.md`의 sync 마감 확인에 `check_links.mjs`를 더한다
  - 증거: 분기 기록에 "O'talk 리브랜딩 2차" 절(8행 표, 재적용 도구 경로), `REBRAND.md` 현재 상태에 2차 결과와 남은 일 4개, speckit-sync 사본 3개의 세션 마감 품질 게이트에 `check_rebrand`·`check_links` 줄을 더했다

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T026 `web-design-guidelines` 검토 — 바뀐 링크가 있는 화면 컴포넌트(About, 도움말 메뉴, 오류 페이지, 로그인 하단)의 링크 이름·새 창 표시를 검토하고 결과·미검증 항목을 적는다
  - 증거: `web-design-guidelines`(고정 판 d246b026) 규칙으로 About·도움말 메뉴·오류 페이지·로그인 하단 4개 파일의 링크 부분을 코드로 검토했다. 지적 3건(고치지 않음, 보고): ① About "Join the O'talk community at okr.best/faq" — 문구는 커뮤니티인데 대상은 확정 표대로 FAQ, ② 도움말 메뉴 "O'talk user guide"와 "Training resources"가 같은 주소(academy 대체 규칙 R3 결과), ③ `okr.best` 링크 글자에 `translate="no"` 없음·ExternalLink 새 창 표시 없음(036 이전부터 같은 패턴). 링크 이름이 바뀐 곳은 About 2곳(글자가 대상 주소와 일치하도록 고침)뿐이다. 미검증: 브라우저 화면 확인(T028에서 다룬다)

### 완료 검증 (고정 — 지우지 않는다)

증거를 남기는 과제다. 셋 다 없으면 게이트를 통과해도 결함이 남는다
(근거: WORKFLOW_PORTING_GUIDE.md 4-3·4-4절).

- [X] T027 품질 게이트 — 접촉 패키지 게이트를 돌리고, 실패 목록이 구현 전 기준선과
  - 증거: `gates.sh after`(기준선과 같은 명령) 실패 목록 diff — 타입 4→4, eslint 50→50, Go 0→0, vet 1→1, i18n 4→4 모두 새 항목 0. Jest는 새 실패 1건(`feature_discovery.test.tsx` 라이선스 계약 링크): US2에서 404 링크를 mattermost.com으로 되돌려 upstream `useExternalLink`가 추적 쿼리를 붙인 결과다. 기대값을 고쳐 해당 스위트 6건 통과, 나머지 Jest 목록 26스위트·135건은 기준선과 같다. 추가로 헬스 점검·mmctl·api4 Health 테스트 ok
      같은지 **diff로 보인다**. 개수 비교로 대신하지 않는다
- [X] T028 종단 검증 — 빌드·배포 후 quickstart.md 시나리오를 **실제 환경에서** 훑고
  - 증거: 아래 "종단 검증" 표. 로컬 서버(go run, BuildNumber=dev)와 웹앱 개발 번들로 1~4·6절을 돌렸다. 5절(운영 서버)은 배포 승인이 필요해 `미실행`
      절별 통과·실패를 기록한다. 환경이 없어 못 돌리면 `미실행`으로 적는다
- [X] T029 SC 검증 — spec.md의 SC-### 각각을 **실측값**으로 확인한다 (추정 금지)
  - 증거: 아래 "SC 실측" 표

---

## Dependencies & Execution Order

- **Phase 1** → **Phase 2**(대응표) → **US1**·**US2**
- **US3**: Phase 1 뒤 언제든. 단 T019(번역 안 링크)는 Phase 2 대응표가 필요하다
- **US4**: T021·T022는 언제든. T023의 실제 저장소 통과는 US1~US3 완료 뒤
- `constants.tsx`를 고치는 T009·T013, `en.json`·`ko.json`을 고치는 T018·T019는 동시에 하지 않는다
- **Polish**: 모든 스토리 뒤

### Parallel Opportunities

- Phase 1: T002
- US1 테스트 T006·T007
- US2 T014(T013과 다른 파일)
- US3 T019(T017·T018과 파일 겹침 주의 — ko만 다룰 때)
- US4 T021·T022·T025

## Implementation Strategy

1. **MVP**: Phase 1·2 → US1(설정 이관 포함). 배포만으로 운영 서버의 이용약관·개인정보·도움말 링크가 바뀐다
2. US2 관리자 문서 → US3 영문 → US4 재발 방지
3. 운영 배포(`ops-switch.md`)는 사용자 승인 뒤

## Notes

- 커밋은 과제 묶음 단위(`feat(036):`, `fix(036):`, `docs(036):`)
- 업스트림 코드를 고친 곳에는 `// okrbest:` 마커(JSON·이미지 제외)
- 외부 사이트(okr.best, docs.okrbest.com) 내용은 바꾸지 않는다. 페이지가 없으면 규칙대로 다른 페이지로 보낸다

## 완료 검증 기록 (2026-12-22)

### 품질 게이트 (T027)

| 항목 | 명령 | 기준선 | 마감 | 새 실패 |
|---|---|---|---|---|
| Jest 스위트 | `npx jest --silent --ci` | 26 | 26(고친 뒤) | 0 — 처음 1건(`feature_discovery.test.tsx`)은 의도한 링크 변경, 기대값 수정 후 통과 |
| Jest 테스트 | 같음 | 135 | 135(고친 뒤) | 0 |
| 타입 | `npm run check-types` | 4 | 4 | 0 |
| eslint | `npm run check` | 50 | 50 | 0 |
| Go | `go test ./public/model/ ./channels/app/email/ ./channels/web/` | 0 | 0 | 0 |
| vet·style | `make check-style` | 1 | 1 | 0 |
| i18n | `make i18n-verify` | 4줄(nl 중복 3) | 4줄 | 0 |
| i18n 스크립트 | `node --test 'i18n/scripts/**/*.test.mjs'`, check_glossary, check_rebrand, eslint, `i18n-extract:check` | 통과 | 통과(111건) | 0 |
| ICU | `check_icu.mjs` | 8013 | 8013 | 0 |

### 종단 검증 (T028, quickstart.md)

| 절 | 결과 | 증거 |
|---|---|---|
| 0 준비 | 통과 | 로컬 서버는 env.sh의 DB 접속값으로 기동(config.json 비밀번호가 컨테이너와 달라서) |
| 1 오프라인 검사 | 통과 | `check-rebrand: OK`, 테스트 통과, `i18n-extract:check` 0. en 값에 Mattermost, `search_hint.tsx`에 docs.mattermost.com 주소를 넣으면 종료 코드 1과 키·파일:줄 출력, 되돌리면 0 |
| 2 링크 실접속 | 통과 | `check_links.mjs` 링크 67개 중 정상 67개 |
| 3 설정 이관 | 통과 | 예전 기본값 8개가 저장된 config.json으로 기동 → `/api/v4/config/client` 8개 모두 새 값, config.json에도 새 값 저장. HelpLink를 `https://example.com/help`로, 이용약관을 예전 upstream 값으로 바꿔 재기동 → 관리자 값 유지, upstream 값은 다시 이관 |
| 4 화면 확인 | 통과 | 랜딩 앱 다운로드 `okr.best/`. 로그인 하단 정보·개인정보·이용약관·도움말 = 확정 표. 도움말 메뉴 사용자 가이드·교육 자료(docs.okrbest.com), 커뮤니티 문의 `okr.best/faq`, 문제 보고 `okr.best/contact`. About(ko·en) 커뮤니티 `okr.best/faq`·이용 약관·개인정보 = 확정 표, 영어 제목 "About O'talk". 시스템 콘솔 7곳(LDAP·웹 서버·푸시·커스터마이징·컴플라이언스 내보내기·Elasticsearch·HA) 문서 링크 모두 docs.okrbest.com·okr.best. 화면 캡처 `.playwright-mcp/036-about-ko.png`, `036-about-en.png`(커밋 안 함) |
| 5 운영 서버 | 미실행 | 배포는 사용자 승인 뒤. 필요한 것: 036 이미지 배포 후 `ops-switch.md` 1절 확인 명령 |
| 6 게이트 diff | 통과 | 위 표 |

화면 확인 중 본 콘솔 오류: react-redux `pure` 경고, 플레이북 초기화 실패, 평가판 라이선스 403, 브랜드 이미지 404, React key 경고 — 모두 이번 변경과 무관한 기존 오류다. "A JavaScript error has occurred" 배너는 검증 스크립트가 `document`에 합성 키 이벤트를 보낼 때만 재현되고(대상에 `tagName`이 없음), 새로 연 페이지에서 20초 동안 나타나지 않았다.

### SC 실측 (T029)

| SC | 실측 | 판정 |
|---|---|---|
| SC-001 | 설정 기본값 8개 새 값(로컬 서버 API), About 커뮤니티 `okr.best/faq`. 9개 주소 실접속 모두 200(check_links 67/67에 포함) | 충족 |
| SC-002 | 개발(로컬) 서버 로그인 하단·About 링크 확정 표 확인. 운영 서버 `team.okrbest.com`은 배포 전 | 일부 — 운영 확인 미실행 |
| SC-003 | 웹앱 화면 코드의 mattermost.com 주소 63개, 예외 목록 밖 0개(시작 116개) | 충족 |
| SC-004 | O'talk 링크 67개 중 정상 67개, stub 0 | 충족 |
| SC-005 | 예외 밖 en Mattermost — webapp 0키(시작 213키), server 0키(시작 100키). ko 안 mattermost.com 주소 예외 밖 0개(webapp 1·server 6개는 모두 `links` 예외) | 충족 |
| SC-006 | 저장소 통과, 위반 주입 시 실패·되돌리면 통과 | 충족 |
| SC-007 | 게이트 실패 목록 새 항목 0 | 충족 |

미검증: e2e 스펙(Cypress·Playwright) 13개 파일에 남은 예전 영문 문구 — 이 저장소 게이트에 e2e가 없어 돌리지 않았다. 서버 Go 테스트 전체(`make test-server`)는 기준선 범위(3개 패키지)와 영향 패키지(헬스 점검·mmctl·api4 Health)만 돌렸다.

