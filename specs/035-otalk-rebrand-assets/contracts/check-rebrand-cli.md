# Contract: 브랜드 잔존 검사 (`i18n/scripts/check_rebrand.mjs`)

## 실행

```bash
node i18n/scripts/check_rebrand.mjs        # 저장소 루트에서
make -C server i18n-verify-all             # 다른 i18n 검사와 함께
```

인자는 받지 않는다. `check_glossary.mjs`처럼 저장소 작업 트리를 읽는다.

## 입력

| 대상 | 찾는 표기 |
|---|---|
| `webapp/channels/src/i18n/ko.json`의 모든 값 | `Mattermost`, `매터모스트`, `OKR.BEST` |
| `server/i18n/ko.json`의 모든 `translation` (복수형 객체 포함) | `Mattermost`, `매터모스트`, `OKR.BEST` |
| `server/templates/*.html` | `Mattermost` |
| `i18n/rebrand-exceptions.json` | 예외 키와 이유 ([data-model.md](../data-model.md) 3절) |

전처리: 이모지 코드 `:mattermost:`를 지운 뒤 찾는다. 소문자 도메인(`okr.best`, `mattermost.com`)은 대소문자를 구분해 찾으므로 걸리지 않는다.

`server/templates/*.html`에서 `Copyright (c) … Mattermost, Inc.` 형태의 소스 저작권 주석이 있으면 걸리지 않게 HTML 주석은 건너뛴다(헌법 원칙 IV).

## 출력과 종료 코드

| 경우 | 표준 출력 | 종료 코드 |
|---|---|---|
| 위반 0건 | `check-rebrand: OK (<검사한 문구 수>개 문구, 예외 <n>개)` | 0 |
| 위반 1건 이상 | 한 줄에 하나씩 `<위치>  <키>: <발견 표기> — <문맥 앞 100자>`, 마지막에 `브랜드 표기 위반 <n>건` | 1 |
| 예외 목록의 키가 ko 파일에 없음 | `낡은 예외: <위치> <키>` | 1 |
| 예외 이유가 허용 값이 아님 | `예외 이유가 잘못됨: <키> "<값>"` | 1 |

## 테스트 (`i18n/scripts/check_rebrand.test.mjs`)

`node --test`로 실행되며 `i18n-verify-all`에 이미 걸려 있다. 기존 `lib/fixture.mjs`의 임시 저장소 방식을 쓴다. 다음 경우를 각각 검증한다.

1. 위반이 없는 카탈로그 → 종료 코드 0
2. webapp ko 값에 `Mattermost` → 1, 키가 출력에 나온다
3. server ko 복수형 객체 안의 `OKR.BEST` → 1
4. 예외 목록에 있는 키의 `Mattermost` → 0
5. `:mattermost:` 이모지 코드만 있는 값 → 0
6. 템플릿 HTML 본문의 `Mattermost` → 1, HTML 주석 안의 것 → 0
7. 낡은 예외 키 → 1
