# 운영 서버 링크 전환 절차

036 이미지를 배포한 운영 서버(team.okrbest.com 등)에서 이용약관·개인정보·소개·도움말·문제 보고·앱 다운로드
링크 8개가 O'talk 주소로 바뀌었는지 확인하고, 바뀌지 않은 서버를 고치는 절차다.

## 1. 새 이미지만 배포해도 링크가 바뀐다

서버는 기동할 때 설정을 읽고 `SetDefaults()`를 부른다. 036은 여기에 이관 단계를 더했다
(`server/public/model/config.go`의 `migrateUpstreamLink`).

| 저장된 값 | 기동 뒤 값 |
|---|---|
| 없음(nil) | O'talk 기본값 |
| upstream 기본값과 글자까지 같다 | O'talk 기본값 |
| 관리자가 넣은 다른 값 | 그대로 둔다 |
| 빈 문자열 | 그대로 둔다(관리자가 링크를 숨긴 상태) |

설정 저장소(`server/config/store.go`)는 기동 뒤 값이 읽은 값과 다르면 저장소에 다시 쓴다. 읽기 전용 설정이
아니면 이관 결과가 DB나 `config.json`에 남는다. 따라서 별도 작업 없이 새 이미지를 배포하면 된다.

이관 대상과 값:

| 설정 | upstream 기본값 | O'talk 기본값 |
|---|---|---|
| `SupportSettings.TermsOfServiceLink` | `https://mattermost.com/pl/terms-of-use/` | `https://okr.best/terms-of-service` |
| `SupportSettings.PrivacyPolicyLink` | `https://mattermost.com/pl/privacy-policy/` | `https://okr.best/privacy-policy` |
| `SupportSettings.AboutLink` | `https://mattermost.com/pl/about-mattermost` | `https://okr.best/` |
| `SupportSettings.HelpLink` | `https://mattermost.com/pl/help/` | `https://docs.okrbest.com` |
| `SupportSettings.ReportAProblemLink` | `https://mattermost.com/pl/report-a-bug` | `https://okr.best/contact` |
| `NativeAppSettings.AppDownloadLink` | `https://mattermost.com/pl/download-apps` | `https://okr.best/` |
| `NativeAppSettings.AndroidAppDownloadLink` | `https://mattermost.com/pl/android-app/` | `https://okr.best/` |
| `NativeAppSettings.IosAppDownloadLink` | `https://mattermost.com/pl/ios-app/` | `https://okr.best/` |

### 확인 명령

로그인 없이 확인한다. 8개 키가 모두 위 표의 O'talk 값이어야 한다.

```bash
curl -s 'https://team.okrbest.com/api/v4/config/client?format=old' \
  | jq '{TermsOfServiceLink, PrivacyPolicyLink, AboutLink, HelpLink, ReportAProblemLink,
         AppDownloadLink, AndroidAppDownloadLink, IosAppDownloadLink}'
```

저장된 값까지 보려면 시스템 관리자 계정으로 `mmctl`을 쓴다.

```bash
mmctl config get SupportSettings.TermsOfServiceLink
mmctl config get NativeAppSettings.AppDownloadLink
```

## 2. 값이 바뀌지 않은 서버를 고친다

확인 결과 `mattermost.com` 값이 남았다면 아래 원인 가운데 하나다.

### 2-1. 환경 변수가 값을 덮어쓴다

환경 변수는 저장된 값보다 우선한다. 이관은 저장된 값에만 적용되므로 환경 변수 값은 바뀌지 않는다.
2026-12-22 기준 `okrbest-deploy`에는 이 환경 변수가 없다. 서버에서 직접 확인한다.

```bash
docker exec <서버 컨테이너> env | grep -E 'MM_SUPPORTSETTINGS_|MM_NATIVEAPPSETTINGS_'
```

나온 변수를 배포 설정에서 지우거나 O'talk 값으로 바꾼 뒤 컨테이너를 다시 만든다.

| 환경 변수 | 대응 설정 |
|---|---|
| `MM_SUPPORTSETTINGS_TERMSOFSERVICELINK` | `SupportSettings.TermsOfServiceLink` |
| `MM_SUPPORTSETTINGS_PRIVACYPOLICYLINK` | `SupportSettings.PrivacyPolicyLink` |
| `MM_SUPPORTSETTINGS_ABOUTLINK` | `SupportSettings.AboutLink` |
| `MM_SUPPORTSETTINGS_HELPLINK` | `SupportSettings.HelpLink` |
| `MM_SUPPORTSETTINGS_REPORTAPROBLEMLINK` | `SupportSettings.ReportAProblemLink` |
| `MM_NATIVEAPPSETTINGS_APPDOWNLOADLINK` | `NativeAppSettings.AppDownloadLink` |
| `MM_NATIVEAPPSETTINGS_ANDROIDAPPDOWNLOADLINK` | `NativeAppSettings.AndroidAppDownloadLink` |
| `MM_NATIVEAPPSETTINGS_IOSAPPDOWNLOADLINK` | `NativeAppSettings.IosAppDownloadLink` |

### 2-2. 관리자가 예전에 다른 값을 넣었다

`https://mattermost.com/pl/terms-of-use`처럼 끝의 `/`가 빠졌거나 다른 경로를 넣은 값은 관리자 값으로
본다. 이관하지 않는다. `mmctl`로 직접 바꾼다.

```bash
mmctl config set SupportSettings.TermsOfServiceLink https://okr.best/terms-of-service
```

### 2-3. 설정이 읽기 전용이다

읽기 전용 설정(`MM_CONFIG`가 읽기 전용 파일을 가리키는 경우 등)에서는 메모리 값만 바뀌고 저장소는 그대로다.
화면에는 새 값이 나오지만 저장소 원본을 고쳐 두어야 다음 판 이관과 엇갈리지 않는다.

## 3. 시스템 콘솔에서 볼 화면

- **사이트 설정 > 커스터마이징**(Site Configuration > Customization): 이용약관·개인정보·소개·도움말·문제 보고
  링크와 앱 다운로드 링크 3개가 한 화면에 있다. 환경 변수가 덮어쓴 항목은 입력란이 잠기고 "이 설정은
  환경변수를 통해 설정되었습니다" 안내가 붙는다.
- 로그인 화면 하단과 **About** 창의 이용약관·개인정보 링크를 눌러 `okr.best` 페이지가 열리는지 본다.

## 4. 되돌리는 방법

이전 이미지로 되돌려도 저장된 링크는 O'talk 값으로 남는다. 이전 이미지는 O'talk 값을 관리자 값으로 보고
그대로 쓴다. upstream 링크가 다시 필요하면 `mmctl config set`으로 1절 표의 upstream 값을 넣는다.

```bash
mmctl config set SupportSettings.TermsOfServiceLink https://mattermost.com/pl/terms-of-use/
```

upstream 값을 넣은 채로 036 이미지를 다시 배포하면 다시 이관된다. 이관을 막으려면 upstream 값과 글자 하나라도
다른 값(예: 끝의 `/` 제거)을 넣는다.
