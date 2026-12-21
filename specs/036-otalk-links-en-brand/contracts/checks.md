# Contract: 브랜드·링크 검사

## 1. `i18n/scripts/check_rebrand.mjs` 확장 (오프라인, `make -C server i18n-verify-all`)

1차 계약(`specs/035-otalk-rebrand-assets/contracts/check-rebrand-cli.md`)에 다음을 더한다. 출력 형식·종료 코드는 같다.

| 대상 | 찾는 것 | 예외 |
|---|---|---|
| webapp en.json `defaultMessage`, server en.json `translation` | 단어 `Mattermost`(이모지 `:mattermost:` 제외), `OKR.BEST` | `webapp_en`·`server_en` 키 |
| webapp ko·server ko 값 | 1차 대상 + `mattermost.com` 주소 | 1차 키 + `links` 패턴 |
| webapp en·server en 값 | `mattermost.com` 주소 | `links` 패턴 |
| `webapp/channels/src/**/*.{ts,tsx}`(테스트·주석 제외) | `mattermost.com` 주소(하위 도메인 포함) | `links` 패턴 |
| `server/templates/*.html` | 1차와 같음(`Mattermost`, `mattermost.com`) | — |

출력 위치 표기: 카탈로그는 `webapp en  <키>`, 코드는 `webapp/channels/src/<경로>  <줄>`.

추가 실패 조건: `links` 패턴이 어디에서도 쓰이지 않으면 `낡은 예외 링크: <패턴>`.

**테스트**(`check_rebrand.test.mjs`에 더함, 먼저 실패 확인):

1. en 값의 `Mattermost` → 실패, 키 출력
2. `webapp_en` 예외 키의 `Mattermost` → 통과
3. 코드 파일 문자열의 `https://docs.mattermost.com/...` → 실패, 파일·줄 출력
4. 코드 파일 주석 안의 `mattermost.com` → 통과
5. `links` 패턴과 맞는 주소 → 통과
6. 쓰이지 않는 `links` 패턴 → 실패
7. ko 값의 `docs.mattermost.com` 링크 → 실패

## 2. 링크 실접속 검사 `i18n/scripts/check_links.mjs` (온라인, 수동)

```bash
node i18n/scripts/check_links.mjs            # 저장소 루트에서
```

| 항목 | 내용 |
|---|---|
| 입력 | 위 1의 대상 파일 + `server/public/model/config.go` |
| 모으는 주소 | `okr.best`, `*.okrbest.com`(okrbest.com 하위 도메인), `docs.okrbest.com` |
| 확인 | 주소마다 GET, 리다이렉트를 따라간 최종 응답 코드. `#` 뒤는 버린다. 동시 요청 8개, 요청당 15초. **docs.okrbest.com 페이지 제목이 `Redirect`이면 `stub`으로 실패 처리한다** — 예전 경로를 docs.mattermost.com으로 넘기는 빈 페이지라 200이어도 우리 문서가 아니다 |
| 출력 | 한 줄에 하나: `<코드> <주소>  (<처음 나온 파일:줄>)`, 마지막 줄 `링크 <n>개 중 정상 <m>개` |
| 종료 코드 | 200 아닌 것이 있으면 1 |

CI에는 넣지 않는다(외부 사이트 상태에 따라 흔들린다). quickstart와 업스트림 반영 뒤에 돌린다.

**테스트**(`check_links.test.mjs`): 네트워크 대신 주입한 조회 함수로 검증한다 — 200만 있으면 0, 404가 하나라도 있으면 1, 제목이 `Redirect`인 docs.okrbest.com 페이지는 실패, 주석 안 주소는 모으지 않는다, 같은 주소는 한 번만 조회한다.

## 3. 설정 기본값 이관 (Go)

`server/public/model/config_test.go`에 표 기반 테스트를 더한다(먼저 실패 확인).

| 입력 | 기대 |
|---|---|
| 값 없음 | 새 기본값 |
| 예전 업스트림 기본값과 같은 문자열 | 새 기본값 |
| 관리자 값(예: `https://example.com/tos`) | 그대로 |
| 빈 문자열(관리자가 비움) | 그대로 빈 문자열(링크 숨김 동작 유지) |

8개 설정 각각에 적용한다. 빈 문자열 유지는 업스트림 동작(링크를 숨기는 수단)을 지키기 위해서다.
