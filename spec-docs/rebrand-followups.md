# O'talk 리브랜딩 후속 작업

리브랜딩 1차([specs/035-otalk-rebrand-assets](../specs/035-otalk-rebrand-assets/))와 2차([specs/036-otalk-links-en-brand](../specs/036-otalk-links-en-brand/))를
마친 뒤 남은 일을 모은다. 2026-12-22 기준이다. 헬스 점검 버전 규칙의 문서 링크 누락은 036 브랜치에서 바로 고쳤다. 항목을 처리하면 이 문서에서 지우고 처리한 spec이나 PR을 [REBRAND.md](../REBRAND.md)에 적는다.

정책 정본은 [rebrand.md](rebrand.md)와 constitution 원칙 IV(저작권 헤더·NOTICE·OSS 고지 유지)다.

## 한눈에 보기

| # | 항목 | 우선순위 | 누가 정하나 | 규모 |
|---|---|---|---|---|
| 1 | 운영 서버 링크 전환 확인 | 즉시 | 운영 | 배포 후 확인 |
| 2 | 서버 Go 테스트 전체 실행 | 즉시 | 개발 | 실행·수정 |
| 3 | 앱 다운로드 전용 페이지 | 높음 | 기획 | 페이지 + 링크 교체 |
| 4 | 라이선스 상품명 표기 기준 | 높음 | 기획 | 결정 + 문구 정리 |
| 5 | mattermost.com 링크에 붙는 사용자 식별 쿼리 | 높음 | 기획·개발 | 결정 + 코드 |
| 6 | 푸시 프록시와 공식 앱 링크 | 높음 | 모바일 | 인프라 결정 |
| 7 | About의 "커뮤니티" 문구와 FAQ 연결 | 보통 | 기획 | 문구 또는 페이지 |
| 8 | 도움말 메뉴 두 항목이 같은 페이지로 감 | 보통 | 기획 | 페이지 또는 메뉴 |
| 9 | docs.okrbest.com 문서 사이트 | 보통 | 문서 | okrbest-docs 작업 |
| 10 | 개발자 문서 링크 | 낮음 | 기획 | 결정 |
| 11 | 운영자용 서버 문구(CLI·로그·오류 상세) | 낮음 | 개발 | 문구 + 검사 범위 |
| 12 | 영어·한국어 외 로캘 | 낮음 | 기획 | 정책 결정 |
| 13 | e2e 스펙의 예전 영문 문구 | 낮음 | 개발 | e2e 실행 때 |
| 14 | 링크 실접속 검사의 정기 실행 | 낮음 | 개발 | 스케줄 작업 |
| 15 | 화면 접근성 소소한 지적 | 낮음 | 개발 | 기존 패턴 정리 |
| 16 | 다른 저장소(플러그인·데스크톱·모바일) | 범위 밖 | 각 저장소 | 별도 감사 |

## 즉시 처리할 것

### 1. 운영 서버에서 링크 전환을 확인한다

036 이미지를 배포하면 서버가 기동할 때 예전 upstream 기본값 링크 8개를 O'talk 주소로 옮긴다. 로컬에서는 확인했지만
`team.okrbest.com`과 개발 서버는 배포 전이라 확인하지 못했다(036 SC-002 미실행).

- 할 일: 배포 뒤 [ops-switch.md](../specs/036-otalk-links-en-brand/ops-switch.md) 1절 명령으로 8개 값을 확인한다.
  로그인 화면 하단과 About 링크를 눌러 도착 주소를 기록한다.
- 확인할 위험: 환경 변수(`MM_SUPPORTSETTINGS_*`·`MM_NATIVEAPPSETTINGS_*`)로 덮어쓴 서버, 읽기 전용 설정 서버.
  2026-12-22 기준 `okrbest-deploy`·`okrbest-operator`에는 해당 환경 변수가 없다.

### 2. 서버 Go 테스트 전체를 돌린다

036은 `server/i18n/en.json` 88키의 영문을 바꿨다. 마감 게이트는 기준선 범위(`public/model`, `channels/app/email`,
`channels/web`)와 영향이 보이는 패키지(헬스 점검, mmctl, api4 Health)만 돌렸다. 다른 패키지에 영문 문구를 그대로 비교하는
테스트가 있으면 실패할 수 있다. 실제로 api4 헬스 대시보드 테스트 한 건이 이렇게 실패해 고쳤다.

- 할 일: `cd server && make test-server` 또는 CI에서 전체를 돌리고, 예전 문구를 기대하는 단언을 새 문구로 고친다.

## 결정이 필요한 것

### 3. 앱 다운로드 전용 페이지가 없다

`okr.best/download`가 404라 앱 다운로드 링크를 모두 `https://okr.best/`로 임시 연결했다.

| 위치 | 값 |
|---|---|
| `server/public/model/config.go` `NativeappSettingsDefault{App,Android,Ios}DownloadLink` | `https://okr.best/` |
| `server/channels/web/unsupported_browser.go` 데스크톱 앱 다운로드 2곳 | `https://okr.best/` |
| `webapp/channels/src/utils/constants.tsx` `HostedCustomerLinks.DOWNLOAD`, `CloudLinks.DOWNLOAD_UPDATE`·`DEPLOYMENT_OPTIONS` | `https://okr.best/` |
| 클라우드 환영 메일 대체값(`email.go`) | 위 설정 상수를 따른다 |

- 할 일: okr.best에 다운로드 페이지를 만든 뒤 위 값과 `link-map.json`의 `decided` 항목을 바꾼다.
  설정 기본값을 바꾸면 `config.go`의 이관 규칙도 새 값을 기준으로 맞춘다(임시값 `https://okr.best/`가 저장된 서버를 옮길지 정한다).
- 함께 정할 것: 시스템 콘솔 푸시 설정의 공식 앱 링크(6번)와 같은 페이지를 쓸지.

### 4. 라이선스 상품명 표기 기준이 섞여 있다

영문·한국어 모두 "O'talk Enterprise", "O'talk Professional", "O'talk Entry"처럼 바꾼 문구가 대부분이다. 그러나 1차에서 라이선스
상품명이라는 이유로 남긴 키는 "Mattermost Enterprise"로 나온다. 같은 시스템 콘솔에서 두 표기가 함께 보인다.

- 남긴 키(예외 이유 `license-product`): `admin.compliance_export_feature_discovery.title`("Run compliance exports with Mattermost Enterprise"),
  `admin.intune_feature_discovery.description`, `licensingPage.infoBanner.startTrialTitle`("Start a free 30-day trial of Mattermost Enterprise Advanced")
- 할 일: 우리가 파는 요금제 이름을 정한다. okr.best 가격 페이지의 요금제 이름과 맞는지도 확인하지 않았다.
  정한 뒤 [rebrand-exceptions.json](../i18n/rebrand-exceptions.json)의 `license-product` 키를 정리한다.
- 남겨야 하는 것: Mattermost가 만든 법적 문서와 서비스 이름(라이선스 계약, Hosted·Test Push Notification Service, 고객 포털,
  보안 공지, GitLab Mattermost). 이름을 바꾸면 다른 대상을 가리킨다.

### 5. mattermost.com 링크에 사용자 식별 쿼리가 붙는다

웹앱의 `useExternalLink`(`webapp/channels/src/components/common/hooks/use_external_link.ts`)는 mattermost.com과 하위 도메인
링크에 `utm_*`와 함께 `uid`(사용자 ID)와 `sid`(텔레메트리 ID)를 붙인다. upstream 동작이다.

- 영향: 남긴 upstream 링크(라이선스 계약, 마켓플레이스, 영업 문의, 포럼 등)를 누르면 이 값이 mattermost.com으로 간다.
  036에서 404이던 라이선스 계약 링크를 mattermost.com으로 되돌리면서 이 동작이 그 링크에도 적용됐다.
- 할 일: 개인정보 처리 관점에서 유지할지 정한다. 끄기로 하면 `useExternalLink`의 추적 분기를 막고, `// okrbest:` 마커와
  분기 기록을 남긴다. 관련 테스트(`use_external_link.test.ts`, `feature_discovery.test.tsx`, About 테스트)도 고친다.

### 6. 푸시 프록시 주소와 공식 앱 링크

- `GenericNotificationServer`(`config.go`)가 `https://push-test.mattermost.com`이고, HPNS 주소(`push_notification.go`)도 Mattermost 것이다.
- 시스템 콘솔 푸시 설정(`push_settings.tsx`)의 iOS·Android 앱 링크는 Mattermost 공식 앱을 가리킨다. HPNS가 공식 앱에서만
  동작하기 때문에 036에서 일부러 남겼다.
- 할 일: `okrbest-push-proxy`를 운영할지, O'talk 모바일 앱이 어떤 푸시 서버를 쓰는지 정한 뒤 주소·도움말 문구·링크를 함께 바꾼다.
  이번 범위 밖으로 둔 근거는 036 spec "범위" 절에 있다.

### 7. About의 "커뮤니티에 참여하기"가 FAQ로 간다

About 창 문구는 "Join the O'talk community at okr.best/faq"(ko "O'talk 커뮤니티에 참여하기")인데 도착 페이지는 FAQ다.
커뮤니티 링크 대상은 2026-12-22 사용자 결정(okr.best/faq)이다.

- 할 일: 커뮤니티 페이지를 만들거나, 문구를 FAQ에 맞게 바꾼다(`about.teamEditionLearn`, en·ko·코드 기본 문구 함께).

### 8. 도움말 메뉴의 "사용자 가이드"와 "교육 자료"가 같은 페이지로 간다

교육 자료 원래 주소(`academy.okr.best`)는 DNS가 없어 036 규칙대로 사용자 가이드와 같은
`https://docs.okrbest.com/guides/use-mattermost.html`로 보냈다
(`webapp/channels/src/components/global_header/center_controls/user_guide_dropdown/user_guide_dropdown.tsx`).

- 할 일: 교육 자료 페이지를 마련하거나, 교육 자료 항목을 숨긴다.

## 문서 사이트

### 9. docs.okrbest.com이 예전 구조이고 Mattermost 이름을 쓴다

docs.okrbest.com은 `okrbest-docs`의 `master`(예전 구조, 390쪽)를 배포한다. 036은 이 사이트에 실제로 있는 페이지로만 연결했다.

- 페이지 제목·본문이 "Mattermost documentation", "Mattermost 데스크톱 앱 설치하기"처럼 Mattermost 이름을 쓴다.
- 예전 경로 일부는 docs.mattermost.com으로 넘기는 빈 페이지(`<title>Redirect</title>`)로 남아 있다. 200을 주지만 우리 문서가 아니다.
  `node i18n/scripts/check_links.mjs`가 이를 `stub`으로 잡는다.
- 맞는 페이지가 없어 근사 페이지로 보낸 링크:
  - 관리자 가이드 목차(`guides/administration-guide.html`)로: ABAC, 자동 번역, 사용자 속성, 관리 가이드 일반·클라우드 워크스페이스 관리(5개)
  - 문서 첫 화면으로: Intune MAM 설정, FIPS·STIG, docs 루트(3개)
  - 주제가 가까운 페이지로: `same-topic` 규칙 31개(`link-map.json`의 `rule` 값으로 찾는다)
- 할 일: okrbest-docs에서 브랜드 정리와 빠진 페이지 작성을 한다. 새 구조(`feat/ko`)를 배포하면 경로가 바뀌므로
  `specs/036-otalk-links-en-brand/tools/resolve_links.py` → `complete_map.py` → `apply_links.py`로 대응표를 다시 만든다.

### 10. 개발자 문서 링크는 Mattermost 것을 쓴다

슬래시 명령, 웹훅, OAuth, 플러그인, 봇 계정 등 개발자 문서 링크 15개(`mattermost.com/pl/*`)와 `docs.mattermost.com/developer/`는
036에서 upstream 주소로 남겼다(예외 이유 `upstream-service`).

- 할 일: `okrbest-developer-documentation`을 공개 사이트로 운영할지 정한다. 운영하면 대응표를 만들어 옮긴다.

## 코드와 검사 범위

### 11. 운영자가 보는 서버 문구는 검사하지 않는다

`check_rebrand.mjs`는 웹앱 코드, 카탈로그(ko·en), 메일 템플릿만 본다. 서버 Go 코드는 보지 않아 다음이 남았다.

| 위치 | 내용 |
|---|---|
| `server/cmd/mattermost/commands/root.go`, `server/cmd/mmctl/commands/root.go` | CLI 도움말 "Mattermost offers workplace messaging …", `https://docs.mattermost.com` |
| `server/cmd/mmctl/commands/channel.go` | Elasticsearch 색인 문서 링크(docs.mattermost.com) |
| `server/channels/web/handlers.go` | 요청 본문 크기 초과 오류 상세의 문서 링크 |
| `server/channels/app/server.go` | SiteURL 경고 로그의 문서 링크(`mattermost.com/pl/configure-site-url`) |
| `server/channels/app/bot.go`, `server/channels/app/platform/license.go` | 로그 문구의 mattermost.com 링크 |
| `server/channels/app/email/email.go` | 영업 문의·마켓플레이스 링크(의도적으로 남김, `kept`) |

- 할 일: 운영자 화면(CLI·로그)도 바꿀지 정한다. 바꾸면 `check_rebrand.mjs`에 서버 Go 코드 검사를 더한다(주석·테스트·저장소 테스트 픽스처 제외).
  036에서 헬스 점검 버전 규칙(`eol.go`) 링크가 빠졌던 것 같은 누락도 이 검사가 잡는다.
- 참고: 시스템 콘솔 라이선스 화면의 하드코딩 영문(`ee_license_modal.tsx`의 EE 라이선스 본문·Mattermost, Inc. 저작권,
  `enterprise_edition_left_panel.tsx`·`starter_left_panel.tsx`의 "When using Mattermost Enterprise Edition …")은 라이선스 법적 문구라 남겼다.
  4번 결정과 함께 다시 본다.

### 12. 영어·한국어 외 로캘

웹앱 카탈로그 21개 로캘 대부분에 Mattermost 표기가 남아 있다(예: en-AU 292키, nl 291키, de·pl·zh-CN 289키). 서버도 22개 파일이다.
업스트림 번역 갱신(Weblate) 커밋을 받는 파일이라 우리 값으로 바꾸면 sync 때마다 충돌한다.

- 할 일: 지원 언어를 정한다. 지원하지 않는 언어는 그대로 두고, 지원하는 언어는 ko처럼 예외 목록과 검사를 갖춘다.

### 13. e2e 스펙에 예전 영문 문구가 남았다

036이 바꾼 영문 문구를 그대로 기대하는 e2e 파일 13개가 있다. 이 저장소 게이트에는 e2e가 없어 돌리지 않았다.

- Cypress: `enterprise/extend_session/session_length_spec.ts`, `enterprise/guest_accounts/system_console_guest_access_ui_spec.ts`,
  `files_and_attachments/upload_files_not_cloud_spec.js`, `integrations/builtin_commands/common_commands_1_spec.js`,
  `integrations/slash_commands_spec.js`, `system_console/feature_discovery_cloud_spec.js`, `system_console/feature_discovery_not_cloud_spec.js`,
  `system_console/ui_and_api/customization_not_cloud_spec.js`, `support/common_login_commands.js`, `utils/email.js`
  (모두 `e2e-tests/cypress/tests/` 아래)
- Playwright: `docs/accessibility/index.md`, `specs/accessibility/channels/settings_dialog/notifications.spec.ts-snapshots-a11y/desktop-and-mobile-section.yml`,
  `specs/functional/system_console/mobile_security.spec.ts`(모두 `e2e-tests/playwright/` 아래)
- 할 일: e2e를 돌릴 때 새 문구로 고친다. 판정 근거는 [en-decisions.json](../specs/036-otalk-links-en-brand/en-decisions.json)에 있다.

### 14. 링크 실접속 검사를 정기적으로 돌린다

`node i18n/scripts/check_links.mjs`는 외부 사이트 상태에 따라 결과가 바뀌어 CI에 넣지 않았다. 지금은 upstream sync 마감 때만 돌린다.
okr.best나 docs.okrbest.com 페이지가 바뀌면 다음 sync 전까지 끊긴 링크를 모른다. 2026-12-22 기준 67개 모두 정상이다.

- 할 일: 주기 실행(예: 주 1회 스케줄 작업)을 붙이고 실패를 알림으로 받는다.

### 15. 화면 접근성 소소한 지적

036 화면 검토(web-design-guidelines)에서 나온 것 가운데 고치지 않은 것이다. 모두 036 이전부터 같은 패턴이다.

- `okr.best` 같은 브랜드·주소 글자에 `translate="no"`가 없다(브라우저 자동 번역이 글자를 바꿀 수 있다).
- `ExternalLink`가 새 창으로 열리는데 화면과 보조기기에 표시가 없다(About, 로그인 하단).

## 범위 밖

### 16. 다른 저장소는 감사하지 않았다

- 플러그인(`okrbest-plugin-*`)의 화면 문구·링크
- 데스크톱(`okrbest-desktop`)·모바일(`okrbest-mobile`) 앱. 데스크톱 딥링크 `mattermost://`는 `okrbest-desktop`이 등록한 프로토콜이라
  서버·웹앱에서 바꾸지 않는다
- 랜딩(`okrbest-home`)의 가격·요금제 이름(4번과 연결)

## 다시 적용할 때 쓰는 도구

| 도구 | 쓰임 |
|---|---|
| `node i18n/scripts/check_rebrand.mjs` | 제품명·mattermost.com 링크 검사(오프라인, `make -C server i18n-verify-all`에 포함) |
| `node i18n/scripts/check_links.mjs` | okr.best·docs.okrbest.com 링크 실접속(수동) |
| `specs/036-otalk-links-en-brand/tools/resolve_links.py`·`complete_map.py`·`apply_links.py` | 링크 대응표 생성과 적용 |
| `specs/036-otalk-links-en-brand/tools/en_finalize.py`·`apply_en.py` | 영문 제품명 판정과 적용(코드 기본 문구 포함) |
| [upstream-adapted-divergences.md](upstream/upstream-adapted-divergences.md) "리브랜딩 1차·2차" 절 | upstream과 다른 위치와 재적용 방법 |
