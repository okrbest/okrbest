---
description: "O'talk 리브랜딩 1차 구현 과제"
---

# Tasks: O'talk 리브랜딩 1차 — 브랜드 자산과 사용자 노출 제품명

**Input**: `specs/035-otalk-rebrand-assets/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: 헌법 원칙 III에 따라 동작이 바뀌는 지점마다 테스트를 먼저 쓰고 **구현 전 실패 출력**을 과제 옆에 남긴다. 이미지 교체처럼 동작이 바뀌지 않는 과제는 화면 캡처로 검증한다.

**Organization**: spec.md의 사용자 스토리별로 묶었다. US1·US2는 Phase 2의 브랜드 원본이 있어야 시작한다. US3은 Phase 1만 끝나면 시작할 수 있다.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 다루고 미완료 과제에 의존하지 않아 동시에 진행할 수 있다
- **[Story]**: 과제가 속한 사용자 스토리(US1~US4)
- 스크래치 경로 `$S` = `/tmp/claude-1000/s/213535514799/scratchpad/035` (세션마다 다르면 그 세션의 스크래치 디렉터리로 바꾼다)

---

## Phase 1: Setup (공통 준비)

**Purpose**: 회귀 판정 기준선과 일회성 도구를 마련한다

- [X] T001 품질 게이트 기준선 저장 — 변경 없는 상태에서 `cd webapp && npm run check`, `npm run check-types`, `npm run test -- --silent`, `cd server && make check-style`, `go test ./channels/web/ ./public/model/ ./config/ ./channels/app/email/ -count=1`, `make -C server i18n-verify-all`을 돌려 각 실패 목록을 `$S/baseline-*.txt`에 저장한다(헌법 원칙 I)
      - 증거: `npm ci`로 lockfile과 맞춘 뒤 측정(설치본이 12-02판이라 jest가 `@mswjs/interceptors` 없음으로 시작조차 못 했다). 기준선 실패 — jest 스위트 27·테스트 138, tsc 4, eslint 50, Go 3(`channels/app/email`의 `TestSendInviteEmails`·`TestSendCloudWelcomeEmail`), vet 1(로컬 전용 `plugins/mattermost-ai/assets/embed.go` 헤더), i18n-verify 3(nl.json 중복 id). i18n 나머지(node 테스트 89, 용어집, eslint)는 통과. 목록: `$S/baseline-list-*.txt`
- [X] T002 [P] 시작 수치 기록 — quickstart.md 2절의 `grep -c` 세 줄 결과(ko Mattermost 27·8, OKR.BEST 264·87, 템플릿 1개 파일)를 `$S/baseline-brand-counts.txt`에 저장한다
      - 증거: webapp ko Mattermost 27줄·OKR.BEST 264줄, server ko 8줄·87줄, 템플릿 `unsupported_desktop_app.html` 1개(줄 수 기준. 출현 수는 OKR.BEST webapp 301·server 95)
- [X] T003 [P] 스크래치 도구 준비 — `$S/tools`에서 `npm i opentype.js`를 실행한다. 저장소 `package.json`·lockfile은 건드리지 않는다(헌법 원칙 II, research R2)

---

## Phase 2: Foundational (브랜드 원본 — US1·US2를 막는다)

**Purpose**: 모든 로고·파비콘의 원본을 만들고 사용자 확정을 받는다

**⚠️ CRITICAL**: T008(사용자 확정) 전에는 `webapp/`·`server/`의 어떤 이미지도 교체하지 않는다(FR-002)

- [X] T004 아이콘 원본 작성 — research R1 측정값(R=1, 링 안쪽 0.66, 점 0.347, `#0866FF`)으로 `branding/otalk/icon.svg`(투명 배경)와 `branding/otalk/app-icon.svg`(파란 라운드 사각형, 모서리 0.22×변, 흰 링·흰 점)를 만든다. `data-model.md` 1절 `브랜드 원본.검증 규칙`(텍스트 요소 없음, 토큰 색만)을 지킨다
- [X] T005 아이콘 대조 — `sharp`로 `icon.svg`·`app-icon.svg`를 667px·152px로 렌더링해 okrbest-mobile의 `assets/base/images/logo.png`·`icon.png`와 나란히 놓은 비교 이미지를 `$S/icon-compare.png`로 만들고 육안 확인한다
      - 증거: `$S/icon-compare.png` — 새 SVG와 모바일 원본의 링·점 비율이 일치
- [X] T006 글자 윤곽선 추출 — `$S/tools`에서 `opentype.js`로 `webapp/channels/src/fonts/Metropolis-SemiBold.woff`와 `Metropolis-Black.woff`의 `O'talk`(시안 A)·`'talk`(시안 B) 윤곽선 path를 뽑아 `$S/glyphs-*.json`에 저장한다
- [X] T007 워드마크 시안 렌더링 — research R11의 시안 A·B × SemiBold·Black 네 벌을 SVG로 조립하고, 각각을 메일 실제 크기(높이 22px, 2배 렌더), 로그인 헤더 크기(높이 30px), 흰 배경·다크 배경(`#1F1F1F` 계열)에서 렌더링한 비교판 `$S/wordmark-proposals.png`를 만든다
      - 증거: `$S/wordmark-proposals.png`. 첫 렌더에서 SemiBold의 `talk`가 사라졌다 — 원인은 내 소수점 반올림 정규식이 opentype.js의 압축 좌표(`318.85 0`)를 합친 것. 글자 경로 후처리를 빼고 다시 렌더
- [X] T008 **사용자 확정 (FR-002)** — `$S/wordmark-proposals.png`를 사용자에게 보여 시안·굵기를 고르게 한다. 결정과 가로세로 비율 `R`을 이 과제 옆에 적는다. 확정 전에는 다음 과제로 가지 않는다
      - 결정(2026-12-21 사용자): **시안 B · Black**(과녁이 O 자리), 어두운 배경판은 **전부 흰색**. 비율 R = 427.51 / 104.62 ≈ 4.086
- [X] T009 확정 원본 커밋 — 고른 시안을 `branding/otalk/wordmark.svg`(글자 `#333D9D`)와 `branding/otalk/wordmark-white.svg`(전부 `#FFFFFF`)로 정리한다. `branding/otalk/README.md`에 색 토큰, 글꼴(Metropolis, 굵기), 기준 원본 출처(okrbest-mobile 경로), 재생성 명령을 적는다
- [X] T010 생성 스크립트 — `branding/otalk/build.mjs`를 만든다. `webapp/node_modules/sharp`를 `createRequire`로 불러 [contracts/brand-assets.md](contracts/brand-assets.md)의 모든 파생 파일(워드마크 7개, 파비콘 26개)을 기존 경로에 쓴다. `--only=email|web|favicon` 인자로 묶음별 생성을 지원한다. `data-model.md` 1절 `브랜드 원본.검증 규칙`의 재현성(두 번 실행해도 같은 바이트)을 지킨다
- [X] T011 생성 스크립트 재현성 확인 — 스크래치 출력 디렉터리로 `build.mjs`를 두 번 돌려 `cmp`로 모든 파일이 같은지 확인하고 출력을 남긴다
      - 증거: `--out`으로 두 번 실행해 `diff -r` 차이 없음, 33개 파일

**Checkpoint**: 브랜드 원본 확정 — US1·US2 시작 가능

---

## Phase 3: User Story 1 - 알림 메일 수신자가 O'talk 브랜드를 본다 (Priority: P1) 🎯 MVP

**Goal**: 모든 알림 메일 상단 로고가 O'talk, 푸터가 OKR Best Inc

**Independent Test**: 로컬 Inbucket 또는 개발 서버에서 비밀번호 재설정 메일을 받아 로고·대체 텍스트·푸터를 확인한다(quickstart.md 5절)

### Tests for User Story 1 ⚠️

> 먼저 쓰고 실패를 본다

- [X] T012 [US1] 메일 렌더링 테스트 — `server/channels/app/email/`의 기존 템플릿 테스트 방식으로 비밀번호 재설정 메일 본문을 렌더링해 (1) `Mattermost, Inc.`·`Geng Road`가 없고 (2) `OKR Best Inc`가 있으며 (3) 로고 `<img>`의 `alt`가 `O'talk`인지 검사하는 테스트를 `server/channels/app/email/email_branding_test.go`에 추가한다. 기존 헬퍼가 DB를 요구하면 템플릿 저장소를 직접 불러 렌더링하는 방식으로 바꾼다. 구현 전 실패 출력을 남긴다
      - RED(`$S/red-T012.txt`): 재설정 메일 ko·en이 `footer lacks the O'talk copyright holder`로 실패(PR #640 덕에 `Mattermost, Inc.` 검사는 이미 통과). 푸터만 고친 뒤 다시 돌려 `logo image lacks the O'talk alt text`로 실패하는 것도 확인. 함께 추가한 `TestOtalkSupportAddressInEmailChangeVerifyEmail`은 `feedback@mattermost.com`이 나가서 실패
      - 참고: 기준선의 email 패키지 실패 2건은 Inbucket 컨테이너가 꺼져 있던 탓이다(`Failed to delete mailbox`). 켜고 Go 코드 변경 없이 다시 재니 통과 → 기준선 Go 실패 0건으로 고침

### Implementation for User Story 1

- [X] T013 [US1] 메일 로고 파일 생성 — `node branding/otalk/build.mjs --only=email`로 `webapp/channels/src/images/logo_email_dark.png`, `logo_email_blue.png`, `logo_email_gray.png`, `logo-email.png`를 교체한다(contracts/brand-assets.md 워드마크 표)
- [X] T014 [US1] 메일 로고 표시 크기와 대체 텍스트 — `server/templates/partials/style.mjml`의 `<mj-class name="logo">`를 `height="22px"`, `width="(22·R)px"`로 고치고, `server/templates/partials/logo.mjml`의 `<mj-image>`에 `alt="O'talk"`를 더한다
      - 대체 텍스트는 `logo.mjml`이 아니라 `style.mjml`의 `logo` 클래스에 넣었다. 로고를 직접 넣는 `ip_filters_changed`·`license_notification`까지 한 줄로 덮인다. 표시 크기 90×22
- [X] T015 [US1] 메일 템플릿 재컴파일 — research R4대로 `npx -y mjml@4.9.0`으로 `server/templates/*.mjml` 전부를 다시 컴파일해 `server/templates/*.html`을 갱신한다. `git diff --stat server/templates`에서 바뀐 줄이 로고 크기·alt뿐인지 확인한다
      - 결과: mjml 7개 재컴파일, html diff는 `width:132px→90px`, `height 21.76→22`, `alt="O'talk"`뿐
      - 추가 발견: mjml이 없는 손 관리 템플릿 7개도 로고를 쓴다. `email_change_verify_body.html`(옛 132×21), `logo-email.png`를 가로 130px로 쓰는 5개(`deactivate`·`email_change`·`mfa_change`·`password_change`·`signin_change`), `cloud_welcome_email.html`. 같은 90px·`alt="O'talk"`로 맞췄다
- [X] T016 [P] [US1] 메일 푸터 저작권 — `server/i18n/*.json` 22개의 `api.templates.email_footer_v2`를 `© {{ .CurrentYear }} OKR Best Inc.`로 바꾼다
      - 22개 언어 모두 `© {{ .CurrentYear }} OKR Best Inc.`, JSON 파싱 정상
- [X] T017 [P] [US1] 데스크톱 앱 미지원 페이지 — `server/templates/unsupported_desktop_app.html`의 `© {{.Props.CopyrightYear}} Mattermost Inc.`를 `OKR Best Inc.`로, 본문의 제품명을 O'talk으로 바꾼다. 이 페이지가 쓰는 `logo.svg`는 T022에서 교체된다
- [X] T018 [US1] T012 테스트 통과 확인 — `go test ./channels/app/email/ -run Branding -count=1` 출력을 남긴다
      - GREEN: `go test ./channels/app/email/ -run TestOtalk -v` → 3개 PASS, 패키지 전체 `ok`(17.9s), `go vet` 통과
      - 추가 수정: `email.go` `SendEmailChangeVerifyEmail`의 하드코딩 `feedback@mattermost.com`을 설정의 `SupportSettings.SupportEmail`로 바꿨다(`// okrbest:` 마커). 다른 메일(1113행)과 같은 방식
      - 범위 밖으로 남김: `email.go`의 mattermost.com 링크 4개(앱 다운로드·마켓플레이스·영업 문의). 외부 접점 결정(REBRAND 5단계) 소관

**Checkpoint**: 메일만 배포해도 US1을 단독 검증할 수 있다

---

## Phase 4: User Story 2 - 웹앱 사용자가 처음 보는 화면에서 O'talk 브랜드를 본다 (Priority: P1)

**Goal**: 탭 제목·파비콘·로그인 헤더·About·로딩 화면·홈 화면 아이콘이 O'talk

**Independent Test**: 새 브라우저 프로필로 로컬 서버를 열어 quickstart.md 4절 표를 캡처한다

### Tests for User Story 2 ⚠️

> 먼저 쓰고 실패를 본다

- [X] T019 [P] [US2] 기본값 테스트 — `server/public/model/config_test.go`에 `TestTeamSettingsDefaultSiteNameIsOtalk`(기본값이 `"O'talk"`)를 추가하고 실패 출력을 남긴다
      - RED(`$S/red-T019.txt`): `expected "O'talk", actual "Mattermost"`
- [X] T020 [P] [US2] 제목 결합 테스트 — `server/channels/web/root_html_title_test.go`에 `TestRootHTMLTitleMatchesDefaultSiteName`을 추가한다. `webapp/channels/src/root.html`을 읽어 `<title>` + `html.EscapeString(model.TeamSettingsDefaultSiteName)` + `</title>`이 정확히 한 번 들어 있는지 검사한다(research R5). T021만 먼저 적용했을 때 실패하는 것을 확인해 출력을 남긴다
      - 첫 실행은 단언 전 파일 읽기 오류였다 — `testlib`가 TestMain에서 작업 디렉터리를 옮긴다(helper.go:143). `runtime.Caller` 기준 경로로 고친 뒤, 둘 다 `Mattermost`인 상태에서 통과 → T022만 적용하자 `root.html must contain <title>O&#39;talk</title> exactly once`로 실패(RED, `$S/red-T020.txt`)
- [X] T021 [P] [US2] 로그인 헤더 테스트 — `webapp/channels/src/components/header_footer_route/header.test.tsx`를 만들어 (1) `SiteName`이 `"O'talk"`이거나 빈 값이면 워드마크(`Logo`)를 그리고 (2) 라이선스가 없어도 `TEAM EDITION` 배지를 그리지 않으며 (3) 다른 사이트 이름이면 그 이름 글자를 그리는지 검사한다. 실패 출력을 남긴다
      - RED(`$S/red-T021.txt`): 3건 실패 — 기본 사이트 이름에서 워드마크 없음, 빈 이름에서 `TEAM EDITION` 배지, 링크 이름. 첫 작성 때 배지 테스트가 `O'talk`만 봐서 통과해 버린 공백을 찾아 빈 이름까지 넓혔다

### Implementation for User Story 2

- [X] T022 [US2] 사이트 이름 기본값 — `server/public/model/config.go`의 `TeamSettingsDefaultSiteName`을 `"O'talk"`으로 바꾸고 `// okrbest:` 마커를 단다. T019 통과를 확인한다
      - GREEN: `TestTeamSettingsDefaultSiteNameIsOtalk`·`TestConfigEmptySiteName` 통과
- [X] T023 [US2] 탭 제목 — `webapp/channels/src/root.html`의 `<title>`을 `O&#39;talk`으로, `application-name`을 `O'talk`으로 바꾼다. T020 통과를 확인한다
      - GREEN: `TestRootHTMLTitleMatchesDefaultSiteName`·`TestStatic*` 통과
- [X] T024 [P] [US2] PWA 매니페스트 — `webapp/channels/webpack.config.js`의 `WebpackPwaManifest` `name`·`short_name`을 `O'talk`, `description`을 정식 명칭(OKRBEST O'talk)을 쓴 한 문장으로 바꾼다
- [X] T025 [US2] 웹 로고·파비콘 생성 — `node branding/otalk/build.mjs --only=web,favicon`으로 `webapp/channels/src/images/logo.png`, `logoWhite.png`, `logo.svg`, `favicon/` 26개를 교체한다(contracts/brand-assets.md)
      - 29개 파일 교체(웹 3 + 파비콘 26). 전체 재생성 뒤 추가 변경 0
- [X] T026 [P] [US2] 워드마크 컴포넌트 — `webapp/channels/src/components/common/svg_images_components/logo_dark_blue_svg.tsx`의 path와 기본 `width`·`height`·`viewBox`를 `branding/otalk/wordmark.svg` 기준으로 바꾼다. export와 prop 이름은 유지한다
      - 기본 크기 123×30, path는 `branding/otalk/wordmark.svg`에서 옮김. 처음 넣은 `aria-label`은 번역 안 된 문자열 경고를 새로 만들어 뺐다(감싸는 링크가 이미 `aria-label`을 가진다)
- [X] T027 [P] [US2] 아이콘 컴포넌트 — `webapp/channels/src/components/widgets/icons/mattermost_logo.tsx`의 `viewBox`·path를 `branding/otalk/icon.svg` 기준으로 바꾼다. `style`로 fill을 덮어쓰는 방식과 export 이름 `MattermostLogo`는 유지한다(시스템 메시지 아바타·About이 쓴다)
      - fill은 지정하지 않고 CSS(테마 색)를 따르는 기존 방식 유지. viewBox 0 0 120 120
- [X] T028 [US2] 로그인 헤더 — `webapp/channels/src/components/header_footer_route/header.tsx`에서 사이트 이름이 비었거나 `"O'talk"`이면 워드마크를 그리고 에디션 배지를 그리지 않게 바꾼다(research R6). `// okrbest:` 마커를 단다. T021 통과를 확인한다
      - GREEN: header.test.tsx 6개 통과. 쓰이지 않게 된 배지 분기·`getLicense`·`LicenseSkus` import 제거
- [X] T029 [P] [US2] 사이트 이름 대체값 — research R6의 `'Mattermost'` 대체값 15곳(`report_a_problem.ts`, `unreads_status_handler.tsx`, `signup.tsx`, `sidebar_team_menu.tsx`, `password_reset_send_link.tsx`, `password_reset_form.tsx`, `mobile_sidebar_right_items.tsx`, `linking_landing_page.tsx`, `create_team.tsx`, `admin_navbar_dropdown.tsx`, `about_build_modal_cloud.tsx`, `about_build_modal.tsx`)과 `components/common/site_name_and_description.tsx` 기본 인자를 `"O'talk"`으로 바꾼다. 위치는 `grep -rnE "\|\| ?'Mattermost'|= ?'Mattermost'[,)]" webapp/channels/src`로 다시 확인한다
      - 12곳 + `site_name_and_description.tsx` 기본 인자. 헤더 3곳은 T028에서 처리
- [X] T030 [US2] About 저작권 — `about.copyright`를 en `Copyright {currentYear} OKR Best Inc. All rights reserved`, ko `저작권 {currentYear} OKR Best Inc. 모든 권리 보유`로 바꾸고, `webapp/channels/src/components/about_build_modal/about_build_modal.tsx`·`about_build_modal_cloud/about_build_modal_cloud.tsx`의 `defaultMessage`를 en과 같게 맞춘다(헌법 원칙 V). `about.notice`의 Mattermost 출처 문구는 건드리지 않는다(FR-011)
      - `npm run i18n-extract:check` 종료 코드 0(en.json과 코드 일치)
- [X] T031 [US2] 로딩 화면 — `webapp/channels/src/components/initial_loading_screen/initial_loading_screen_template.html`의 나침반 그룹(`LoadingAnimation__compass*`)과 바늘 마스크를 지우고, 회전 링 가운데에 `icon.svg`의 과녁(링+점, `#0866FF`)을 넣는다(research R7). 회전 링은 유지한다
      - 바깥 링(반지름 34.32~52)은 기존 base 원과 마스크로, 가운데 점(18.04)은 바늘 자리에. 바늘 회전 기준점이 (54,46)이라 점 그룹에 인라인 `transform-origin: 52px 52px`를 줬다. 애니메이션은 T033 브라우저에서 확인
- [X] T032 [US2] 웹앱 테스트·스냅샷 정리 — `cd webapp/channels && npm run test -- header_footer_route about_build_modal mattermost_logo logo_dark_blue site_name_and_description unreads_status_handler linking_landing_page signup password_reset select_team admin_navbar_dropdown`를 돌린다. 스냅샷 갱신은 diff가 로고 path·브랜드 문구뿐일 때만 하고, 갱신한 스냅샷 파일 목록을 남긴다
      - 관련 20개 경로 jest: 367개 중 5개 실패 → About 4개는 기준선과 같은 이름, `UnreadsStatusHandler › set correctly the title`는 의도한 대체값 변경이라 기대값을 `O'talk - Join a team`으로 고침(`// okrbest:`). 스냅샷 갱신 없음
- [X] T033 [US2] 화면 캡처 — 로컬 서버(`npm run run`, `make run-server`)를 새 브라우저 프로필로 열어 quickstart.md 4절 표의 7개 화면을 라이트·다크 테마로 캡처한다. 사이트 이름을 비운 경우와 `테스트회사`로 설정한 경우의 `curl -s http://localhost:8065/ | grep -o '<title>[^<]*</title>'` 출력도 남긴다
      - 실행 환경: `npm run run`(감시 빌드) + `go run -ldflags BuildNumber=dev ./cmd/mattermost`(DB `mattermost_test`), Playwright 1280×800. 캡처는 `.playwright-mcp/035-*.png`(git 무시 대상)
      - 환경 문제 둘(우리 코드와 무관, systematic-debugging으로 원인 확인): ① ldflags 없이 띄우면 `BuildNumber`가 `dev`가 아니라 CSP 헤더에 `unsafe-eval`이 없다(`handlers.go:99`) ② 서버가 시작할 때 `utils/subpath.go`의 `updateRootFile`이 `root.html` CSP meta에서 웹팩 개발 모드의 `unsafe-eval`을 지운다 → 서버 기동 뒤 `root.html`을 touch해 감시 빌드가 다시 내보내게 했다(내용 변화 없음)
      - 탭 제목: 사이트 이름 `O'talk`→`<title>O&#39;talk</title>`, `테스트회사`→`<title>테스트회사</title>`, 빈 값→`<title>O&#39;talk</title>`(`$S/quickstart-3.txt`, 끝나고 원래 값 복원). 빌드 결과 `dist/root.html`도 `O&#39;talk` 유지
      - 화면: 첫 로딩(과녁 + 회전 링, 링 지우기·점 축소 단계까지 확인) ✓, 랜딩(왼쪽 위 워드마크, "O'talk을(를) 보거나") ✓, 로그인(워드마크, 배지 없음, 하단 `© 2026 OKR Best Inc.`) ✓, 시스템 메시지 아바타(과녁) ✓, 환영 패널 "O'talk에 오신 것을 환영합니다" ✓, 도움말 메뉴 "O'talk 사용자 가이드" ✓, About(라이트·다크: 과녁 로고, "O'talk 팀 에디션", 저작권 OKR Best Inc., OSS 고지 유지) ✓
      - 파비콘: 읽지 않은 채널이 있는 상태에서 `link[rel=icon]` 5개가 `favicon-unread-*` 생성 파일과 바이트 일치. 기본 파비콘·메일 로고도 서버 응답 = 저장소 파일. 멘션(빨간 점) 변형은 멘션 상황을 만들지 않아 미검증
      - 검증 계정 `otalk-check@example.com`을 로컬 DB에 만들어 썼고 끝난 뒤 비활성화(`delete_at` 설정)
      - 범위 밖 발견: 로그인 탭 제목 ko 번역 `login.pageTitle` = "로그인 - 로그인 {siteName}"이 어색하다(기존 문구)

- [X] T033a [US2] (T033 중 추가 발견) 대체값 패턴(`|| 'Mattermost'`)에 걸리지 않던 화면 문구 하드코딩 3곳 — `linking_landing_page.tsx`의 `' Mattermost'`(데스크톱 앱 안내, 2곳), `header_footer_template.tsx` 푸터 `{'Mattermost'}`, `about_build_modal_cloud.tsx` 제목 `{'Mattermost'} {title}`
      - 발견: 로컬 랜딩 화면이 "데스크톱 앱에서 Mattermost을(를) 보거나"로 나왔다. 넓힌 검색 ``['"`] ?Mattermost ?['"`]``에서 UA 판별(`browser_info.ts`)·테마 ID(`preferences.ts`)는 기능 식별자라 제외
      - RED(`$S/red-extra.txt`): 4건 실패(랜딩 2·푸터 1·클라우드 About 1, 클라우드 About은 `Received: Mattermost Cloud`) → GREEN 14개 통과. eslint 경고 수 수정 전후 21건 동일

- [X] T033b [US2] (T033 중 추가 발견) 예전 포크가 `'Mattermost'`를 `'OKR.BEST'` 리터럴로 바꿔 둔 화면 문구 6곳 — About 제목(`about_build_modal.tsx`), 문제 보고 메일 제목(`report_a_problem.ts`), 서식 도움말 이미지 예시 2곳(`help/formatting.tsx`), 라이선스 화면 요금제 이름 2곳(`enterprise_edition_left_panel.tsx`)
      - 발견: About 화면 제목이 "OKR.BEST 팀 에디션"으로 나왔다. ko 카탈로그 검사로는 잡히지 않는 코드 리터럴이다
      - RED(`$S/red-extra2.txt`): 새로 5건 실패(About 제목 테스트 신설, 문제 보고 2·Entry 1은 기대값을 O'talk으로, 서식 도움말 테스트 신설) → GREEN 42개 통과. 남은 About 4건은 기준선 실패와 같은 이름(`Mattermost Team Edition`·커뮤니티 링크 등 예전 포크가 코드만 바꾸고 남긴 낡은 기대값)이라 이번 범위에서 고치지 않았다
      - 확인: 화면용 `OKR.BEST` 문자열 리터럴(주석·en 기본 문구 제외) 0건, 해당 파일 eslint 오류 0

**Checkpoint**: US1·US2 완료 — 사용자가 보는 로고·탭·메일이 모두 O'talk

---

## Phase 5: User Story 3 - 한국어 사용자가 화면 문구에서 하나의 제품명을 본다 (Priority: P2)

**Goal**: ko 문구의 제품명이 O'talk 하나

**Independent Test**: 예외 목록 밖 위반 0건(T048 검사), 환영 화면·시스템 콘솔 표본 확인

### Tests for User Story 3 ⚠️

- [X] T034 [US3] 용어집 검사 테스트 — `i18n/scripts/check_glossary.test.mjs`의 okrbest 케이스(75–78행)를 `Mattermost: {target: "O'talk"}`로 바꾸고, `node --test i18n/scripts/check_glossary.test.mjs`가 실패하는 것을 확인해 출력을 남긴다
      - RED(`$S/red-T034.txt`): `accepts the okrbest rebrand target` 실패(pass 3, fail 1). 옛 표기 `OKR.BEST`도 거부하도록 넓혔다

### Implementation for User Story 3

- [X] T035 [US3] 용어집 — `i18n/scripts/check_glossary.mjs`의 `REBRANDED_TARGETS`를 `{ko: {Mattermost: "O'talk"}}`로, 위 주석을 O'talk 규칙으로 바꾼다. `i18n/glossary/ko.json`의 `Mattermost`·`Mattermost Cloud` 항목 `target`·`note`와 `i18n/glossary/README.md`의 okrbest 문단을 O'talk 규칙(제품명 O'talk, 저작권 OKR Best Inc)으로 고친다. T034 통과와 `node i18n/scripts/check_glossary.mjs` 통과를 확인한다
      - GREEN: check_glossary.test 4개 통과, `check_glossary.mjs` 통과(143 terms), eslint 통과. ko 용어집 note에 받침 조사 규칙과 예외 목록 위치를 적었다
- [X] T036 [US3] 치환 스크립트 — `$S/rebrand_ko.py`를 작성한다. 두 ko 파일에서 `OKR.BEST, Inc.`는 `OKR Best Inc.`로, 그 밖의 `OKR.BEST`는 `O'talk`으로 바꾸고, 바로 뒤 조사를 research R8 대응표(는→은, 가→이, 를→을, 와→과, 로→으로)로 고친다. 원래 JSON 서식(들여쓰기·키 순서·이스케이프)을 그대로 유지한다
      - 스크래치 사본에서 먼저 돌려 건수가 실측과 맞음을 확인(webapp 301 = 저작권 2 + 조사 76 + 일반 223, server 95 = 조사 23 + 일반 72). 대응표 밖 받침 의존 어미(라는·예요 등)는 0건. `\"OKR.BEST\"를`처럼 따옴표 뒤 조사 2건도 처리
- [X] T037 [US3] webapp ko 치환 — T036 스크립트를 `webapp/channels/src/i18n/ko.json`에 적용하고 `git diff`를 키 단위로 전수 검토한다. 조사가 어색한 곳(예: `O'talk에서`가 아니라 `O'talk에서는`처럼 대응표 밖 조사)을 손으로 고친다. 검토한 건수를 남긴다(시작 301건)
      - 적용 결과 webapp 저작권 1·조사 76·일반 223(About 저작권은 T030에서 먼저 바뀜). 조사 99건 전부와 일반 치환 뒤 글자 유형(에서·에·의·띄어쓰기 등)을 검토 — 어색한 곳 없음. `OKR.BEST Enterprise/Professional`(39건)은 예전 포크가 상표를 걷어 낸 요금제 표기라 Mattermost로 되돌리지 않고 `O'talk Enterprise/Professional`로 일관되게 둠. 원문이 GitLab Mattermost였을 `GitLab O'talk` 1건은 그대로
- [X] T038 [US3] server ko 치환 — 같은 방식으로 `server/i18n/ko.json`에 적용하고 전수 검토한다(시작 95건, 복수형 객체 포함)
      - server 조사 23·일반 71(메일 푸터는 T016에서 먼저 바뀜). `OKR.BEST` 0건
- [X] T039 [US3] ko Mattermost 15키 — research R8 "O'talk으로 바꿈" 15키를 `webapp/channels/src/i18n/ko.json`에서 손으로 고친다. "Mattermost 모바일 앱"·"Mattermost Mobile"은 "O'talk 모바일 앱"으로 쓴다. `generic_icons.mattermost`의 ko 값은 `O'talk 로고`로 맞춘다
      - 15개 키 + 같은 Intune 문장의 "이미 사용 중인 Mattermost 인증 방식" 1곳. 남은 Mattermost 값은 webapp 10키·server 8키로 모두 예외 분류
- [X] T040 [US3] 예외 목록 — research R8 "그대로 둠" 17키를 `i18n/rebrand-exceptions.json`에 쓴다. 각 값은 `data-model.md` 3절 `브랜드 예외 목록.이유`의 다섯 값 중 하나다
      - 18키(webapp 10, server 8). research R8 표의 "17"은 합계 오기 — 실제 분류 결과는 18
- [X] T041 [US3] i18n 검증 — `make -C server i18n-verify-all`과 `cd webapp/channels && npm run i18n-verify-translations`를 돌려 T001 기준선과 실패 목록을 diff한다
      - `make i18n-verify` 실패 목록 기준선과 동일(nl.json 중복 3, 경고 3,612). `check_icu.mjs`는 기준선 카탈로그(fc139b344d)에서도 실패하며 오류 목록 diff 0줄. node 테스트 89개·용어집 통과

**Checkpoint**: ko 화면 문구 통일 완료

---

## Phase 6: User Story 4 - 유지보수자가 브랜드 잔존을 자동으로 검사한다 (Priority: P3)

**Goal**: 다음 업스트림 반영·번역에서 Mattermost·OKR.BEST가 되돌아오지 않는다

**Independent Test**: 위반 문구를 일부러 넣으면 검사가 실패하고, 빼면 통과한다

### Tests for User Story 4 ⚠️

- [X] T042 [US4] 검사 테스트 — `i18n/scripts/check_rebrand.test.mjs`를 `i18n/scripts/lib/fixture.mjs` 방식으로 작성해 [contracts/check-rebrand-cli.md](contracts/check-rebrand-cli.md) 테스트 절의 7경우를 검증한다. 스크립트가 없는 상태에서 실패 출력을 남긴다
      - RED(`$S/red-T042.txt`): 스크립트가 없어 7개 모두 실패(pass 0, fail 7)

### Implementation for User Story 4

- [X] T043 [US4] 검사 스크립트 — `i18n/scripts/check_rebrand.mjs`를 contracts/check-rebrand-cli.md대로 구현한다. 예외 목록 검증은 `data-model.md` 3절 `브랜드 예외 목록.이유`·`브랜드 예외 목록.키` 규칙(허용 이유 다섯 값, ko 파일에 없는 키는 실패)을 따른다. 출력 형식은 `data-model.md` 4절 `검사 결과.위치`·`검사 결과.키`·`검사 결과.발견`·`검사 결과.문맥`을 따른다. T042 통과를 확인한다
      - GREEN: 7개 통과. 실제 저장소 `check-rebrand: OK (17584개 문구, 예외 18개)`. eslint의 `no-loop-func` 오류(템플릿 줄 순회 클로저)를 for 문으로 고쳐 i18n 전체 eslint 통과. 계약보다 한 가지를 더 막는다 — 예외 키가 남아 있어도 브랜드 표기가 사라졌으면 "낡은 예외"로 실패
- [X] T044 [US4] 검증 진입점 — `server/Makefile`의 `i18n-verify-all`에 `cd .. && node i18n/scripts/check_rebrand.mjs` 한 줄을 `check_glossary.mjs` 다음에 더한다. CI 워크플로 파일은 고치지 않는다
      - `check_glossary.mjs` 다음 줄. CI 워크플로 파일은 그대로(`i18n-verify-all`이 이미 CI 진입점)
- [X] T045 [P] [US4] 표기 규칙 문서 — research R10 표대로 `.claude/skills/speckit-sync/SKILL.md`·`.cursor/skills/speckit-sync/SKILL.md`·`.agents/skills/speckit-sync/SKILL.md`(세 사본 같은 내용), `SPEC_KIT_GUIDE.md`, `REBRAND.md`, `spec-docs/rebrand.md`를 O'talk·OKR Best Inc 규칙과 `branding/otalk/`·`check_rebrand.mjs` 위치로 고친다
      - speckit-sync 세 사본은 원래 도구별로 내용이 달라 해당 문장만 고침(각 1곳). 추가로 `.cursor/rules/project.mdc` 프로젝트명도 정식 명칭으로
- [X] T046 [P] [US4] 헌법 PATCH 개정 — `.specify/memory/constitution.md`의 제목·서문·원칙 IV의 리브랜드 이름을 O'talk으로 바꾸고 버전을 1.5.2, Last Amended를 작업일로 올린다. Sync Impact Report에 변경 사유와 영향 문서를 적는다. 원칙 IV의 저작권 헤더·NOTICE 요건은 바꾸지 않는다
      - 1.5.1 → 1.5.2, 원칙 IV에 확인 방법(`check_rebrand.mjs`) 한 문장 추가. `check-workflow-wiring.sh` 통과 51 / 실패 0
- [X] T047 [US4] 분기 기록 — `spec-docs/upstream/upstream-adapted-divergences.md`에 `data-model.md` 5절 `업스트림 분기 기록 항목.바꾼 업스트림 파일`·`.재적용 방법`·`.충돌 예상 지점`을 채운 절을 더한다
- [X] T048 [US4] 현재 저장소 검사 — `node i18n/scripts/check_rebrand.mjs`가 위반 0건으로 통과하는지, ko 값 하나에 `Mattermost`를 넣으면 그 키를 보이며 실패하는지 두 출력을 남기고 되돌린다(SC-005)
      - `$S/T048-fail.txt`: `admin.oauth.dcrDescription`에 `Mattermost`를 넣자 키·문맥을 보이며 exit 1. 되돌린 뒤 `check-rebrand: OK`(`$S/T048-pass.txt`), ko.json diff 없음

**Checkpoint**: 모든 사용자 스토리 완료

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T049 `web-design-guidelines` 검토 — 스킬을 호출해 바꾼 파일(`header.tsx`, `about_build_modal.tsx`, `mattermost_logo.tsx`, `logo_dark_blue_svg.tsx`, `initial_loading_screen_template.html`, `server/templates/partials/logo.mjml`)과 관련 공통 컴포넌트를 검토한다. 대체 텍스트·`aria-label`·다크 테마 대비를 본다. 결과와 미검증 항목을 이 과제 옆에 적는다
      - 읽은 규칙: 스킬 동봉 `references/command.md`(upstream 434b7f91). 대상: `header.tsx`, `about_build_modal.tsx`, `mattermost_logo.tsx`, `logo_dark_blue_svg.tsx`, `linking_landing_page.tsx`, `help/formatting.tsx`, `initial_loading_screen_template.html`, `partials/style.mjml`
      - 이번 변경이 만든 위반 0. 통과: 헤더 링크 `aria-label` = 사이트 이름/O'talk, `MattermostLogo`는 `role=img` + 번역된 라벨("O'talk 로고"), 메일 로고 `<img>`는 `alt="O'talk"`·width/height 명시, 서식 도움말 예시 `alt="O'talk Logo"`
      - 기존부터 있던 항목(이번에 고치지 않음): ① `linking_landing_page.tsx:447` 랜딩 머리 로고 `<img>`에 `alt`·width/height 없음 ② `initial_loading_screen.css`에 `prefers-reduced-motion` 없음 ③ `logo_dark_blue_svg.tsx` 워드마크가 라벨 있는 링크 안에서 `aria-hidden` 없이 읽힘 ④ 브랜드 이름에 `translate="no"` 없음
      - 미검증: 스크린 리더 실제 낭독, 고대비 모드
- [X] T050 [P] 브랜드 원본 README 보강 — `branding/otalk/README.md`에 확정 시안 캡처와 파생 파일 목록을 연결한다
      - `branding/otalk/README.md`에 "확정 이력" 절(시안 B · Black, 흰색 판, 비율 4.086, 메일 90×22) 추가. 비교판 이미지는 스크래치에만 두고 저장소에 넣지 않았다

### 완료 검증 (고정 — 지우지 않는다)

증거를 남기는 과제다. 셋 다 없으면 게이트를 통과해도 결함이 남는다
(근거: WORKFLOW_PORTING_GUIDE.md 4-3·4-4절).

- [X] T051 품질 게이트 — 접촉 패키지 게이트를 돌리고, 실패 목록이 구현 전 기준선과
      - 결과는 아래 "완료 검증 기록" 표
      같은지 **diff로 보인다**. 개수 비교로 대신하지 않는다
- [X] T052 종단 검증 — 빌드·배포 후 quickstart.md 시나리오를 **실제 환경에서** 훑고
      - 결과는 아래 "완료 검증 기록" 표. 개발 서버(`*.okrbest.com`) 배포 확인은 미실행
      절별 통과·실패를 기록한다. 환경이 없어 못 돌리면 `미실행`으로 적는다
- [X] T053 SC 검증 — spec.md의 SC-### 각각을 **실측값**으로 확인한다 (추정 금지)
      - 결과는 아래 "완료 검증 기록" 표

---

## Phase 8: 범위 조정 — 범위 밖으로 적었던 다섯 항목 정리 (2026-12-21 사용자 요청, PR #641 병합 전)

**Purpose**: spec FR-019~FR-023. 리브랜딩 정책(제품명 O'talk, 옛 이름 OKR.BEST 퇴출, OSS 고지 유지)에 맞춰 남은 항목을 같은 PR에서 닫는다

- [X] T054 [US4] 브랜드 검사를 영문 카탈로그의 `OKR.BEST`까지 넓힌다 — `i18n/scripts/check_rebrand.test.mjs`에 경우 8을 먼저 쓰고 `i18n/scripts/check_rebrand.mjs`에 `EN_CATALOGS` 순회 추가. 영문의 Mattermost는 검사하지 않는다(후속 spec)
      - RED(`$S/red-T054.txt`): 새 경우 1건 실패 → GREEN 8개 통과. 적용 직후 실제 저장소는 `webapp en … OKR.BEST` 81건 위반으로 실패(T055 대상)
- [X] T055 [US3] 코드 기본 문구 40개 파일 84개 문자열과 `webapp/channels/src/i18n/en.json` 81줄의 `OKR.BEST`를 O'talk으로 — `$S/rebrand_code.py`(주석 줄 제외, 어포스트로피 때문에 작은따옴표 문자열은 큰따옴표로, 안에 큰따옴표가 있으면 이스케이프·JSX 속성은 `{'…'}`)로 바꾸고 `npm run i18n-extract`로 en.json 재생성
      - 결과: en.json 정확히 81줄 변경·`OKR.BEST` 0, `i18n-extract:check` exit 0, `check-rebrand: OK (29606개 문구, 예외 18개)`, 바뀐 파일 eslint 오류 0. 옛 문구를 기대하던 `manage_languages.test.tsx` 1건은 기대값을 O'talk으로 고침
- [X] T056 [US3] 로그인 탭 제목 ko `login.pageTitle` "로그인 - 로그인 {siteName}" → "로그인 - {siteName}"(en "Log in - {siteName}"과 같은 구조)
      - 확인: 로컬 브라우저 `document.title` = "로그인 - O'talk". 번역 문자열만 바뀌어 단위 테스트는 두지 않았다(미검증 아님 — 브라우저 실측)
- [X] T057 [US2] 랜딩 머리 로고 `<img>`에 `alt={siteName || "O'talk"}`·`width={255}`·`height={62}`(`linking_landing_page.tsx`), 로고 아이콘 영문 라벨 `generic_icons.mattermost` "Mattermost Logo" → "O'talk Logo"(코드·en.json·번역자 설명)
      - RED(`$S/red-T057.txt`): 랜딩 로고 테스트·About 로고 라벨 단언 각 1건 실패 → GREEN. 브라우저 실측 alt "O'talk", 255×62. 랜딩 파일 eslint 경고 수 전후 8건 동일
      - 게이트에서 발견: `cloud_preview_modal/preview_modal_content.test.tsx` 2건이 라벨을 `'Mattermost Logo'`로 하드코딩해 실패 → 기대값을 "O'talk Logo"로(의도한 변경). 저장소 전체에서 이 라벨을 기대하는 테스트는 이 파일뿐
- [X] T058 [US2] 첫 로딩 화면 `prefers-reduced-motion` 대응 — `initial_loading_screen.css`에 미디어 블록 추가. 화면이 `animationend`를 받아야 스스로 사라지므로 `animation: none`이 아니라 길이 0.01ms·지연 0으로 줄였다(`initial_loading_screen_class.ts` 58–67행)
      - 확인(Playwright `emulateMedia`): reduce → 계산값 `animation-duration 1e-05s`, `delay 0s` / no-preference → `1s`, `2s`. reduce 상태로 랜딩을 열어 로딩 화면 요소가 제거되는 것 확인. 규칙이 서버 번들(`main.*.js`)에 포함됨. stylelint 통과. jsdom은 미디어 쿼리를 계산하지 못해 Jest 테스트는 두지 않았다
- [X] T059 [US2] About 테스트 4건의 낡은 기대값 — `Mattermost Entry/Team Edition/Cloud` → O'talk, 커뮤니티 링크 `mattermost.com/community/?utm…` → `okr.best/community/`(`useExternalLink`는 mattermost.com에만 추적 파라미터를 붙인다), 클라우드 `Mattermost Version:` → `O'talk Version:`. OSS 고지 링크(github.com/mattermost/…/NOTICE.txt) 기대는 유지
      - RED: 기준선부터 4건 실패(`$S/baseline-list-jest-tests.txt`) → GREEN 13개 모두 통과
- [X] T060 게이트 재확인 — 아래 "범위 조정 뒤 게이트" 표

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: 의존 없음
- **Foundational (Phase 2)**: Setup 뒤. **T008 사용자 확정**에서 멈춘다. US1·US2를 막는다
- **US1 (Phase 3)**: Phase 2 뒤
- **US2 (Phase 4)**: Phase 2 뒤. US1과 독립(공유 파일 없음 — 메일 로고는 US1, 웹 로고는 US2)
- **US3 (Phase 5)**: Phase 1 뒤라면 언제든. 브랜드 원본이 필요 없다. T039의 `generic_icons.mattermost`는 T027과 같은 기능이지만 파일이 다르다
- **US4 (Phase 6)**: T042·T043은 언제든. T048(현재 저장소 통과)은 US3 완료 뒤
- **Polish (Phase 7)**: 모든 스토리 뒤

### Within Each User Story

- 테스트 과제를 먼저 쓰고 실패 출력을 남긴 뒤 구현한다
- 같은 파일을 다루는 과제(T022↔T019, T023↔T020, T028↔T021)는 순서대로 진행한다
- `webapp/channels/src/i18n/ko.json`을 고치는 T030·T037·T039는 동시에 하지 않는다

### Parallel Opportunities

- Phase 1: T002·T003
- US1: T016·T017 (T013~T015와 파일이 다름)
- US2: 테스트 T019·T020·T021, 구현 T024·T026·T027·T029
- US4: T045·T046
- Phase 2가 끝나면 US1과 US2를, Phase 1이 끝나면 US3를 따로 진행할 수 있다

---

## Parallel Example: User Story 2

```bash
# 테스트 먼저 (서로 다른 파일)
Task: "TestTeamSettingsDefaultSiteNameIsOtalk in server/public/model/config_test.go"
Task: "TestRootHTMLTitleMatchesDefaultSiteName in server/channels/web/root_html_title_test.go"
Task: "header.test.tsx in webapp/channels/src/components/header_footer_route/"

# 서로 다른 파일의 구현
Task: "PWA 매니페스트 in webapp/channels/webpack.config.js"
Task: "워드마크 컴포넌트 in logo_dark_blue_svg.tsx"
Task: "아이콘 컴포넌트 in mattermost_logo.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Phase 1 → Phase 2(사용자 확정 포함)
2. Phase 3(US1, 메일) → 개발 서버 메일로 검증
3. 메일이 고객사에 가장 먼저 닿는 접점이므로 여기서 멈추고 배포해도 가치가 있다

### Incremental Delivery

1. 브랜드 원본 확정 → US1 메일 → US2 웹앱 화면 → US3 ko 문구 → US4 재발 방지
2. US3는 원본 확정을 기다리는 동안 먼저 진행해도 된다

---

## Notes

- 커밋은 과제 묶음 단위로 Conventional Commits(`feat(035):`, `fix(035):`, `docs(035):`)를 쓴다
- 업스트림 파일을 고친 곳에는 `// okrbest:` 마커를 남긴다(JSON·이미지 제외)
- 스크래치(`$S`) 결과물은 커밋하지 않는다. 확정 원본만 `branding/otalk/`에 넣는다

---

## 완료 검증 기록 (2026-12-21)

`$S` = `/tmp/claude-1000/s/213535514799/scratchpad/035`. 기준선은 `fc139b344d`(작업 시작 직전), `npm ci`로 lockfile과 맞춘 뒤 측정했다.

### 품질 게이트 — 기준선 대비 실패 목록 diff (T051)

| 게이트 | 명령 | 기준선 | 구현 후 | diff |
|---|---|---|---|---|
| jest 스위트 | `cd webapp/channels && npx jest --silent --ci` | 실패 27 | 실패 27 (통과 1,154 → 1,156) | 새 실패 0, 해소 0 |
| jest 테스트 | 같음 | 실패 138 | 실패 138 (통과 13,185 → 13,197) | 새 실패 0, 해소 0 |
| tsc | `npm run check-types` | 오류 4 | 오류 4 | 같음 |
| eslint·stylelint | `npm run check` | 오류 50 | 오류 50 | 같음 |
| Go 테스트 | `go test ./channels/web/ ./public/model/ ./config/ ./channels/app/email/` | 실패 0(Inbucket 켠 재측정) | 실패 0 | 같음 |
| go vet(check-style) | `make check-style` | 1(로컬 전용 `plugins/mattermost-ai` 헤더) | 1 | 같음 |
| i18n-verify | `make i18n-verify` | nl.json 중복 3 | 같음 | 같음 |
| i18n 나머지 | node 테스트·용어집·check_rebrand·eslint·i18n-extract:check | 통과(89) | 통과(96) | 신규 7 |
| ICU 검사 | `node scripts/check_icu.mjs` | 실패(키 불일치 경고) | 같은 목록 | diff 0줄 |

목록 파일: `$S/baseline-list-*.txt`, `$S/after-list-*.txt`.

### 종단 검증 — quickstart.md (T052)

| 절 | 결과 | 증거 |
|---|---|---|
| 1. 자산 생성 재현성 | 통과 | `--out`으로 두 번 실행, 33개 파일 `diff -r` 동일 |
| 2. 브랜드 검사 | 통과 | `check-rebrand: OK (17584개 문구, 예외 18개)`, 주입 시 exit 1(`$S/T048-*.txt`) |
| 3. 기본값·탭 제목 결합 | 통과 | Go 테스트 통과, 실서버 `<title>` 치환 3경우(`$S/quickstart-3.txt`) |
| 4. 웹앱 화면 | 통과(일부 미검증) | `.playwright-mcp/035-*.png`. 멘션 파비콘 변형·스크린 리더 미검증 |
| 5. 알림 메일 | 로컬 통과 / 개발 서버 미실행 | Inbucket 4종(`$S/sc001.txt`, `.playwright-mcp/035-mail-reset.png`). 개발 서버는 이 브랜치를 배포하지 않아 미실행 |
| 6. 게이트 diff | 통과 | 위 표 |

### SC 실측 (T053)

| SC | 실측값 | 판정 |
|---|---|---|
| SC-001 메일 로고·푸터 | 가입 환영·비밀번호 재설정·이메일 인증·초대 4종 모두 로고 `alt="O'talk"`(90×22), 푸터 `© 2026 OKR Best Inc.`, `Mattermost` 0회, `Geng Road` 0회 | 통과(로컬). 개발 서버 메일은 배포 후 확인 필요 |
| SC-002 탭·파비콘·로그인·About | 탭 `O'talk`, 서버가 내려 준 파비콘 = 생성 파일(기본·읽지 않음 5종 바이트 일치), 로그인 헤더 워드마크, About 과녁 로고 | 통과 |
| SC-003 ko 제품명 | 시작 386줄(Mattermost 35 + OKR.BEST 351, 출현 수로는 OKR.BEST 396) → 예외 밖 0. 남은 표기 20회는 모두 예외 18키 안 | 통과 |
| SC-004 템플릿 하드코딩 | 1개 파일 → 0 | 통과 |
| SC-005 검사 통과·실패 | 현재 통과, 주입 시 실패 | 통과 |
| SC-006 OSS·라이선스 고지 | About의 "O'talk은 Mattermost에서 제공하는 오픈 소스 소프트웨어(서버, 데스크톱 및 모바일 앱)로 가능해졌습니다." 유지(제품명만 바뀜), 소스 저작권 헤더·NOTICE.txt 변경 없음 | 통과 |
| SC-007 게이트 회귀 | 새 실패 0 | 통과 |

### 남은 일

- 개발 서버(`develop` 배포) 실메일·실화면 확인 — PR 병합·배포 뒤
- 범위 밖 발견: `login.pageTitle` ko 어색함, 랜딩 로고 `<img>` alt·크기 없음, 로딩 화면 `prefers-reduced-motion` 없음, About 테스트 4건의 낡은 기대값(기준선 실패), en 문구 `OKR.BEST` 82건(후속 spec)

### 범위 조정 뒤 게이트 (T060)

| 게이트 | 기준선 | Phase 8 뒤 | diff |
|---|---|---|---|
| jest 스위트 | 실패 27 | 실패 26 (통과 1,157) | 새 실패 0, 해소 1(`about_build_modal.test.tsx`) |
| jest 테스트 | 실패 138 | 실패 134 (통과 13,202) | 새 실패 0, 해소 4(About) |
| tsc | 오류 4 | 오류 4 | 같음 |
| eslint·stylelint | 오류 50 | 오류 50 | 같음 |
| i18n | node 테스트 89 통과 | 97 통과, 용어집·`check-rebrand: OK (29606개 문구, 예외 18개)`·i18n eslint·`i18n-extract:check` 통과 | 신규 8 |
| ICU 검사 | 기준선 목록 | 같은 목록 | diff 0줄 |

서버 코드는 Phase 8에서 바뀌지 않아 Go 게이트는 앞 표 그대로다. 목록: `$S/after2-list-*.txt`, `$S/after3-list-jest-*.txt`.

