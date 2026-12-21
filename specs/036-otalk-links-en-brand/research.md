# Research: O'talk 리브랜딩 2차 — 외부 링크와 영문 제품명

**작성일**: 2026-12-22 · **기준 커밋**: `6c8807447d` (master `e963c2d21f` + spec)

조사용 스크립트와 결과는 스크래치(`/tmp/claude-1000/s/213535514799/scratchpad/036/`)에 있다. 구현 때 같은 방법을 다시 돌려 최신 값으로 확정한다.

## R1. 이미 "O'talk 쪽"으로 바꾼 링크 상당수가 깨져 있다

**발견**: 코드·번역·템플릿에 있는 okr.best·okrbest.com 고유 주소 75개를 실접속하니 **9개만 200이고 65개가 404, 1개는 접속 불가**였다(2026-12-22). 접속 불가는 도움말 메뉴 "교육 자료"의 `https://academy.okr.best/`로, 도메인이 없다(DNS 응답 없음).

| 404 유형 | 개수 | 원인 |
|---|---|---|
| `okr.best/pl/…` | 53 | 예전 포크가 `mattermost.com/pl/…`의 도메인만 바꿨다. `/pl/`은 Mattermost가 운영하는 영구 링크 리다이렉트 서비스라 okr.best에는 없다 |
| `docs.okrbest.com/pl/…` | 2 | 같은 이유 |
| `okr.best/{community,contact-sales,deploy,download,enterprise-edition-terms,security-updates,sign-up,trial}` | 8 | 같은 이유로 도메인만 바꾼 페이지 |
| 그 밖의 docs.okrbest.com 경로 | 2 | 새 문서 구조 경로라 배포 사이트에 없다 |

64개가 `webapp/channels/src/utils/constants.tsx`의 문서 링크 상수(`DocLinks` 등)에 모여 있다. spec의 "B. About 커뮤니티 404"는 이 문제의 한 사례다.

**결정**: 깨진 okr.best·okrbest.com 링크도 이번 범위에 넣는다(spec FR-004·FR-005의 "열리지 않는 페이지는 없다" 조건). 링크 정리의 입력은 mattermost.com 링크 116개와 깨진 링크 65개를 합친 **148개 고유 주소**다.

## R2. docs.okrbest.com은 예전 문서 구조다

**발견**: docs.okrbest.com은 `okrbest-docs` 저장소의 `master`를 배포한다(okrbest-deploy `okrbest-docs-deploy.yml`: `ref: master`). 이 브랜치는 예전 경로 구조(`configure/`, `messaging/`, `onboard/` …, 페이지 390개)다. 지금 Mattermost 문서와 영구 링크는 새 구조(`administration-guide/…`, `end-user-guide/…`)를 가리킨다.

| 시험 경로 | 결과 |
|---|---|
| `administration-guide/configure/environment-configuration-settings.html` | 404 |
| `configure/environment-configuration-settings.html` | 200 |
| `end-user-guide/messaging/format-messages.html` | 404 |
| `messaging/formatting-text.html` | 200 |

**결정**: 새 구조 경로를 예전 구조 페이지로 되돌려 찾는다. `okrbest-docs`의 `feat/ko` 브랜치에 있는 `source/redirects.py`(예전 경로 → 새 경로 2,166개)를 뒤집고, `master`에 실제로 있는 페이지를 고른다. 없으면 파일 이름이 같은 페이지를 고른다.

**검토한 대안**: `okrbest-docs`를 새 구조로 배포 → 다른 저장소의 큰 변경이라 이번 범위 밖. okr.best에 `/pl/` 리다이렉트를 만든다 → 회사 홈페이지(okrbest-home) 변경이 필요하고, 결국 같은 대응표가 필요하다.

## R2-1. 200이어도 우리 문서가 아닌 페이지가 있다

**발견(구현 T003 중)**: docs.okrbest.com은 예전 경로를 지우지 않고 제목이 `Redirect`인 빈 페이지로 남겨 둔다. 이 페이지는 JavaScript로 **docs.mattermost.com**으로 넘긴다(`fragment_redirects`). 그래서 응답 코드 200만 보면 정상 링크로 오인한다. 예: `install/requirements.html`(PR #642에서 넣은 링크), `install/troubleshooting.html`, `messaging/managing-channels.html`, `welcome/about-teams.html`.

**결정**: 해석기와 링크 실접속 검사는 docs.okrbest.com 페이지의 제목이 `Redirect`이면 실패(`stub`)로 본다. 대응 대상은 `okrbest-docs` `master`의 실제 페이지 목록에서만 고른다.

## R3. 자동 대응 결과

조사용 해석기(`resolve_links.py`)로 148개를 처리한 결과:

| 분류 | 자동으로 열리는 페이지에 대응 | 대응 실패 |
|---|---|---|
| 영구 링크(`/pl/`) | 34 | 41 |
| 문서 직접 링크(docs.mattermost.com·docs.okrbest.com) | 15 | 19 |
| 문서가 아닌 링크 | — | 39 |

해석 순서: 영구 링크는 `https://mattermost.com/pl/<slug>`의 최종 리다이렉트 주소를 얻는다 → docs 경로면 위 R2 방식으로 대응 → 대응 페이지를 실접속해 200만 채택한다.

**대응 실패 처리 규칙**(구현 때 링크 대응표에 하나씩 기록한다):

| 대상 | 개수(대략) | 규칙 |
|---|---|---|
| 개발자 문서(`developers/integrate/…`, `developer/…`) | 16 | 우리 문서 사이트에 없는 영역이다. Mattermost 개발자 문서는 업스트림 개발 자료라 원래 주소(developers.mattermost.com)를 유지하고 예외로 둔다 |
| 문서 구조에 없는 새 주제(클라우드·모바일 배포·사용자 그룹 등) | 약 25 | 같은 주제의 상위 문서(섹션 첫 페이지)로, 그것도 없으면 `https://docs.okrbest.com/` |
| 학습 자료(academy.mattermost.com, academy.okr.best) | 3 | `academy.okr.best`는 존재하지 않는다. 사용자 가이드 `https://docs.okrbest.com/guides/use-mattermost.html`(200)로 보낸다 |
| 앱 스토어(play.google·apps.apple) | 2 | 앱 다운로드 결정과 같게 `https://okr.best/` |

**문서가 아닌 링크 분류**:

| 성격 | 예 | 처리 |
|---|---|---|
| 홍보·구매 | mattermost.com/, /pricing, /trial, /download, /support, okr.best/{contact-sales,sign-up,trial,deploy,download,community} | 확정 표에 맞춘다: 홈·다운로드 → `okr.best/`, 요금제·체험판 → `okr.best/pricing`(200), 영업·지원 문의 → `okr.best/contact`, 커뮤니티 → `okr.best/faq`, 가입 → `okr.best/auth/sign-up`(200) |
| Mattermost 라이선스·계약 | enterprise-edition-terms, software-evaluation-agreement, data-processing-addendum, hpns-terms | Mattermost 라이선스 문서라 **mattermost.com 원래 주소로 되돌리고**(okr.best로 바뀐 것 포함) 예외(`license-agreement`) |
| Mattermost 운영 서비스 | forum, marketplace, support.mattermost.com, customers.mattermost.com, community-daily, api.mattermost.com, 푸시 프록시 주소들, security-updates | 예외(`upstream-service`). `okr.best/security-updates`는 원래 주소로 되돌린다 |

## R4. 설정 기본값과 운영 서버 전환

**발견**: `SupportSettings.SetDefaults()`·`NativeAppSettings.SetDefaults()`는 값이 비어 있을 때(`nil`)만 기본값을 채운다. 운영 서버의 설정에는 예전 Mattermost 기본값이 문자열로 저장돼 있다(로컬 `config.json`도 8개 모두 mattermost.com). 따라서 코드 기본값만 바꾸면 운영 서버에 반영되지 않는다.

**결정**: `SetDefaults()`에서 **값이 예전 업스트림 기본값과 정확히 같으면** 새 기본값으로 바꾼다(8개 링크). 관리자가 다른 값을 넣었으면 건드리지 않는다. 서버가 시작하며 설정을 읽을 때 적용되므로 운영 서버는 새 이미지 배포만으로 전환된다. 배포 환경 변수(`MM_SUPPORTSETTINGS_*`, `MM_NATIVEAPPSETTINGS_*`)로 링크를 덮어쓰는 서버는 환경 변수가 우선하므로, 운영 전환 절차 문서에 확인 단계를 둔다.

**검토한 대안**: 운영자가 시스템 콘솔에서 8개를 손으로 바꾼다 → 서버마다 반복해야 하고 빠뜨리기 쉽다. 설정 DB를 직접 고치는 SQL → 설정 저장소 방식(파일·DB)에 따라 달라 위험하다.

**웹앱 쪽 하드코딩**: About 화면은 이용약관·개인정보 링크를 설정이 아니라 상수 `AboutLinks`(`okr.best/pl/terms-of-use/` — 404)에서 읽는다. 상수도 확정 표로 바꾼다.

## R5. 영문 제품명 선별 — 한국어 번역을 판정 기준으로 쓴다

**발견**: 영문 값에 단어 `Mattermost`가 든 키는 webapp 213개, server 100개다(`:mattermost:` 이모지 제외). 같은 키의 한국어 값은 1차에서 사람이 판단해 정리했다.

| | 한국어가 O'talk → 치환 | 한국어 예외 키 → 유지 | 한국어가 제품명 없이 의역 → 직접 판단 | 한국어 없음 |
|---|---|---|---|---|
| webapp | 188 | 9 | 16 | 0 |
| server | 84 | 8 | 6 | 2 |

**결정**: 한국어 판정을 따른다. 치환 후보 272키는 영문의 제품명 Mattermost를 O'talk으로 바꾸되, 같은 문장 안의 라이선스 상품명·회사명(`Mattermost, Inc.`, `Mattermost Cloud` 등)은 한국어와 같은 방식으로 맞춘다. 예외 17키는 영문도 유지하고 예외 목록에 영문 표기를 추가한다. 의역 22키와 한국어 없는 2키는 사람이 하나씩 판단한다.

웹앱 영문은 화면 코드의 기본 문구와 같아야 한다(`i18n-extract:check`). 그래서 en.json을 바꾼 키마다 코드의 기본 문구 리터럴도 같은 값으로 바꾸고, `npm run i18n-extract`로 다시 만들어 차이가 0인지 본다. 1차 T055와 같은 방식이다(어포스트로피 때문에 작은따옴표 문자열은 따옴표를 바꾼다).

## R6. 재발 방지 — 검사 둘로 나눈다

**결정**:

1. **`check_rebrand.mjs` 확장(오프라인, CI 포함)**: 영문 카탈로그의 제품명 Mattermost(예외 키 제외), 웹앱 사용자 화면 코드와 ko·en 카탈로그의 `mattermost.com` 주소(예외 주소 패턴 제외)를 위반으로 잡는다. 예외 주소 패턴은 `i18n/rebrand-exceptions.json`에 `links` 절로 이유와 함께 둔다.
2. **링크 실접속 검사(온라인, 수동)**: 코드·번역·템플릿에서 okr.best·okrbest.com·docs.okrbest.com 주소를 모아 응답 코드를 확인한다. 네트워크에 의존하므로 CI에 넣지 않고 quickstart와 업스트림 반영 뒤에 돌린다.

## R7. 바꾸지 않는 것의 근거

- `mattermost://`: `okrbest-desktop/src/common/constants.ts`의 `MATTERMOST_PROTOCOL = 'mattermost'`. 바꾸면 "데스크톱 앱에서 보기"가 앱을 열지 못한다.
- 푸시 프록시(`push-test.mattermost.com`, `global.push.mattermost.com` 등): 모바일 푸시 인프라 결정 전이다(spec Assumptions).
- 라이선스 메일의 `mattermost.com/contact-sales/`(`email.go`): Mattermost 라이선스 갱신 안내라 `license-vendor` 예외.

## R8. 설계 근거 — UI

새 화면이나 시각 요소를 만들지 않는다. 링크 주소와 문구만 바뀐다. 그래서 `frontend-design`·`ui-ux-pro-max`는 쓰지 않는다. 구현 뒤 `web-design-guidelines`로 바뀐 링크의 접근성(링크 이름, 새 창 표시)만 검토한다.
