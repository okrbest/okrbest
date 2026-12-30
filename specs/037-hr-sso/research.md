# Research: 메신저 → 인사 자동 로그인 (okrbest 쪽)

설계와 계획이 확정돼 미해결 항목은 없다. 아래는 계획 4절이 가리킨 코드를 직접 확인한 결과와, 계획이 남긴
세부를 정한 내용이다.

## R1. 설정 권한 태그

- **Decision**: `HRIntegrationSettings` 의 두 필드에 `access:"integrations_cors,manage_system_write"`.
- **Rationale**: `server/channels/api4/config.go:714` 가 `manage_system_write` 태그 필드의 쓰기를
  `PermissionManageSystem`(시스템 관리자)만 허용한다. `integrations_cors` 는 기존 리소스라 읽기 권한을 그대로 쓴다.
- **Alternatives**: 새 리소스 열쇠 — 계획이 「새 권한은 만들지 않는다」고 정했다.

## R2. 서버 비밀 읽기

- **Decision**: `os.Getenv("OKRBEST_HR_SHARED_SECRET")` 를 부를 때마다 읽는다. 앞뒤 공백을 지운 빈 값은 없음으로 본다.
  이름과 판정은 `server/public/model/hr_integration.go` 한 곳에 둔다.
- **Rationale**: `server/config/environment.go:21` 이 `MM` 으로 시작하는 환경값을 설정 덮어쓰기로 가져간다.
  `OKRBEST_` 접두어는 그 경로를 타지 않아 설정 파일 · 설정 이력에 남지 않는다.
- **Alternatives**: 설정 필드 — 설계가 금지했다.

## R3. `state` 저장과 기한

- **Decision**: `model.NewToken("hr_state", userId)`. 꺼낼 때 `Token().ConsumeOnce("hr_state", state)`
  (`sqlstore/tokens_store.go:81`, `DELETE … RETURNING`)로 종류와 한 번 쓰기를 함께 보고, 돌려받은 행의
  `Extra == 세션 사용자` 와 `CreateAt` 이 10분 안인지 코드가 본다.
- **Rationale**: 표의 정리 기한은 48시간(`model/token.go:12`, `Cleanup`)이라 10분은 코드가 따로 봐야 한다.
  토큰 값은 `NewRandomString(64)` — 소문자 · 숫자뿐이라 인사의 「`mstate` 는 영숫자만」 약속을 지킨다.
  남의 `state` 를 내면 그 행도 소비되지만, 남의 `state` 는 원래 그 사용자만 아는 값이라 문제가 없다.
- **Alternatives**: `GetByToken` 후 삭제 — 두 문장이라 동시 요청에 두 번 통할 수 있다.

## R4. 연결 열쇠 저장

- **Decision**(2026-12-31 변경): 새 표 `HRLinks`. 전용 store(`HRLinkStore`)로 읽고 쓴다. 영구 삭제는
  `app.permanentDeleteUserData` 에서 한다.
- **Rationale**: `Systems` 는 서버 전역 값의 자리다. 사용자별 비밀을 두면 표 전체를 읽는 두 곳
  (`app/security_update_check.go`, `sqlstore/store.go`)이 연결한 사용자 수만큼 더 읽고 열쇠도 함께 메모리에 올린다.
  연결 시각을 담을 자리도 없다. 표를 나누면 비교와 삭제를 한 문장으로 묶어 동시 삭제 틈도 없앤다.
- **외래 키**: `userid` 가 `users(id)` 를 `ON DELETE CASCADE` 로 참조한다. `db/migrations/README.md` 는 외래 키를 피하라고 하고
  `users` 를 참조하는 표는 이것이 처음이다. 그래도 쓰는 까닭은 앱의 삭제 호출만으로 FR-008 을 지키지 못하는 경로가 셋 있기
  때문이다 — ① 활성 확인과 저장 사이의 영구 삭제, ② 봇으로 바꾼 뒤 `PermanentDeleteBot`, ③ 이 표를 모르는 옛 서버로 되돌린 동안의
  삭제. 새 빈 표라 기존 행 검사는 없다.
- **이주 잠금**: 표를 만들 때 `users` 에 `ShareRowExclusiveLock`, 지울 때 `AccessExclusiveLock` 이 걸린다. 그 순간 `users` 를 쓰는
  긴 트랜잭션이 있으면 이주가 기다리고, 그동안 뒤따르는 `users` 쓰기도 기다린다. **내릴 때는 읽기까지 막힌다.** `lock_timeout` 은
  넣지 않는다 — 기존 이주에 쓴 곳이 없고, 시간을 넘기면 서버가 시작하지 못한다. 사용자가 적은 시간에 배포하고 되돌린다. 운영에
  올리기 전에 대기 제한과 재시도 절차를 정한다.
- **이주 번호**: `000250`. upstream 이 `000249` 까지 쓴다(2026-12-29 기준). `db_migrations` 의 기본 키가 번호라서,
  쓰는 번호를 고르면 나중에 그 upstream 이주를 들일 때 부딪힌다.
  upstream 의 다음 번호도 `000250` 이다. 들어오면 **upstream 쪽을 포크의 최고 번호 뒤로 민다**(`renumber-migration.sh`). 배포한 우리
  번호는 바꾸지 않는다. `000248` · `000249` 처럼 250 아래 번호를 나중에 그대로 들이면 250 판 바이너리가 저장된 복구 계획을 거절하므로
  이때도 뒤로 민다. 도구의 `plan` · `apply` 는 250 아래 번호를 건드리지 않으므로 직접 번호를 바꾼다. 이 도구는 macOS 기본 `find` 에서 충돌을 놓친다(별도 작업).
- **Alternatives**: `Systems` 표 — 처음 판. 이주가 없는 대신 위 문제가 있다. `Users` 열 · 사용자 `Props` — 사용자
  조회 · 캐시 · API 응답마다 열쇠를 빼야 한다.

## R5. 인사 호출 클라이언트

- **Decision**: `c.App.HTTPService().MakeClient(true)` 로 받은 클라이언트의 `CheckRedirect` 를
  `http.ErrUseLastResponse` 를 돌려주게 하고, 요청마다 `context.WithTimeout(5s)` 를 건다. 3xx 응답은 실패로 본다.
- **Rationale**: `public/shared/httpservice/httpservice.go:67` 은 매번 새 `http.Client` 를 만들어 고쳐도 다른 곳에 번지지 않는다.
  `trustURLs=true` 는 관리자가 넣은 내부 주소(개발 `localhost`)를 막지 않는다. 주소를 바꿀 수 있는 사람은 시스템 관리자뿐이다(R1).
- **Alternatives**: `MakeClient(false)` — 사내 인사 서버가 사설 IP 이면 막힌다.

## R6. 응답 형태와 오류

- **Decision**: `open` 은 `200 {"url": "..."}`. `callback` 은 성공 시 `302 Location: <SiteURL>/org`. 실패는 기존 api4 처럼
  `c.Err = model.NewAppError(...)` 로 낸다. 인사 응답에 따른 실패는 `502`, 연동 미비는 `501`(Not Implemented), `state` 불량은 `400`.
- **Rationale**: 기존 핸들러 관례를 따르고, 오류 문구에 비밀류 값을 싣지 않는다(`DetailedError` 에도 넣지 않는다).
- **Alternatives**: `callback` 실패 때 웹앱 오류 화면으로 보내기 — 계획은 「오류를 보인다」만 정했고, 기존 API 오류로 충분하다.

## R7. 인사 주소 조립

- **Decision**: `SiteURL` 끝의 `/` 를 지운 뒤 경로를 붙인다. ① `…/org/login?mstate=<state>`(`url.Values` 로 인코딩),
  ④ `…/org/login/messenger/enter#t=<ticket>`(`url.QueryEscape`), 콜백 성공 `…/org`.
- **Rationale**: 계획 2절 경로표 그대로.

## R8. 인사 응답 해석

- **Decision**: `unlinked` 판정은 상태 `401` 이고 몸을 JSON 으로 풀어 키가 `error` 하나이고 값이 `"unlinked"` 일 때만.
  ②③ 정상 응답은 `200` 과 `{linkKey}` · `{ticket}` 가 빈 값이 아닐 때만 받는다. 몸은 64KiB 까지만 읽는다.
- **Rationale**: 계획 2절 「응답 몸이 정확히 이것일 때만」.

## R9. 메뉴 동작

- **Decision**: 클릭 처리기에서 `const tab = window.open('', '_blank')` → `tab.opener = null` → `Client4.openHR()` →
  `tab.location.href = url`. 실패하면 `tab.close()` 하고 오류를 알린다. `tab` 이 `null`(차단)이면 오류를 알린다.
- **Rationale**: 비동기 호출 뒤 `window.open` 은 팝업 차단에 걸린다. 계획 O7 그대로.
