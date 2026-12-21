# Data Model: O'talk 리브랜딩 1차

이 기능은 데이터베이스 스키마를 바꾸지 않는다. 여기서 "데이터"는 저장소에 커밋하는 브랜드 자산 파일과 검사 규칙 파일이다. 파일별 크기·형식은 [contracts/brand-assets.md](contracts/brand-assets.md)에 있다.

## 1. 브랜드 원본 (`branding/otalk/`)

벡터 원본 하나에서 모든 래스터 이미지를 만든다. 원본을 고치면 생성 스크립트를 다시 실행한다.

| 원본 | 내용 | 파생 |
|---|---|---|
| `icon.svg` | 투명 배경 위 파란 과녁(링+점). 정사각형 | 파비콘(기본·멘션·읽지 않음), 시스템 메시지 아바타, 로딩 화면 과녁 |
| `app-icon.svg` | 파란 라운드 사각형 위 흰 과녁. 모바일 앱 아이콘과 같은 판 | 홈 화면 아이콘(apple-touch·android-chrome) |
| `wordmark.svg` | 밝은 배경용 가로형 로고(아이콘 + 글자, 글자는 윤곽선) | 메일 로고, 로그인 헤더, 웹앱 로고 PNG |
| `wordmark-white.svg` | 어두운 배경용 흰색 로고 | `logoWhite.png` |
| `build.mjs` | 원본 → 크기별 PNG 생성 스크립트 | 위 파생 파일 전부 |
| `README.md` | 색 토큰, 글꼴, 재생성 명령, 기준 원본(okrbest-mobile) 출처 | — |

**검증 규칙**
- 원본 SVG에는 `<text>` 요소가 없다. 글자는 모두 `<path>`다(글꼴 없는 환경에서도 같게 그려져야 한다).
- 색은 research R11의 토큰 네 개만 쓴다.
- `build.mjs`를 두 번 연속 실행해도 결과 파일의 바이트가 같다(재현성).

**상태 전이**: 시안(스크래치 디렉터리) → 사용자 확정(FR-002) → `branding/otalk/`에 커밋 → 파생 파일 생성·교체. 확정 전에는 파생 파일을 교체하지 않는다.

## 2. 파생 자산 (기존 파일 이름 유지)

FR-017에 따라 파일 이름과 경로를 바꾸지 않는다. 내용만 교체한다.

| 무리 | 파일 | 원본 |
|---|---|---|
| 웹앱 로고 | `webapp/channels/src/images/logo.png`, `logoWhite.png`, `logo-email.png`, `logo.svg` | `wordmark*.svg` |
| 메일 로고 | `webapp/channels/src/images/logo_email_dark.png`, `logo_email_blue.png`, `logo_email_gray.png` | `wordmark.svg` (gray는 회색 단색판) |
| 파비콘 | `webapp/channels/src/images/favicon/` 26개 | `icon.svg`, `app-icon.svg` |
| 코드 내 SVG | `components/common/svg_images_components/logo_dark_blue_svg.tsx`, `components/widgets/icons/mattermost_logo.tsx`, 로딩 화면 템플릿의 나침반 그룹 | `wordmark.svg`, `icon.svg`의 path |

## 3. 브랜드 예외 목록 (`i18n/rebrand-exceptions.json`)

검사(FR-015)가 위반으로 보지 않는 문구 키와 그 이유.

```json
{
  "webapp": {
    "<i18n key>": "<남기는 이유: oss-notice | license-product | license-agreement | upstream-service | license-vendor>"
  },
  "server": {
    "<i18n id>": "<이유>"
  }
}
```

**검증 규칙**
- 이유 값은 위 다섯 가지 중 하나다.
- 목록에 있는 키가 실제 ko 파일에 없으면 검사가 실패한다(낡은 예외가 쌓이지 않게).
- 첫 목록은 research R8의 "그대로 둠" 17키다.

## 4. 검사 결과 (`check_rebrand.mjs` 출력)

| 필드 | 내용 |
|---|---|
| 위치 | `webapp ko`, `server ko`, `server/templates/<파일>` |
| 키 | i18n 키 또는 템플릿 행 번호 |
| 발견 | 걸린 표기(`Mattermost`, `매터모스트`, `OKR.BEST`) |
| 문맥 | 문구 앞 100자 |

위반 0건이면 종료 코드 0, 1건 이상이면 목록을 출력하고 종료 코드 1이다.

## 5. 업스트림 분기 기록 항목

`spec-docs/upstream/upstream-adapted-divergences.md`에 절 하나를 더한다.

| 필드 | 내용 |
|---|---|
| 바꾼 업스트림 파일 | 자산·코드·템플릿·문구 파일 목록 |
| 재적용 방법 | 자산은 `node branding/otalk/build.mjs`, 문구는 `node i18n/scripts/check_rebrand.mjs`로 위반을 찾아 고친다, 템플릿은 mjml 재컴파일 |
| 충돌 예상 지점 | 업스트림이 로고 파일·로딩 화면 템플릿·대체값 줄을 바꾸는 커밋 |
