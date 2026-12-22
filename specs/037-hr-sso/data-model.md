# Data Model: 메신저 → 인사 자동 로그인 (okrbest 쪽)

이주(migration)는 없다. 기존 표 두 개와 설정 한 묶음을 쓴다.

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

## 연결 열쇠 (Systems 표)

| 열 | 값 |
|---|---|
| `Name` | `HRLink_<userId>` |
| `Value` | 인사가 준 `linkKey` 원문 |

전이: 없음 → 있음(`callback` 에서 ② 성공) · 있음 → 있음(다시 연결하면 덮어씀) · 있음 → 없음(`open` 에서 ③이 정확히
`401 unlinked`, 또는 사용자 영구 삭제). 그 밖의 실패는 그대로 둔다.
