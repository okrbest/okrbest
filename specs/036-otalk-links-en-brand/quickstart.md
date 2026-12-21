# Quickstart: O'talk 리브랜딩 2차 검증

구현을 마친 뒤 이 순서로 실제로 돌려 SC-001~SC-007을 확인한다. 각 출력·캡처를 tasks.md 과제 옆에 남긴다.

## 0. 준비

- 작업 브랜치 `036-otalk-links-en-brand`
- 로컬 개발 환경(035 quickstart 0절과 같다). 서버는 `go run -ldflags '-X "github.com/mattermost/mattermost/server/public/model.BuildNumber=dev"' ./cmd/mattermost`, 서버 기동 뒤 `touch webapp/channels/src/root.html`(메모리 dev-env-gotchas)
- `cd webapp && npm ci`가 lockfile과 맞는지 확인

## 1. 오프라인 검사 (SC-005, SC-006)

```bash
node i18n/scripts/check_rebrand.mjs
node --test i18n/scripts/check_rebrand.test.mjs i18n/scripts/check_links.test.mjs
cd webapp/channels && npm run i18n-extract:check
```

기대: `check-rebrand: OK`, 테스트 통과, `i18n-extract:check` 종료 코드 0. en 값 하나에 `Mattermost`를, 화면 코드 하나에 `https://docs.mattermost.com/x`를 넣으면 각각 실패하는지 확인하고 되돌린다.

## 2. 링크 실접속 (SC-001, SC-004)

```bash
node i18n/scripts/check_links.mjs | tee /tmp/…/links.txt
```

기대: 마지막 줄이 `링크 N개 중 정상 N개`. `specs/036-otalk-links-en-brand/link-map.json`의 바꾼 링크 전부가 200이다.

## 3. 설정 기본값 이관 (SC-001, SC-002)

```bash
cd server && go test ./public/model/ -run 'TestSupportSettingsLinkDefaults|TestNativeAppSettingsLinkDefaults' -count=1
```

로컬 `config.json`은 8개 링크가 예전 기본값이다. 서버를 띄운 뒤:

```bash
bin/mmctl --local config get SupportSettings.TermsOfServiceLink   # https://okr.best/terms-of-service
curl -s http://localhost:8065/api/v4/config/client?format=old | python3 -c "import json,sys;d=json.load(sys.stdin);print({k:d[k] for k in ['TermsOfServiceLink','PrivacyPolicyLink','AboutLink','HelpLink','ReportAProblemLink','AppDownloadLink','AndroidAppDownloadLink','IosAppDownloadLink']})"
```

기대: 8개 모두 새 값. 관리자 값을 하나 넣고(`mmctl config set SupportSettings.HelpLink https://example.com/help`) 서버를 다시 띄워도 그 값이 남는지 확인하고 되돌린다.

## 4. 화면 확인 (SC-002)

새 브라우저 프로필로 로컬 서버를 열어 다음 링크를 하나씩 눌러 도착 주소를 기록한다.

| 화면 | 링크 | 기대 |
|---|---|---|
| 로그인 하단 | 정보·개인정보 처리방침·이용약관·도움말 | 확정 표 주소 |
| About | 이용 약관·개인정보처리방침·커뮤니티 | 확정 표 주소, 커뮤니티 `okr.best/faq` |
| 도움말 메뉴 | 사용자 가이드·교육 자료·커뮤니티에 문의·문제 보고 | docs.okrbest.com·okr.best |
| 앱 다운로드 안내(사이드바 메뉴) | 앱 다운로드 | `okr.best/` |
| 시스템 콘솔 표본 5곳 | "자세히 알아보기" | docs.okrbest.com 문서(200) |

영어로 언어를 바꿔 환영 화면·About·시스템 콘솔 표본에서 제품명이 O'talk인지 본다.

## 5. 운영 서버 (SC-002)

`specs/036-otalk-links-en-brand/ops-switch.md` 절차대로 배포한 뒤 `team.okrbest.com`과 개발 서버에서 로그인 화면·About 링크를 눌러 도착 주소를 기록한다. 배포는 사용자 승인 뒤에 한다.

## 6. 게이트 기준선 diff (SC-007)

035 quickstart 6절과 같다. 구현 전에 기준선을 저장하고 마감 때 같은 명령으로 실패 목록을 비교한다.
