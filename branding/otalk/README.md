# O'talk 브랜드 원본

웹앱·알림 메일이 쓰는 O'talk 로고와 파비콘의 원본이다. 여기 있는 SVG를 고친 뒤
`build.mjs`를 실행하면 `webapp/channels/src/images/`의 파일이 다시 만들어진다.
파일 이름과 경로는 업스트림(Mattermost) 그대로 두고 내용만 바꾼다. 근거와 결정
과정은 [specs/035-otalk-rebrand-assets](../../specs/035-otalk-rebrand-assets/)에 있다.

## 원본

| 파일 | 내용 |
|---|---|
| `icon.svg` | 투명 배경 위 파란 과녁. 파비콘, 시스템 메시지 아바타, 로딩 화면 |
| `app-icon.svg` | 파란 라운드 사각형 위 흰 과녁. 홈 화면 아이콘(모바일 앱 아이콘과 같은 판) |
| `wordmark.svg` | 가로형 로고. 과녁이 `O` 자리에 들어간 `◎'talk` |
| `wordmark-white.svg` | 어두운 배경용. 아이콘과 글자 모두 흰색 |

과녁의 기준은 okrbest-mobile의 `assets/base/images/logo.png`(667×667)와
`icon.png`(152×152)다. 벡터 원본이 없어 측정값으로 다시 그렸다. 바깥 반지름을
1로 볼 때 링 안쪽 반지름 0.66, 가운데 점 0.347이다.

글자는 Metropolis Black(`webapp/channels/src/fonts/Metropolis-Black.woff`)의
윤곽선이다. SVG에 `<text>` 요소가 없으므로 글꼴이 없는 환경에서도 같게 그려진다.

## 확정 이력

2026-12-21 사용자가 시안 네 벌(나란히 놓기 A / 과녁이 O 자리 B × Metropolis SemiBold·Black) 가운데
**B · Black**을, 어두운 배경판은 **전부 흰색**을 골랐다. 워드마크 비율은 4.086(427.51 × 104.62)이다.
메일에서는 90×22로 보인다. 결정 기록은 `specs/035-otalk-rebrand-assets/tasks.md`의 T008에 있다.

## 색

| 이름 | 값 | 쓰는 곳 |
|---|---|---|
| O'talk Blue | `#0866FF` | 과녁. 모바일 앱과 같은 값 |
| OKRBEST Navy | `#333D9D` | 워드마크 글자, 파비콘 읽지 않음 점. 회사 워드마크와 같은 값 |
| Paper | `#FFFFFF` | 어두운 배경판, 앱 아이콘 안쪽 도형 |
| Mention Red | `#D24B4E` | 파비콘 멘션 점 |
| Gray | `#8D8D8D` | `logo_email_gray.png` 단색판 |

## 다시 만들기

```bash
cd webapp && npm ci            # sharp가 필요하다
cd .. && node branding/otalk/build.mjs
node branding/otalk/build.mjs --only=email      # email | web | favicon
```

같은 원본이면 몇 번을 돌려도 같은 바이트가 나온다. 확인하려면 `--out=<임시 디렉터리>`로
두 번 돌려 `diff -r`로 비교한다.

만드는 파일(33개):

- 메일: `logo_email_dark.png`, `logo_email_blue.png`(높이 44), `logo_email_gray.png`(22), `logo-email.png`(48)
- 웹: `logo.png`(91), `logoWhite.png`(36), `logo.svg`
- 파비콘: `favicon/favicon-{default,mentions,unread}-{16,24,32,64,96}`, `favicon/favicon-{16,32,96}`,
  `favicon/apple-touch-icon-{57,60,72,76,120,144,152}`(정사각), `favicon/android-chrome-192x192`(라운드)

워드마크 비율을 바꾸면 메일 표시 크기(`server/templates/partials/style.mjml`의
`logo` 클래스)와 코드 안의 SVG(`logo_dark_blue_svg.tsx`)도 함께 고친다.
