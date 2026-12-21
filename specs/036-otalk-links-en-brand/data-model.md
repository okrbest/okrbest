# Data Model: O'talk 리브랜딩 2차

데이터베이스 스키마는 바꾸지 않는다. 다루는 데이터는 저장소에 커밋하는 대응표·예외 목록과 서버 설정 값이다.

## 1. 링크 대응표 (`specs/036-otalk-links-en-brand/link-map.json`)

구현 중 만들고 커밋하는 기록이다. 링크를 바꾼 근거와 실접속 결과를 남긴다. 실행 코드는 이 파일을 읽지 않는다.

```json
[
  {
    "from": "https://okr.best/pl/configure-site-url",
    "to": "https://docs.okrbest.com/configure/environment-configuration-settings.html#site-url",
    "class": "permalink",
    "rule": "redirect-inverse",
    "status": 200,
    "files": ["webapp/channels/src/utils/constants.tsx"]
  }
]
```

| 필드 | 규칙 |
|---|---|
| `from` | 코드·번역·템플릿에 있던 주소 그대로 |
| `to` | 새 주소. 유지하는 링크는 `from`과 같다 |
| `class` | `settings-default` · `user-link` · `admin-doc` · `permalink` · `i18n-link` · `kept` 중 하나 |
| `rule` | 대응 방법: `decided`(spec 확정 표) · `redirect-inverse`(research R2) · `same-basename` · `section-index` · `docs-root` · `revert-upstream`(라이선스·서비스로 되돌림) · `kept` |
| `status` | `to`의 실접속 응답 코드. 바꾼 링크는 200이어야 한다(FR-012) |
| `files` | 이 주소가 나오는 파일 |

**검증 규칙**: `class`가 `kept`가 아니면 `status`는 200이다. `kept`는 `rebrand-exceptions.json`의 `links` 패턴 중 하나와 맞아야 한다.

## 2. 예외 목록 확장 (`i18n/rebrand-exceptions.json`)

1차 구조(`webapp`, `server` — 키: 이유)에 두 절을 더한다.

```json
{
  "webapp": {"about.notice": "oss-notice", "...": "..."},
  "server": {"...": "..."},
  "webapp_en": {"about.enterpriseEditionLearn": "license-product"},
  "server_en": {"...": "..."},
  "links": {
    "https://mattermost.com/enterprise-edition-terms/": "license-agreement",
    "https://forum.mattermost.com/": "upstream-service",
    "https://*.push.mattermost.com": "upstream-service"
  }
}
```

| 절 | 키 | 값(이유) |
|---|---|---|
| `webapp`, `server` | ko 카탈로그 키 | 1차와 같다 |
| `webapp_en`, `server_en` | en 카탈로그 키 | 같은 다섯 이유(`oss-notice` · `license-product` · `license-agreement` · `upstream-service` · `license-vendor`) |
| `links` | 주소 접두사. `*`는 하위 도메인 한 단계 | 같은 다섯 이유 + `functional`(기능 식별자) |

**검증 규칙**: 이유는 허용 값 중 하나다. 카탈로그 키는 실제로 있고 브랜드 표기를 담고 있어야 한다(낡은 예외는 실패). `links` 패턴은 코드·번역·템플릿에 실제로 쓰여야 한다(쓰이지 않는 패턴은 실패).

## 3. 서버 설정 기본값과 이관

| 설정 | 예전 업스트림 기본값 | 새 기본값 |
|---|---|---|
| `SupportSettings.TermsOfServiceLink` | `https://mattermost.com/pl/terms-of-use/` | `https://okr.best/terms-of-service` |
| `SupportSettings.PrivacyPolicyLink` | `https://mattermost.com/pl/privacy-policy/` | `https://okr.best/privacy-policy` |
| `SupportSettings.AboutLink` | `https://mattermost.com/pl/about-mattermost` | `https://okr.best/` |
| `SupportSettings.HelpLink` | `https://mattermost.com/pl/help/` | `https://docs.okrbest.com` |
| `SupportSettings.ReportAProblemLink` | `https://mattermost.com/pl/report-a-bug` | `https://okr.best/contact` |
| `NativeAppSettings.AppDownloadLink` | `https://mattermost.com/pl/download-apps` | `https://okr.best/` |
| `NativeAppSettings.AndroidAppDownloadLink` | `https://mattermost.com/pl/android-app/` | `https://okr.best/` |
| `NativeAppSettings.IosAppDownloadLink` | `https://mattermost.com/pl/ios-app/` | `https://okr.best/` |

**상태 전이**: 설정을 읽을 때(`SetDefaults`) — 값이 없음 → 새 기본값 / 값이 예전 업스트림 기본값과 정확히 같음 → 새 기본값 / 그 밖의 값 → 그대로(관리자 값 존중).

## 4. 영문 문구 판정 기록

구현 중 `specs/036-otalk-links-en-brand/en-decisions.json`에 남긴다.

| 필드 | 내용 |
|---|---|
| `surface` | `webapp` · `server` |
| `key` | 카탈로그 키 |
| `decision` | `rebrand`(한국어가 O'talk) · `keep`(한국어 예외 키) · `manual-rebrand` · `manual-keep` |
| `before`, `after` | 영문 값 |
| `reason` | `manual-*`일 때 판단 근거 |
