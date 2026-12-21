# Contract: 브랜드 자산 파일

웹앱·서버·메일이 이 파일들을 경로로 참조한다. 아래 계약을 지키면 참조하는 코드를 고치지 않아도 된다. 파일 이름·경로는 바꾸지 않는다(FR-017).

`R` = 워드마크 가로세로 비율(가로 ÷ 세로). 시안 확정(FR-002) 때 정해진다.

## 워드마크

| 파일 (`webapp/channels/src/images/`) | 현재 | 새 크기 | 배경 | 원본 |
|---|---|---|---|---|
| `logo_email_dark.png` | 264×44 | 높이 44, 가로 44·R | 투명 | `wordmark.svg` |
| `logo_email_blue.png` | 264×44 | 높이 44, 가로 44·R | 투명 | `wordmark.svg` |
| `logo_email_gray.png` | 132×22 | 높이 22, 가로 22·R | 투명 | `wordmark.svg` 회색 단색판(`#8D8D8D` 계열) |
| `logo-email.png` | 288×48 | 높이 48, 가로 48·R | 투명 | `wordmark.svg` |
| `logo.png` | 465×91 | 높이 91, 가로 91·R | 투명 | `wordmark.svg` |
| `logoWhite.png` | 219×36 | 높이 36, 가로 36·R | 투명 | `wordmark-white.svg` |
| `logo.svg` | viewBox 1001×165 | viewBox = 원본 그대로 | 투명 | `wordmark.svg` |

높이는 지금 값을 유지하고 가로만 비율에 따른다. 레이아웃은 대개 높이로 로고 자리를 잡기 때문이다. 가로를 고정으로 쓰는 소비처는 구현 때 화면 캡처로 확인한다.

**메일 표시 상자**: `server/templates/partials/style.mjml`의 `<mj-class name="logo">`를 `height="22px"`, `width="(22·R)px"`로 고친다. 파일(44px 높이)은 표시 크기의 2배라 고해상도 화면에서 선명하다.

**코드 내 SVG**

| 파일 | 계약 |
|---|---|
| `components/common/svg_images_components/logo_dark_blue_svg.tsx` | 기본 `width`·`height` prop을 새 비율로 바꾼다(높이 30 유지). prop 이름과 export는 그대로 둔다 |
| `components/widgets/icons/mattermost_logo.tsx` | `viewBox`를 `icon.svg`의 것으로 바꾸고 path를 교체한다. `style` prop으로 색을 덮어쓰는 기존 방식(fill)은 유지한다. export 이름 `MattermostLogo`는 그대로 둔다 |

## 아이콘

| 파일 (`webapp/channels/src/images/favicon/`) | 크기 | 내용 |
|---|---|---|
| `favicon-default-{16,24,32,64,96}x*.png` | 각 크기 | `icon.svg`, 투명 배경 |
| `favicon-mentions-{16,24,32,64,96}x*.png` | 각 크기 | 기본 + 오른쪽 아래 Mention Red 점(흰 테두리) |
| `favicon-unread-{16,24,32,64,96}x*.png` | 각 크기 | 기본 + 오른쪽 아래 OKRBEST Navy 점(흰 테두리) |
| `favicon-{16,32,96}x*.png` | 각 크기 | 기본과 같은 그림(PWA 매니페스트용) |
| `apple-touch-icon-{57,60,72,76,120,144,152}x*.png` | 각 크기 | `app-icon.svg`, 모서리 반지름 없는 정사각 판(iOS가 둥글린다) |
| `android-chrome-192x192.png` | 192×192 | `app-icon.svg`, 라운드 사각형(모서리 0.22×변) |

점의 지름과 위치는 업스트림 파비콘과 같게 한다(64px 기준 지름 약 24px, 오른쪽 아래).

## 텍스트로 된 브랜드 자리

| 위치 | 계약 |
|---|---|
| `webapp/channels/src/root.html` `<title>` | `O&#39;talk` — `html.EscapeString(model.TeamSettingsDefaultSiteName)`과 같아야 한다(research R5) |
| `root.html` `application-name` | `O'talk` |
| `webapp/channels/webpack.config.js` PWA `name`·`short_name` | `O'talk` |
| PWA `description` | `OKRBEST O'talk` 정식 명칭을 쓴 한 문장 |
| `server/public/model/config.go` `TeamSettingsDefaultSiteName` | `"O'talk"` |
