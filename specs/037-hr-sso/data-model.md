# Data Model: 메신저 → 인사 자동 로그인 (okrbest 쪽)

새 표 `HRLinks` 하나(이주 `000250_create_hrlinks`), 기존 `Tokens` 표, 설정 한 묶음을 쓴다.

## HRIntegrationSettings (설정)

| 필드 | 형 | 기본 | 권한 태그 | 검사 |
|---|---|---|---|---|
| `Enable` | `*bool` | `false` | `integrations_cors,manage_system_write` | — |
| `SiteURL` | `*string` | `""` | `integrations_cors,manage_system_write` | `Enable` 일 때만: 호스트 이름이 있음 · 원점만(경로 `/` 이하 · 쿼리 · 조각 · 사용자 정보 없음) · 포트를 적었으면 0~65535 · `https`, 또는 `http` 이고 호스트가 `localhost`·`127.0.0.1` |

## 서버 비밀 (환경값)

- 이름 `OKRBEST_HR_SHARED_SECRET`. 앞뒤 공백을 지운 값이 비면 없음.
- 저장하지 않는다. 인사 호출 머리 `X-Messenger-Secret` 로만 나간다.

## 준비 판정

`Ready = Enable && SiteURL != "" && 비밀 있음`. 클라이언트 설정 `HRIntegrationEnabled` 와 두 API 의 첫 검사가 같은 판정을 쓴다.

## state (Tokens 표)

| 열 | 값 |
|---|---|
| `Token` | 64자 소문자·숫자 무작위 |
| `Type` | `hr_state` |
| `Extra` | 만든 메신저 사용자 id |
| `CreateAt` | 만든 시각(ms) |

상태 전이: 만들어짐(`open`) → 소비됨(`callback`, `ConsumeOnce`). 소비 시 `Extra` 가 세션 사용자와 다르거나
`now - CreateAt > 10분` 이면 거절한다(행은 이미 지워졌다). 소비되지 않은 행은 48시간 정리 작업이 지운다.

## 연결 열쇠 (HRLinks 표)

| 열 | 형 | 값 |
|---|---|---|
| `UserId` | `varchar(26)` 기본 키 | 메신저 사용자 id. `users(id)` 외래 키, `ON DELETE CASCADE` |
| `LinkKey` | `varchar(1024)` | 인사가 준 `linkKey` 원문. JSON 으로 내보내지 않는다(`json:"-"`) |
| `CreateAt` | `bigint` | 이 행을 처음 저장한 시각(ms). 행이 있는 채로 다시 연결하면 남고, `401 unlinked` 로 지워진 뒤 연결하면 새로 찍힌다 |
| `UpdateAt` | `bigint` | 이 행에 저장을 요청한 시각(ms) 가운데 가장 늦은 값. 동시에 저장하면 늦게 끝난 쪽의 열쇠가 남는다 |

어느 인사 계정과 이어졌는지는 담지 않는다. 인사의 `authz.messenger_link` 만 안다.

전이: 없음 → 있음(`callback` 에서 ② 성공) · 있음 → 있음(다시 연결하면 덮어씀) · 있음 → 없음(`open` 에서 ③이 정확히
`401 unlinked`, 또는 사용자 행 삭제). 그 밖의 실패는 그대로 둔다. `401 unlinked` 때는 보낸 열쇠와 같은 행만
`DELETE … WHERE UserId = ? AND LinkKey = ?` 한 문장으로 지운다.

**처음 구현에서 바뀐 것(2026-12-31)**: 처음에는 `Systems` 표에 `HRLink_<userId>` 로 두었다. 그때 연결한 행은 옮기지
않는다. 운영에 나가기 전이라 개발 서버의 행만 지우고 다시 연결한다(quickstart.md Q5).
