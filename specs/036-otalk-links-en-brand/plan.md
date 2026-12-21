# Implementation Plan: O'talk 리브랜딩 2차 — 외부 링크와 영문 제품명

**Branch**: `036-otalk-links-en-brand` | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)

**Input**: `specs/036-otalk-links-en-brand/spec.md`

## Summary

사용자 화면·관리자 화면·메일·서버 메시지의 링크를 O'talk 쪽(okr.best, docs.okrbest.com)으로 모으고, 영문 제품명을 O'talk으로 바꾼다. 조사에서 예전 포크가 도메인만 바꾼 링크 65개가 404라는 사실을 찾아 범위에 넣었다(research R1, spec FR-015).

1. **설정 기본값**: 8개 링크 기본값을 확정 표로 바꾸고, `SetDefaults()`가 예전 업스트림 기본값과 정확히 같은 값을 새 값으로 이관한다. 운영 서버는 새 이미지 배포만으로 전환된다(R4).
2. **링크 148개 정리**: Mattermost 영구 링크를 리다이렉트로 풀어 docs.okrbest.com(예전 문서 구조)의 같은 문서로 대응시킨다(R2·R3). 대응이 없으면 규칙대로 상위 문서나 확정 표로 보내고, Mattermost 라이선스·서비스 링크는 원래 주소로 되돌려 예외로 둔다. 근거는 `link-map.json`에 남긴다.
3. **영문 제품명**: 같은 키의 한국어 판정(1차 결과)을 따라 272키를 바꾸고 17키는 유지, 24키는 사람이 판단한다(R5). 웹앱 영문은 코드 기본 문구와 함께 바꾼다.
4. **재발 방지**: `check_rebrand.mjs`를 영문 Mattermost·코드와 번역의 mattermost.com 링크까지 넓히고, 링크 실접속 검사 `check_links.mjs`를 더한다(R6).

## Technical Context

**Language/Version**: Go 1.26.2(server), TypeScript 7.0 + React(webapp), Node 24.11.1(검사 스크립트)

**Primary Dependencies**: 새 의존성 없음. 조사·대응에 `curl`, okrbest-docs 저장소(`master` 페이지 목록, `feat/ko`의 `redirects.py`)를 읽기 전용으로 쓴다

**Storage**: 해당 없음. 서버 설정 값의 읽기 시 이관만 있다

**Testing**: Go `go test ./public/model/`(설정 이관), Jest(About·링크 상수를 쓰는 화면), `node --test`(검사 스크립트), 실접속 검사(`check_links.mjs`), 로컬 브라우저 확인

**Target Platform**: 웹앱·서버·메일

**Project Type**: 웹 애플리케이션 모노레포

**Performance Goals**: 해당 없음

**Constraints**: 파일 이름 유지, 소스 저작권 헤더·NOTICE·OSS 고지 유지(원칙 IV), CI 워크플로 파일 수정 없음, 외부 사이트(okr.best·okrbest-docs) 내용은 바꾸지 않음, 실접속 검사는 CI에 넣지 않음

**Scale/Scope**: 링크 148개(webapp 코드 116 + 깨진 okr.best 65, 겹침 제외), 설정 기본값 8개, 영문 키 313개(webapp 213, server 100), ko 번역 안 링크 20개

## Constitution Check

*GATE: Phase 0 전에 통과, Phase 1 설계 뒤 재확인.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 패키지별 품질 게이트 | 통과 예정 | 구현 전에 webapp(`check`·`check-types`·`test`), server(`check-style`, `public/model`·`channels/app/email` 테스트), i18n 기준선을 저장하고 마감 때 실패 목록 diff |
| II. npm 전용 | 해당 없음 | 의존성 추가 없음 |
| III. 실패를 본 테스트 | 통과 예정 | 설정 이관 표 테스트(Go), 검사 7경우·실접속 검사 4경우(node), About 링크 단언(Jest)을 먼저 실패시킨다. 링크 문자열 교체 자체는 검사와 실접속으로 증명한다 |
| IV. 라이선스·리브랜드 충실성 | 통과 | OSS 고지·라이선스 계약·판매처 링크는 유지하거나 원래 주소로 되돌린다. 소스 헤더·NOTICE 변경 없음 |
| V. i18n 동기화 | 통과 | en을 바꾼 키는 ko가 이미 O'talk이고, 웹앱 en은 코드 기본 문구와 함께 바꿔 `i18n-extract:check`로 확인한다. 새 키는 더하지 않는다 |
| VI. 집중 브랜치 + PR | 통과 | `036-otalk-links-en-brand` 한 브랜치, rebase merge |
| VII. Spec 주도 | 통과 | specify → plan 진행 중 |
| VIII. 명세 언어 | 통과 | 산출물 한국어 |

**Phase 1 뒤 재확인**: 설정 이관은 `SetDefaults()`에 조건을 더하는 것이라 스키마·마이그레이션이 없다. 새 의존성·CI 단계 없음. 위반 없음.

## UI 설계 근거

새 화면·시각 요소가 없다(research R8). `frontend-design`·`ui-ux-pro-max`는 쓰지 않는다. 구현 뒤 `web-design-guidelines`로 바뀐 링크의 접근성만 검토한다.

## Project Structure

### Documentation (this feature)

```text
specs/036-otalk-links-en-brand/
├── plan.md, research.md, data-model.md, quickstart.md
├── contracts/checks.md
├── link-map.json        # 구현 중 생성: 링크 대응 근거와 실접속 결과
├── en-decisions.json    # 구현 중 생성: 영문 키별 판정
├── ops-switch.md        # 구현 중 생성: 운영 서버 전환·확인 절차
├── checklists/requirements.md
└── tasks.md             # /speckit-tasks
```

### Source Code

```text
server/public/model/config.go            # 8개 기본값 + SetDefaults 이관
server/public/model/config_test.go       # 이관 표 테스트
server/i18n/en.json, ko.json             # 영문 제품명, 번역 안 링크
server/channels/app/email/email.go       # 다운로드 링크 기본값 참조(필요 시)
webapp/channels/src/utils/constants.tsx  # DocLinks·AboutLinks·LicenseLinks 등 (깨진 링크 64개)
webapp/channels/src/components/**        # 사용자·관리자 화면 하드코딩 링크, 기본 문구
webapp/channels/src/i18n/en.json, ko.json
i18n/rebrand-exceptions.json             # webapp_en·server_en·links 절
i18n/scripts/check_rebrand.mjs (+test)   # 확장
i18n/scripts/check_links.mjs (+test)     # 신규, 수동 실행
spec-docs/upstream/upstream-adapted-divergences.md
```

**Structure Decision**: 기존 구조 유지. 링크 대응 근거(`link-map.json`)는 명세 디렉터리에 둔다. 실행 코드가 읽지 않는 기록이기 때문이다.

## 구현 순서

| 단계 | 내용 | 사용자 확인 |
|---|---|---|
| 0 | 게이트 기준선, 시작 수치(링크·영문 키) | — |
| 1 | 설정 기본값 + 이관(테스트 먼저), About·도움말 메뉴 상수 | — |
| 2 | 링크 해석기로 `link-map.json` 초안 생성 → 대응 실패 링크를 규칙대로 채움 → 전부 실접속 200 확인 | 규칙 밖 판단이 필요한 링크가 나오면 묶어서 확인 |
| 3 | 코드·번역·템플릿에 대응표 적용 | — |
| 4 | 영문 판정 `en-decisions.json` → en.json·코드 기본 문구 적용 | 직접 판단 24키 결과를 보고 |
| 5 | 검사 확장·실접속 검사(테스트 먼저), 예외 목록 | — |
| 6 | `ops-switch.md`, 분기 기록, quickstart 실주행, 게이트 diff | 운영 배포는 승인 뒤 |

## Complexity Tracking

위반 없음.
