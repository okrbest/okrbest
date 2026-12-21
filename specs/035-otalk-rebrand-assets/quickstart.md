# Quickstart: O'talk 리브랜딩 1차 검증

구현을 마친 뒤 이 순서로 실제로 돌려 SC-001~SC-007을 확인한다. 각 단계의 출력·캡처를 `tasks.md` 해당 과제 옆에 남긴다.

## 0. 준비

- 작업 브랜치 `035-otalk-rebrand-assets`, 작업 트리 깨끗함
- 로컬 개발 환경: postgres 컨테이너, `server/`에서 `make run-server`, `webapp/`에서 `npm run run`(일회성 `webpack --mode` 빌드는 쓰지 않는다)
- 메일 확인용 Inbucket: `server/`에서 `make start-docker`로 띄우고 `http://localhost:9001`을 연다. 로컬 `config.json`의 SMTP는 `localhost:10025`를 가리킨다

## 1. 자산 생성이 재현되는지 (FR-003)

```bash
node branding/otalk/build.mjs
git status --short webapp/channels/src/images     # 커밋 뒤 다시 실행하면 변경 0
node branding/otalk/build.mjs && git diff --stat   # 두 번째 실행 결과가 같아야 한다
```

기대: 두 번째 실행 뒤 `git diff`가 비어 있다.

## 2. 브랜드 검사 (SC-003, SC-004, SC-005)

```bash
node i18n/scripts/check_rebrand.mjs
node --test i18n/scripts/check_rebrand.test.mjs
node i18n/scripts/check_glossary.mjs
```

기대: 첫 줄이 `check-rebrand: OK`로 끝난다. 일부러 `webapp/channels/src/i18n/ko.json`의 아무 값에 `Mattermost`를 넣고 다시 돌리면 그 키를 보여 주며 종료 코드 1이다(확인 후 되돌린다).

시작 시점 수치와 비교해 기록한다.

```bash
grep -c 'Mattermost\|매터모스트' webapp/channels/src/i18n/ko.json server/i18n/ko.json   # 시작 27, 8
grep -c 'OKR\.BEST' webapp/channels/src/i18n/ko.json server/i18n/ko.json               # 시작 264, 87
grep -l 'Mattermost' server/templates/*.html                                           # 시작 1개 파일
```

## 3. 기본값과 탭 제목 결합 (FR-008, FR-012)

```bash
cd server && go test ./channels/web/ -run 'TestRootHTMLTitle' -count=1
cd server && go test ./public/model/ -run 'TestConfigEmptySiteName|TestTeamSettingsDefaultSiteNameIsOtalk' -count=1
```

기대: 통과. 로컬 서버의 `config.json`에서 `TeamSettings.SiteName`을 빈 값으로 두고 `curl -s http://localhost:8065/ | grep -o '<title>[^<]*</title>'`를 실행하면 `<title>O&#39;talk</title>`이 나온다. 사이트 이름을 `테스트회사`로 바꾸면 그 이름과 Open Graph 태그가 나온다.

## 4. 웹앱 화면 (SC-002, SC-006)

새 브라우저 프로필(시크릿 창)로 `http://localhost:8065`를 열고 다음을 캡처한다.

| 화면 | 확인할 것 |
|---|---|
| 첫 로딩 | 회전 링 가운데가 O'talk 과녁이다 |
| 탭 | 제목 O'talk, 파비콘 파란 과녁 |
| 로그인 | 헤더에 O'talk 워드마크, 에디션 배지 없음 |
| 메인 메뉴 → 정보 | O'talk 로고, `저작권 {연도} OKR Best Inc. 모든 권리 보유`, Mattermost 오픈 소스 고지 그대로 |
| 읽지 않은 메시지·멘션이 있는 채널로 이동 | 파비콘이 남색 점·빨간 점 변형으로 바뀐다 |
| 시스템 메시지 아바타 | O'talk 과녁 |
| 한국어 환영 화면 | `O'talk에 오신 것을 환영합니다` |

다크 테마로 바꿔 로고가 묻히지 않는지 함께 본다.

## 5. 알림 메일 (SC-001)

1. 로그인 화면의 "비밀번호를 잊으셨나요?"로 재설정 메일을 보낸다.
2. 시스템 콘솔 → 사용자 관리에서 다른 사용자를 팀에 초대해 초대 메일을 보낸다.
3. 새 사용자를 가입시켜 환영 메일을 받는다.
4. Inbucket에서 세 메일을 열어 상단 로고(비율 유지), 대체 텍스트, 푸터(`© {연도} OKR Best Inc.`)를 캡처한다.

개발 서버(`https://<고객사>.okrbest.com`)에서는 SMTP 연결 테스트 메일과 비밀번호 재설정 메일로 같은 항목을 확인한다. Gmail은 이미지를 캐시하므로 새 메일로 확인한다.

## 6. 품질 게이트 기준선 diff (SC-007)

구현 시작 전에 저장한 기준선과 같은 명령을 다시 돌려 실패 목록을 비교한다.

```bash
cd webapp && npm run check && npm run check-types && npm run test -- --silent 2>&1 | tee /tmp/…/after-webapp.txt
cd server && make check-style && go test ./channels/web/ ./public/model/ ./config/ ./channels/app/email/ 2>&1 | tee /tmp/…/after-server.txt
make -C server i18n-verify-all
```

기대: 기준선에 없던 실패가 0건이다. 스냅샷 갱신이 필요한 테스트는 바뀐 내용이 로고·브랜드 문구뿐인지 diff로 확인한 뒤 갱신한다.
