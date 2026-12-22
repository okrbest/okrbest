# 계약: okrbest HR 연동 API

두 서버 사이의 약속(②③ 요청 · 응답)은 구현 계획 2절이 정본이다. 여기는 okrbest 가 브라우저에 여는 두 경로와,
okrbest 가 인사에 보내는 요청의 모양만 적는다.

## POST /api/v4/hr/open

- 인증: 메신저 세션(`APISessionRequired`). 쿠키 세션이면 CSRF 머리가 필요하다(기존 규칙).
- 몸: 없음.
- 연동 미비: `501`.
- 열쇠 있음 → 인사 ③ 호출:
  - `200 {ticket}` → `200 {"url": "<SiteURL>/org/login/messenger/enter#t=<ticket>"}`
  - `401 {"error":"unlinked"}` → 열쇠 삭제, 새 `state` → `200 {"url": "<SiteURL>/org/login?mstate=<state>"}`
  - 그 밖(`403` · `404` · 다른 `401` · `5xx` · 3xx · 5초 초과 · 연결 실패 · 몸 불량) → `502`, 열쇠 유지
- 열쇠 없음 → 새 `state` → `200 {"url": "<SiteURL>/org/login?mstate=<state>"}`
- 감사: `openHR`(성공 시 `mode: ticket|login`).

## GET /api/v4/hr/callback?code=…&state=…

- 인증: 메신저 세션. GET 이라 CSRF 검사를 받지 않는다.
- 연동 미비: `501`. `code`·`state` 없음: `400`.
- `state` 소비 실패 · 남의 것 · 10분 초과 → `400`, 인사를 부르지 않는다.
- 인사 ② `{code, state, messengerUserId}` 호출:
  - `200 {linkKey}` → 열쇠 저장, `302 Location: <SiteURL>/org`
  - 그 밖 → `502`, 있던 열쇠 유지
- 감사: `linkHR`.

## okrbest → 인사

| | 경로 | 머리 | 몸 |
|---|---|---|---|
| ② | `POST <SiteURL>/org/login/messenger/link` | `X-Messenger-Secret`, `Content-Type: application/json` | `{"code","state","messengerUserId"}` |
| ③ | `POST <SiteURL>/org/login/messenger/ticket` | 같음 | `{"linkKey"}` |

리디렉션을 따르지 않고 요청마다 5초 제한.

## 클라이언트 설정

- `HRIntegrationEnabled`: `"true"` | `"false"` — 로그인한 사용자용 설정(`GenerateClientConfig`)에만.
