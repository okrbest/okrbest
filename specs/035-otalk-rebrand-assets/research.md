# Research: O'talk 리브랜딩 1차

**작성일**: 2026-12-21 · **기준 커밋**: `ad99c91397` (master `fbda5aa5c8` + spec)

이 문서는 plan의 Technical Context에서 미확정이던 항목을 실측으로 확정한다. 각 항목은 결정·근거·검토한 대안 순서로 적는다.

## R1. 아이콘 원본을 어떻게 얻나

**결정**: okrbest-mobile의 PNG를 측정해 SVG로 다시 그린다. 원본 PNG는 기준 이미지로만 쓴다.

**근거**: okrbest-mobile에 벡터 원본이 없다. Android 적응형 아이콘도 PNG 레이어(`ic_launcher_foreground.png`)뿐이다. 도형이 원 세 겹이라 측정값으로 정확히 다시 그릴 수 있다. `logo.png`(667×667) 가운데 가로줄을 측정한 값은 다음과 같다.

| 요소 | 측정 (px) | 바깥 반지름 R 대비 |
|---|---|---|
| 바깥 원 지름 | 600 (x 34–633) | R = 1 |
| 링 두께 | 102 | 0.34 |
| 링 안쪽 반지름 | 198 | 0.66 |
| 가운데 점 반지름 | 104 | 0.347 |
| 색 | `#0866FF` (8,102,255) | — |

`logo.png`의 흰 부분은 투명이다. 앱 아이콘(`icon.png` 152×152)은 반대로 파란 라운드 사각형 위에 흰 링과 흰 점을 올린 판이다. 모서리 반지름은 약 0.22×변이다(첫 행 x=20, 20행부터 x=0).

**검토한 대안**: PNG를 그대로 축소해 쓴다 → 파비콘 16px·고해상도 메일 로고에서 흐려지고 흰색판을 만들 수 없어 버렸다.

## R2. 워드마크 글자를 어떤 글꼴로 만드나

**결정**: 웹앱에 이미 번들된 Metropolis를 쓰고, 글자는 윤곽선(path)으로 바꿔 SVG에 넣는다. 굵기는 SemiBold와 Black 두 후보로 시안을 만들어 사용자 확정 때 고른다.

**근거**:
- 새 글꼴을 들이지 않는다(spec 가정). `webapp/channels/src/fonts/`에 Metropolis Light·Regular·SemiBold·Black, Open Sans, Noto Sans KR이 있다.
- 과녁 아이콘은 정원(正圓) 세 겹이다. Metropolis는 기하학적 산세리프라 `O`·`a`의 둥근 획이 아이콘과 같은 언어를 쓴다. Open Sans는 인문주의 산세리프라 원과 어울림이 약하다.
- 글자를 윤곽선으로 바꾸면 메일 클라이언트·이미지 변환기에 글꼴이 없어도 똑같이 그려진다.
- 윤곽선 추출은 일회성 작업이다. 스크래치 디렉터리에 `opentype.js`를 받아 `Metropolis-*.woff`에서 뽑는다. 저장소에는 결과 SVG만 들어가고 도구 의존성은 들이지 않는다.

**검토한 대안**: Noto Sans KR → 한글이 없는 로고에는 이점이 없다. 회사 워드마크 글꼴(굵은 그로테스크) → 원본 글꼴 파일이 저장소에 없다.

## R3. SVG에서 크기별 PNG를 어떻게 만드나

**결정**: `webapp/node_modules/sharp`(libvips 8.18, librsvg 2.63 포함)로 렌더링하는 생성 스크립트를 둔다. 스크립트와 SVG 원본은 저장소의 `branding/otalk/`에 커밋한다.

**근거**: 이 환경에는 Pillow·ImageMagick·Inkscape·cairosvg가 없다. `sharp`는 webapp 의존성으로 이미 설치되어 있고 SVG를 정확히 래스터화한다. 스크립트가 있으면 이후 크기 추가나 색 조정 때 같은 결과를 다시 만들 수 있다(FR-003).

**검토한 대안**: 헤드리스 Chromium 스크린샷 → 투명 배경·정확한 픽셀 크기를 맞추기 번거롭다. 손으로 PNG를 만든다 → 재현할 수 없다.

## R4. 메일 로고 비율을 바꾸면 템플릿을 어떻게 다시 만드나

**결정**: `server/templates/partials/style.mjml`의 `logo` 클래스 `width`·`height`를 새 비율로 고치고 `npx -y mjml@4.9.0`으로 모든 `*.mjml`을 다시 컴파일한다. 결과 `*.html`을 함께 커밋한다.

**근거**: 서버는 컴파일된 `*.html`만 읽는다. 현재 커밋된 `reset_body.html`·`invite_body.html`을 mjml 4.9.0으로 다시 컴파일하니 바이트 단위로 같았다(2026-12-21 실측). 따라서 크기 변경 외의 diff는 생기지 않는다. 래퍼는 `server/templates/Makefile`의 `build` 규칙과 같게 `{{define "<이름>"}}` … `{{end}}`로 감싼다.

현재 표시 상자는 132×21.76px(6.07:1)로 고정이다. 새 워드마크 비율이 다르면 이 상자에 맞춰 늘어나므로 반드시 고쳐야 한다.

## R5. 사이트 이름 기본값과 `root.html` 제목의 결합

**결정**: `TeamSettingsDefaultSiteName`을 `"O'talk"`으로 바꾸고, `root.html`의 `<title>`을 HTML 이스케이프한 값 `O&#39;talk`으로 바꾼다. 두 값이 일치하는지 Go 테스트로 묶는다.

**근거**: [server/channels/web/static.go:115-119](../../server/channels/web/static.go)는 `root.html`에서 `<title>` + `html.EscapeString(TeamSettingsDefaultSiteName)` + `</title>`을 찾아 설정된 사이트 이름과 Open Graph 태그로 바꾼다. Go의 `html.EscapeString("O'talk")`은 `O&#39;talk`이다. `root.html`이 `<title>O'talk</title>`이면 찾기에 실패해 오류 없이 치환만 사라진다. 지금은 기본값과 `root.html`이 모두 `Mattermost`라 우연히 맞는다.

**검토한 대안**: 기본값을 `OKRBEST O'talk`으로 한다 → 탭 제목이 길어지고 모바일 앱 표기(O'talk)와 어긋난다. 어포스트로피를 피해 `Otalk`으로 한다 → 브랜드 표기가 틀린다.

## R6. 웹앱에 박힌 `'Mattermost'` 대체값

**결정**: 사이트 이름이 비었을 때 쓰는 대체값 15곳(13파일)과 `site_name_and_description.tsx`의 기본 인자를 `"O'talk"`으로 바꾼다. 로그인 헤더(`header_footer_route/header.tsx`)는 사이트 이름이 비었거나 기본값과 같으면 O'talk 워드마크를 보이고, 에디션 배지(`TEAM EDITION`·`ENTRY EDITION`)는 보이지 않게 한다.

**근거**: 현재 헤더는 사이트 이름이 `Mattermost`와 같을 때만 로고를 그리고, 그 밖에는 사이트 이름 글자만 쓴다. 대체값만 바꾸고 이 비교를 그대로 두면 기본 설정 서버의 로그인 화면에 로고가 사라진다. 에디션 배지는 Mattermost 제품 등급 표시라 O'talk 화면에 맞지 않는다.

비교 대상 상수를 한 곳에 두면 import 줄이 업스트림 파일마다 늘어 충돌 면이 커진다. 그래서 문자열 리터럴을 제자리에서 바꾸고, 파일 목록을 분기 기록에 남긴다.

## R7. 첫 로딩 화면의 나침반 애니메이션

**결정**: `initial_loading_screen_template.html`의 회전 링(spinner)은 그대로 두고, 가운데 나침반 그룹(`LoadingAnimation__compass*`)을 O'talk 과녁(링+점)으로 바꾼다. 바늘 마스크는 지운다.

**근거**: 웹앱을 열 때마다 보이는 Mattermost 로고다(업스트림 `ce96b80208`, 2026-01). 회전 링은 브랜드 요소가 아니라 진행 표시다. 과녁은 정지 도형이라 바늘 애니메이션이 필요 없다. 해당 CSS 규칙은 남아도 대상 요소가 없어 영향이 없다.

## R8. ko 문구 치환과 한국어 조사

**결정**: 치환 스크립트로 바꾸되 조사 대응표를 적용하고, 결과 diff를 사람이 전수 검토한다.

**근거**: "OKR.BEST"(오케이알베스트)는 모음으로 끝나고 "O'talk"(오톡)은 받침 ㄱ으로 끝난다. 실측한 뒤따르는 조사:

| 범위 | 전체 | 바꿀 조사 (는→은, 가→이, 를→을, 와→과, 로→으로) | 그대로 (에서·에·의·조사 없음 등) |
|---|---|---|---|
| webapp ko | 301 | 74 (는 24, 가 23, 를 15, 와 10, 로 2) | 227 |
| server ko | 95 | 23 (는 9, 가 9, 를 2, 와 3) | 72 |

`OKR.BEST, Inc.`(웹앱 2건)는 제품명이 아니라 저작권 표기이므로 대응표 대신 저작권 규칙(OKR Best Inc)으로 바꾼다.

ko 문구의 `Mattermost·매터모스트` 32키 분류:

| 처리 | 키 (요약) | 이유 |
|---|---|---|
| O'talk으로 바꿈 (15) | LDAP 설명 6건(`dn_and_filters.subtitle`, `adminFilter`, `groupFilter`, `guestFilter`, `idAttr`, `maximumLoginAttempts`), `customProfileAttribDescSaml`, `elasticsearch.skipTLSVerificationDescription`, `google.EnableMarkdownDescOpenId`, Intune 4건(`authService`, `clientId`, `enable`, `tenantId`), `intune_feature_discovery.description`의 "Mattermost Mobile" 부분, `oauth.dcrDescription` | 우리 제품(서버·앱)을 가리킨다 |
| 그대로 둠 (17) | 라이선스 상품명(`about.enterpriseEditionLearn`, `compliance_export_feature_discovery.title`, `intune_feature_discovery`의 "Mattermost Enterprise Advanced"), 평가 계약 5건(`trial-request.accept-terms`, `feature_restricted_modal.agreement`, `onboardingTask.checklist.disclaimer`, `start_trial_form.disclaimer`, `api.license.request-trial...`), 업스트림 회사·서비스 6건(`enableSecurityFixAlertDescription`, `get_latest_version.disabled`, `atmos_camo_image_proxy_removed`, `cluster_not_enabled` 2건, `push_test_proxy` 3건), 라이선스 판매처(`addOn.notLicensedWarning`), OSS 출처(`about.notice`의 Mattermost) | 오픈 소스 출처·상표·라이선스·Mattermost 회사의 서비스를 가리킨다 |

## R9. 재발 방지 검사를 어디에 붙이나

**결정**: `i18n/scripts/check_rebrand.mjs`와 `check_rebrand.test.mjs`를 새로 만들고, `server/Makefile`의 `i18n-verify-all`에 한 줄을 더한다. 예외 키는 `i18n/rebrand-exceptions.json`에 이유와 함께 둔다.

**근거**:
- `i18n-verify-all`은 이미 `node --test 'i18n/scripts/**/*.test.mjs'`와 `check_glossary.mjs`를 실행한다. 같은 자리에 붙이면 CI 워크플로 파일(CODEOWNERS 보호 경로)을 고치지 않는다.
- 검사 대상: `webapp/channels/src/i18n/ko.json`, `server/i18n/ko.json`(제품명 `Mattermost|매터모스트|OKR\.BEST`), `server/templates/*.html`(`Mattermost`). 예외 키는 통과시키고 `:mattermost:` 이모지 코드는 지운 뒤 검사한다. okrbest-mobile의 `check-rebrand.sh`와 같은 방식이다.
- 번역 용어집도 함께 고친다. `i18n/glossary/ko.json`의 `Mattermost` 대상값, `check_glossary.mjs`의 `REBRANDED_TARGETS`, 그 테스트, 용어집 README의 okrbest 문단이 모두 `OKR.BEST`다. 이것을 두면 번역 파이프라인이 새 ko 번역에 계속 `OKR.BEST`를 넣는다.

**알려진 기존 실패**: CI의 `pr-ci / Verify translations`는 master에서도 실패한다(buildenv 산출물 없음, 번역 키 불일치 3,616건. PR #638·#640에서 같은 목록). 그래서 이 검사의 통과 증거는 로컬 실행 출력으로 남긴다.

## R10. 표기 규칙을 담은 다른 문서

**결정**: 다음 문서의 브랜드 표기를 O'talk·OKR Best Inc 규칙으로 고친다.

| 파일 | 현재 | 고칠 내용 |
|---|---|---|
| `.specify/memory/constitution.md` 22·24·87행 | OKR.BEST 리브랜드 | 원칙 IV의 리브랜드 이름. 헌법 개정 절차(Governance)를 따른다 |
| `.claude/skills/speckit-sync/SKILL.md` 66행 (+ `.cursor/`·`.agents/` 사본) | Mattermost→OKR.BEST | Mattermost→O'talk |
| `SPEC_KIT_GUIDE.md` 324행 | 리브랜드(OKR.BEST) 문자열 | O'talk |
| `REBRAND.md` 표기 규칙 표 | SiteName `OKRBEST O'talk` | 사이트 이름 기본값 O'talk, 저작권 OKR Best Inc |
| `spec-docs/rebrand.md` | 로고 목록 | 이번에 바꾼 파일과 `branding/otalk/` 원본 위치 |

확인 결과(2026-12-21): `speckit-sync`는 preset이 생성하는 파일이 아니다. `.specify/okrbest-preset/`에는 `speckit.implement.outline.md`와 `tasks-template.md`만 있다. 그래서 세 사본(`.claude/`, `.cursor/`, `.agents/`)을 직접 같은 내용으로 고친다.

헌법은 Governance 절에 따라 PATCH 개정(1.5.1 → 1.5.2, 문구 명확화)으로 처리한다. 원칙 IV의 내용(저작권 헤더·NOTICE 유지)은 바뀌지 않고 리브랜드 이름만 바뀐다. Sync Impact Report를 갱신한다.

## R11. 설계 근거 — 워드마크 디자인 방향 (frontend-design 적용)

`frontend-design` 스킬을 읽고 로고 하나에 맞게 적용했다. 새 UX 근거가 필요한 화면 설계는 없으므로 `ui-ux-pro-max` 검색은 실행하지 않았다.

**색 토큰**

| 이름 | 값 | 쓰는 곳 |
|---|---|---|
| O'talk Blue | `#0866FF` | 과녁 아이콘. 모바일 앱과 같은 값 |
| OKRBEST Navy | `#333D9D` | 밝은 배경 워드마크의 글자, 파비콘 읽지 않음 점. 회사 워드마크 BEST와 같은 값 |
| Paper | `#FFFFFF` | 어두운 배경판의 아이콘·글자, 앱 아이콘 안쪽 도형 |
| Mention Red | `#D24B4E` | 파비콘 멘션 점. 업스트림 파비콘의 의미를 그대로 잇는다 |

**글꼴**: Metropolis 한 가족. 글자는 `O'talk` 그대로 쓰고 대문자 변환이나 자간 확대를 하지 않는다.

**배치 시안 두 가지**

```text
시안 A (나란히 놓기)        시안 B (아이콘이 O 자리에 들어감)
 ◎  O'talk                 ◎'talk
 └ 아이콘 높이 = 글자 대문자 높이 × 1.35, 간격 0.28H
```

**기본값 점검과 수정**: 시안 A는 어느 제품에나 쓰는 "아이콘 + 이름" 배치라 기본값에 가깝다. 이름이 O로 시작하고 아이콘이 O 모양 과녁이라는 이 제품만의 우연을 살린 것이 시안 B다. 대담함은 이 한 곳(아이콘이 글자가 되는 것)에만 쓰고, 나머지는 단색 글자·그라데이션 없음·태그라인 없음으로 조용히 둔다. 시안 B는 작은 크기에서 "O'talk"으로 읽히는지가 위험이다. 그래서 두 시안을 메일 실제 크기(높이 22px 안팎)와 로그인 헤더 크기로 렌더링해 비교한 뒤 사용자가 고른다(FR-002).

**파비콘·앱 아이콘**: 파비콘은 투명 배경에 파란 과녁. 멘션·읽지 않음 변형은 업스트림과 같은 자리(오른쪽 아래)에 흰 테두리 점을 얹는다. 홈 화면 아이콘(apple-touch·android-chrome)은 모바일 앱 아이콘과 같은 파란 판 + 흰 과녁으로 만든다.
