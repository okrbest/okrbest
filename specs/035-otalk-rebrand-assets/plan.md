# Implementation Plan: O'talk 리브랜딩 1차 — 브랜드 자산과 사용자 노출 제품명

**Branch**: `035-otalk-rebrand-assets` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)

**Input**: `specs/035-otalk-rebrand-assets/spec.md`

## Summary

웹앱·서버·알림 메일에 남은 Mattermost 로고와 이름, 화면마다 달랐던 `OKR.BEST` 표기를 O'talk 브랜드로 통일한다. 방법은 다섯 묶음이다.

1. okrbest-mobile 앱 아이콘을 측정해 벡터로 다시 그린다. 여기에 Metropolis 글자를 윤곽선으로 붙여 가로형 워드마크 시안 두 개를 만든다. 사용자가 고른 시안을 `branding/otalk/`에 원본으로 두고, 생성 스크립트로 기존 파일 이름 그대로 로고·파비콘을 교체한다.
2. 메일 로고 비율에 맞춰 mjml 스타일을 고치고 템플릿을 다시 컴파일한다. 메일 푸터와 데스크톱 앱 미지원 페이지의 저작권을 OKR Best Inc로 바꾼다.
3. 사이트 이름 기본값을 O'talk으로 바꾸고, 서버가 찾는 `root.html` 제목(`O&#39;talk`)과 Go 테스트로 묶는다. 웹앱의 `'Mattermost'` 대체값, 로그인 헤더, PWA 매니페스트, 로딩 화면 과녁을 바꾼다.
4. ko 문구의 제품명 386건을 조사 대응표가 있는 스크립트로 바꾸고, 예외 17키를 목록으로 남긴다.
5. `check_rebrand.mjs` 검사와 번역 용어집, 헌법·sync 스킬의 표기 규칙을 고쳐 다음 업스트림 반영에서 되돌아가지 않게 한다.

## Technical Context

**Language/Version**: Go 1.26.2(server), TypeScript 7.0 + React(webapp), Node 24.11.1(스크립트), mjml 4.9.0(메일 템플릿 컴파일)

**Primary Dependencies**: `sharp` 0.35.5(webapp 기존 의존성, SVG→PNG), `opentype.js`(스크래치에서 글자 윤곽선 추출에만 사용, 저장소에 들이지 않음), Metropolis 글꼴(webapp 번들 기존 자산)

**Storage**: 해당 없음. 저장소 파일(이미지·JSON·HTML)만 바꾼다

**Testing**: Go `go test`(server/channels/web, server/public/model), Jest + RTL(webapp 헤더·About·로고 컴포넌트), `node --test`(i18n/scripts), 실제 브라우저 캡처와 Inbucket 메일 확인(quickstart)

**Target Platform**: 웹 브라우저(데스크톱·모바일 웹), 메일 클라이언트(Gmail·Outlook 등)

**Project Type**: 웹 애플리케이션 모노레포(`server/` + `webapp/`)

**Performance Goals**: 해당 없음. 파비콘·로고 파일 크기는 지금 파일과 같은 수준(각 수 KB)을 넘지 않는다

**Constraints**: 파일 이름 유지(FR-017), 소스 저작권 헤더·NOTICE 유지(원칙 IV), CI 워크플로 파일 수정 없음, 업스트림 충돌 면 최소화

**Scale/Scope**: 이미지 33개, 코드 파일 약 20개, mjml 템플릿 재컴파일, ko 문구 약 400건(webapp 301 + server 95 + Mattermost 15키), 규칙 문서 6곳

## Constitution Check

*GATE: Phase 0 전에 통과, Phase 1 설계 뒤 재확인.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 패키지별 품질 게이트 | 통과 예정 | 구현 전에 webapp(`npm run check`·`check-types`·`test`), server(`make check-style`, 접촉 패키지 테스트), `make i18n-verify-all` 기준선을 저장하고 마감 때 실패 목록 diff를 낸다(quickstart 6절) |
| II. webapp은 npm 전용 | 해당 없음 | 의존성을 추가하지 않는다. `opentype.js`는 스크래치 디렉터리에서만 쓴다 |
| III. 실패를 본 테스트만 인정 | 통과 예정 | 동작이 바뀌는 지점마다 먼저 실패하는 테스트를 쓴다: `root.html` 제목·기본값 결합(Go), 기본값이 O'talk(Go), 로그인 헤더가 기본 사이트 이름에서 워드마크를 그림(Jest), `check_rebrand` 7경우(node). 이미지 교체 자체는 동작 변경이 아니므로 캡처로 검증한다 |
| IV. 라이선스·리브랜드 충실성 | 통과 | 소스 `Copyright (c) … Mattermost, Inc.` 헤더, `NOTICE.txt`, About의 OSS 출처·라이선스 고지는 건드리지 않는다. `check_rebrand`가 HTML 주석을 건너뛰어 템플릿 저작권 주석도 지킨다. 원칙 IV 본문의 리브랜드 이름만 O'talk으로 고치는 PATCH 개정(1.5.1→1.5.2)을 같은 PR에 넣는다 |
| V. i18n 동기화 | 통과 (설명 필요) | 새 문자열을 더하지 않는다. 이미 있는 키의 ko 번역만 바꾼다. 예외로 `about.copyright`는 en.json과 코드 기본 문구를 함께 바꾼다. 메일 푸터 `api.templates.email_footer_v2`는 22개 언어를 함께 바꾼다. 나머지 en 문구(`OKR.BEST` 82건)는 spec 가정대로 후속 spec에서 en·코드를 함께 바꾼다 |
| VI. 집중 브랜치 + PR | 통과 | `035-otalk-rebrand-assets` 브랜치, Conventional Commits, rebase merge. CI 워크플로 파일과 DB 마이그레이션은 건드리지 않는다 |
| VII. Spec 주도 | 통과 | specify → plan 진행 중. 워드마크 시안 확정은 구현 과제 안의 사용자 확인 단계로 둔다 |
| VIII. 명세 언어 | 통과 | 산출물 전부 한국어 |

**Phase 1 뒤 재확인**: 설계(data-model, contracts)가 새 의존성·새 CI 단계·스키마 변경을 들이지 않으므로 판정이 바뀌지 않는다. 위반 없음 → Complexity Tracking 비움.

## UI 설계 근거

- 디자인 스킬 상태: `check-design-skills.sh` 결과 "조치할 것 없음", 스킬 목록에 `frontend-design`·`web-design-guidelines`·`ui-ux-pro-max` 세 개가 있다(2026-12-21).
- `frontend-design`을 읽고 워드마크 방향을 정했다. 색 토큰·글꼴·시안 A/B·기본값 점검 결과는 [research.md R11](research.md#r11-설계-근거--워드마크-디자인-방향-frontend-design-적용)에 있다.
- `ui-ux-pro-max` 검색은 실행하지 않았다. 새 화면을 설계하지 않고 기존 자리의 자산만 바꾸므로 새 UX 근거가 필요 없다.
- 구현 뒤 `web-design-guidelines`로 바꾼 파일(로그인 헤더, About, 로고 컴포넌트, 로딩 화면)과 관련 공통 컴포넌트를 검토한다. 대체 텍스트·`aria-label`·다크 테마 대비를 본다. 결과와 미검증 항목은 `tasks.md`에 적는다.
- 기존 토큰 확인: `webapp/channels/src/sass/okrbest/_tokens.scss`와 `specs/019-slack-layout-tokens/usage-guide.md`는 레이아웃·색 토큰을 정한다. 로고 색은 이 토큰을 쓰지 않는 독립 자산이라 충돌이 없다. 로그인 헤더 크기는 기존 `header.scss` 규칙을 그대로 쓴다.

## Project Structure

### Documentation (this feature)

```text
specs/035-otalk-rebrand-assets/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── brand-assets.md
│   └── check-rebrand-cli.md
├── checklists/requirements.md
└── tasks.md              # /speckit-tasks가 만든다
```

### Source Code (repository root)

```text
branding/otalk/                          # 신규: 브랜드 원본과 생성 스크립트
├── icon.svg
├── app-icon.svg
├── wordmark.svg
├── wordmark-white.svg
├── build.mjs
└── README.md

webapp/channels/
├── webpack.config.js                    # PWA name·short_name·description
└── src/
    ├── root.html                        # <title>O&#39;talk</title>, application-name
    ├── images/                          # logo*.png·svg, logo_email_*.png, favicon/ 26개 (내용만 교체)
    ├── i18n/ko.json, en.json            # ko 제품명 치환, en은 about.copyright만
    └── components/
        ├── header_footer_route/header.tsx           # 기본 사이트 이름에서 워드마크, 에디션 배지 제거
        ├── common/svg_images_components/logo_dark_blue_svg.tsx
        ├── common/site_name_and_description.tsx
        ├── widgets/icons/mattermost_logo.tsx
        ├── about_build_modal/                       # 대체값, about.copyright 기본 문구
        ├── initial_loading_screen/initial_loading_screen_template.html
        └── … 'Mattermost' 대체값이 있는 나머지 파일 (research R6)

server/
├── public/model/config.go               # TeamSettingsDefaultSiteName
├── channels/web/                        # root.html 제목 결합 테스트 신규
├── templates/
│   ├── partials/style.mjml              # logo 표시 크기
│   ├── *.html                           # mjml 재컴파일 결과
│   └── unsupported_desktop_app.html     # 저작권 OKR Best Inc
└── i18n/*.json                          # ko 제품명 치환, email_footer_v2 22개 언어

i18n/
├── glossary/ko.json, glossary/README.md # Mattermost → O'talk
├── rebrand-exceptions.json              # 신규
└── scripts/
    ├── check_glossary.mjs (+ test)      # REBRANDED_TARGETS
    ├── check_rebrand.mjs                # 신규
    └── check_rebrand.test.mjs           # 신규

server/Makefile                          # i18n-verify-all에 check_rebrand 한 줄
.specify/memory/constitution.md          # 원칙 IV 리브랜드 이름, 1.5.2
.claude|.cursor|.agents/skills/speckit-sync/SKILL.md
SPEC_KIT_GUIDE.md, REBRAND.md, spec-docs/rebrand.md
spec-docs/upstream/upstream-adapted-divergences.md
```

**Structure Decision**: 기존 모노레포 구조를 유지한다. 새 최상위 디렉터리는 `branding/` 하나다. 브랜드 원본은 웹앱 번들(`webapp/channels/src/images/`)에 넣지 않는다. 번들 대상이 아닌 원본을 이미지 폴더에 두면 업스트림 반영 때 오해를 부르기 때문이다. `spec-docs/`는 문서 자리라 실행 스크립트를 두지 않는다.

## 구현 순서와 사용자 확인 지점

| 단계 | 내용 | 사용자 확인 |
|---|---|---|
| 0 | 품질 게이트 기준선 저장 | — |
| 1 | 아이콘 SVG, 워드마크 시안 A·B(SemiBold·Black) 렌더링: 메일 실제 크기, 로그인 헤더 크기, 다크 배경 | **시안 확정 (FR-002)** — 확정 전에는 2 이후 자산 교체를 하지 않는다 |
| 2 | `branding/otalk/` 원본·생성 스크립트, 자산 교체, 메일 mjml 재컴파일 | — |
| 3 | 기본값·`root.html`·대체값·헤더·PWA·로딩 화면 (테스트 먼저) | — |
| 4 | ko 문구 치환 + 예외 목록 + diff 전수 검토 | — |
| 5 | `check_rebrand` (테스트 먼저), 용어집, 규칙 문서, 헌법 PATCH, 분기 기록 | — |
| 6 | quickstart 실주행, `web-design-guidelines` 검토, 게이트 diff | — |

## Complexity Tracking

위반 없음.
