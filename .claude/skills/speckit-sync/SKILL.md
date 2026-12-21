---
name: "speckit-sync"
description: "upstream(mattermost/mattermost) 커밋을 오래된 순으로 LLM 정밀 분석하여 cherry-pick/adapt/exclude/spec으로 선별 반영하고, spec-docs/upstream/upstream-master-unmerged-commits.md 목록을 갱신한다."
argument-hint: "옵션 없이 실행하거나 처리할 커밋 수 힌트를 자연어로 전달"
compatibility: "Requires git remote 'upstream' (mattermost/mattermost), local branch 'upstream-master', spec-kit project structure"
metadata:
  author: "okrbest"
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## 목적

okrbest는 mattermost/mattermost의 heavily-diverged 포크다. upstream 커밋을 그대로 merge할 수 없으므로, 이 스킬은 **오래된 순으로 한 커밋씩** LLM 정밀 분석을 거쳐 다음 넷 중 하나로 처리한다:

| 처리 | 조건 | 결과 |
|---|---|---|
| **cherry-pick** | 충돌 없음 + 의미 충돌 없음 | `git cherry-pick -x` 커밋 |
| **adapt** | 충돌 있으나 간단 (≤5 파일·≤150라인·보호경로 무접촉 가이드) | 프로젝트 맞춤 수정 후 새 커밋 |
| **exclude** | 우리가 자체 커밋으로 해당 기능을 변경/제거함 | ledger 부록에 사유 기록 |
| **spec** | 대규모·큰 영향 (>15 파일, >500라인, DB 마이그레이션, enterprise, 신규 대형 기능) | spec-kit 파이프라인으로 별도 개발 |

추적 원리: 반영 커밋 본문의 upstream 해시 참조(`cherry picked from commit <hash>` / `Upstream: <링크>`)와 ledger 부록(제외/spec)이 기록이며, `scripts/upstream-sync.sh update`가 이를 차감해 미반영 목록을 재생성한다. **별도 상태 파일 없음.**

**비공개 사설 모듈 의존 표시(보조 태그)**: 분석 중 upstream 구현이 `github.com/mattermost/enterprise/*` 같은 Mattermost, Inc.의 비공개 저장소에만 있어(예: `server/enterprise/external_imports.go`의 신규 임포트가 okrbest에 존재하지 않는 모듈을 참조) 실제 기능 로직을 반영할 수 없는 경우, cherry-pick/adapt/exclude 판단과 **별개로** `$SYNC private-module <hash> "<설명>"`을 추가로 기록한다. adapt로 인터페이스·스캐폴딩만 반영해 기능이 비활성 상태로 남는 경우(자세한 사유는 커밋 메시지에 기록)와, 아예 반영할 실체가 없어 exclude한 경우 둘 다 해당될 수 있다 — ledger 하단 "Mattermost 비공개 사설 모듈 커밋" 표는 이런 커밋을 모아 향후 자체 구현 개발 대상으로 추적하기 위한 것이다.

도우미 스크립트: `.specify/scripts/bash/upstream-sync.sh` (이하 `$SYNC`)
`update` / `status` / `next [n]` / `signals <hash>` / `exclude <hash> <사유>` / `to-spec <hash> <specID>` / `private-module <hash> <설명>`

## 워크플로

### 1. 준비

1. 작업 트리 클린 확인 (`git status`). 더럽면 사용자에게 보고 후 중단.
2. 현재 브랜치 판별 (`git branch --show-current` + `git fetch origin`):
   - **master**: `git pull --ff-only` 후 3으로.
   - **sync/\* 브랜치**: `git cherry origin/master`로 반영 여부 판별 (patch-id 비교 — rebase merge로 해시가 바뀌어도 내용 동일이면 `-`).
     - 전부 `-` → 스테일 브랜치 (내용은 이미 master에 반영됨). 재사용 금지: `git switch master && git pull --ff-only`, 스테일 브랜치 삭제 후 3으로.
     - `+` 커밋 존재 → 미반영 작업이 남은 브랜치. 그 브랜치에서 이어서 작업, 3 생략.
   - **그 외 브랜치**: 의도된 브랜치 전환일 수 있다. 새 브랜치를 만들거나 master로 전환하지 말고, 사용자에게 현재 브랜치와 상태를 보고한 뒤 지시를 기다린다.
3. sync 브랜치 생성: `git switch -c sync/upstream-$(date +%Y%m%d)`.
4. `$SYNC update` 실행 후 `$SYNC status` 요약 보고.

### 2. 커밋 루프 (사용자가 종료할 때까지 반복)

각 커밋마다:

#### 2-1. 재료 수집

- `$SYNC next` → 대상 full hash
- `$SYNC signals <hash>` → 충돌 예측(CLEAN/CONFLICT + 파일), 규모, HEAD 부재 경로, 보호 경로, 포크 자체 변경 이력
- `git show <hash>` → 실제 diff 내용

#### 2-2. LLM 정밀 분석 (필수 — 신호는 참고 자료일 뿐, 판단은 여기서)

1. **upstream 커밋의 의도** 파악: 무엇을 왜 바꾸는가 (버그픽스/기능/리팩터/문서/번역).
2. **우리 포크의 자체 변경과 대조**: signals의 FORK HISTORY에 나온 커밋들을 `git show`로 확인하고, 필요시 `git log -p master -- <경로>`와 `spec-docs/`(특히 `rebrand.md`, `feat-plan/`)를 조사한다. 질문: *우리가 이 영역을 의도적으로 바꿨거나 제거했는가?*
3. **의미 충돌 검토**: merge-tree가 CLEAN이어도 리브랜드 문자열(Mattermost→O'talk, 저작권 OKR Best Inc — 반영 뒤 `node i18n/scripts/check_rebrand.mjs`로 확인), 우리가 제거한 기능 참조, 플러그인/버전 의존을 확인한다. 텍스트가 안 겹쳐도 의미가 깨질 수 있다.
4. **미반영 의존 검토**: 이 커밋이 exclude·건너뜀·아직 미반영인 upstream 커밋(선행 리팩터, feature flag, config 기본값, DB 스키마)에 의존하는지 확인한다. ledger 부록과 `git log upstream-master`로 선행 커밋 문맥을 조사한다.
5. 근거와 함께 **권고 결정**: cherry-pick / adapt / exclude / spec.

#### 2-3. 대화형 승인 (커밋마다 필수)

단답 선택지를 던지고 끝내지 않는다. 사용자가 **이해하고 결정할 수 있도록** 먼저 상세 보고를 제시한다. 보고에 반드시 포함:

1. **커밋 요약**: 의도(무엇을 왜), 변경 내용(파일·규모), upstream 링크
2. **우리 포크와의 관계**: 겹치는 자체 커밋 유무와 그 내용, 리브랜드·제거 기능 연관성
3. **판단 근거**: 충돌 예측 등 신호 + LLM 분석 결론
4. **선택지별 결과**: 각 선택(cherry-pick / adapt / exclude / spec / 건너뜀)을 고르면 무슨 일이 일어나는지, 장단점, 잘못 골랐을 때 되돌리는 방법
5. **권고 + 이유**: 왜 이 선택인지, 왜 다른 선택지는 아닌지

그 후 **열린 대화로 결정을 받는다**:

- "궁금한 점이 있으면 물어보세요. 결정되면 알려주세요."로 마무리 — 즉답을 강요하지 않는다.
- 사용자 질문에는 추가 조사(`git show`, 코드·문서 확인)로 구체적으로 답한다.
- **"추천해줘"·"뭐가 맞아?"는 결정이 아니다** — 권고와 근거를 더 자세히 설명하고 다시 결정을 기다린다.
- 결정 표현이 모호하면 "○○로 진행한다는 뜻이 맞나요?"로 명시적 재확인.
- AskUserQuestion 도구는 사용자가 빠른 선택을 원한다고 밝힌 경우에만 보조로 사용한다. 기본은 대화.

**사용자의 명확한 결정 전에는 어떤 코드 변경도 하지 않는다.**

#### 2-4. 실행

- **cherry-pick**:
  ```bash
  git cherry-pick -x <hash>
  git commit --amend -m "$(git log -1 --pretty=%B)

  Upstream: https://github.com/mattermost/mattermost/commit/<full-hash>"
  ```
  cherry-pick 실패 시 `git cherry-pick --abort` 후 adapt로 전환 제안.
- **adapt**: superpowers 규율 적용 — 동작 변경이면 테스트 동반(test-driven-development), 원인 조사는 systematic-debugging, 완료 선언 전 검증 증거(verification-before-completion). 커밋 형식:
  ```
  <원본 커밋 제목 유지>

  <okrbest 맞춤 수정 요지 1-3줄>

  (cherry picked from commit <full-hash>, adapted for okrbest)
  Upstream: https://github.com/mattermost/mattermost/commit/<full-hash>
  ```
- **exclude**: `$SYNC exclude <hash> "<사유>"` — 사유는 우리 쪽 근거 커밋/문서를 포함해 구체적으로.
- **spec**: `$SYNC to-spec <hash> "<가칭 또는 specs/NNN-이름>"` 기록. 그 후 사용자에게 `/speckit-specify` 착수 여부를 **명시적으로 질문**한다 (CLAUDE.md 핸드오프 규칙 — 자동 진입 금지). spec 구현 완료 커밋 본문에 `Upstream: <링크>`를 넣어야 목록에서 자동 차감됨을 안내.
- **건너뜀**: 아무것도 하지 않음 (목록 유지).

**커밋 직후 검증 (cherry-pick·adapt 공통, 코드 커밋만)**: 접촉 패키지 한정 테스트를 즉시 실행해 회귀를 커밋 단위로 귀속시킨다 (constitution 원칙 III 예외 조건).

- server 접촉 시: `cd server && go test ./<접촉 패키지>...`
- webapp 접촉 시: `cd webapp && npm run test -- <관련 경로>`
- docs·i18n·주석만 건드린 커밋은 생략 가능.
- 실패 시 즉시 해결(systematic-debugging) 또는 해당 커밋 revert 후 사용자 보고 — 실패를 안고 다음 커밋으로 넘어가지 않는다.

#### 2-5. 목록 갱신

`$SYNC update` 재실행 → 남은 개수·마지막 반영 커밋 갱신 확인.

주의: 기본 `update`는 master 기준 계산이라 sync 브랜치의 새 커밋은 차감되지 않아 남은 개수가 즉시 줄지 않는다. 브랜치 커밋까지 포함한 정확한 개수는 `SYNC_BASE_BRANCH=HEAD $SYNC update`로 확인한다.

### 3. 세션 마감

1. **품질 게이트** (constitution 원칙 I — 변경된 패키지만):
   - `server/` 변경 시: `cd server && make check-style` (+ 영향 패키지 `go test`)
   - `webapp/` 변경 시: `cd webapp && npm run check && npm run check-types` (+ 관련 `npm run test`)
   - 문구·링크·메일 템플릿을 받은 경우: `node i18n/scripts/check_rebrand.mjs`(제품명·mattermost.com 링크, 오프라인)와
     `node i18n/scripts/check_links.mjs`(okr.best·docs.okrbest.com 링크 실접속, 외부 사이트 상태에 따라 흔들려 CI 밖) 결과를 남긴다.
     docs.okrbest.com의 `Redirect` 제목 페이지는 200이어도 `stub`으로 실패한다
   - 통과 증거를 보인 후에만 완료 선언 (verification-before-completion).
2. **ledger 커밋 (sync 브랜치 위에서)**:
   ```bash
   SYNC_BASE_BRANCH=HEAD .specify/scripts/bash/upstream-sync.sh update
   git add spec-docs/upstream/upstream-master-unmerged-commits.md
   git commit -m "docs: upstream sync 진행 (picked N, adapted M, excluded K)"
   ```
   `SYNC_BASE_BRANCH=HEAD`로 sync 브랜치 커밋까지 차감 계산해 남은 개수 감소를 병합 전에 검증한다.
3. **PR 병합** (사용자 확인 후) — master는 ruleset이 직접 push를 차단하므로 반드시 gh CLI PR 경유:
   ```bash
   git push -u origin "$(git branch --show-current)"
   # 커밋 1개면 --fill(커밋 제목·본문 그대로 PR에 사용)
   gh pr create --base master --fill
   # 커밋 여러 개면 제목 요약 + 본문에 커밋 목록:
   #   gh pr create --base master \
   #     --title "upstream sync YYYY-MM-DD (picked N, adapted M)" \
   #     --body "$(git log master..HEAD --reverse --pretty='- %s')"
   gh pr merge --rebase --delete-branch
   git switch master && git pull --ff-only
   ```
   - 병합 방식은 **rebase merge 고정**. squash는 커밋 본문이 합쳐져 `Upstream:` 참조가 소실되고 ledger 차감 grep이 깨진다. rebase merge는 SHA만 바뀌고 커밋별 제목·본문이 보존된다.
   - CODEOWNERS 보호 경로를 건드린 세션은 code owner 리뷰 요건으로 즉시 merge가 거부될 수 있다 → PR을 열어둔 채 사용자에게 알린다.
   - `--delete-branch`가 원격·로컬 브랜치를 정리한다. rebase merge로 SHA가 바뀌므로 로컬 sync 브랜치를 재사용하지 않는다.
4. 요약 보고: 처리 커밋 수(분기별), 남은 pending, 다음 대상, PR URL.
5. **i18n 후속 필요 안내** (해당 항목이 있을 때만): 이번 세션에서 `en.json`만 변경돼 ko 반영이 밀린 항목을 커밋 해시·키·추가/제거 구분으로 나열해 사용자에게 보고한다. 여기서 ko.json을 직접 수정하지는 않는다 — 별도 작업 착수 여부는 사용자가 결정한다. 현재 상태 확인용 명령:
   ```bash
   # webapp·server 카탈로그 동시 점검. --since에 세션 base 커밋을 주면 영문 원문이 바뀐 키까지 나온다.
   cd webapp/channels && npm run i18n-sync-report -- --since <세션 base 커밋>
   # 전체 키 목록이 필요하면 --json 추가
   ```
   보고 항목: `orphaned`(en에서 삭제됨 → ko에서도 제거 필요, **CI 차단**), `missing`(en에만 있음 → 번역 필요), `changed`(영문 원문 변경 → 번역 재검토). orphaned가 있으면 PR 전에는 해소해야 한다 — `npm run i18n-check-empty`가 CI에서 실패한다.

## 주의

- 절대 master에서 직접 작업하지 않는다 (sync 브랜치에서만). master 직접 push는 ruleset이 차단한다 — 병합은 반드시 PR 경유.
- PR 병합은 항상 `gh pr merge --rebase`. squash·merge commit 금지 (`Upstream:` 참조 보존 목적).
- 오래된 순서를 건너뛰어 최신 커밋을 먼저 반영하지 않는다 (의존성 붕괴). "건너뜀"은 예외적·일시적이어야 한다.
- 대량 자동 처리 금지 — 커밋마다 분석·승인. 시간이 걸려도 정밀 분석이 우선.
- **i18n 파일이 커밋에 포함된 경우** (Translations update(Weblate) 커밋 등): 우리 ko.json과 상시 충돌한다 — 그 커밋을 처리하는 자리에서 해결하고, adapt 시 우리 ko.json 문자열을 보존한다 (constitution 원칙 V).
- **i18n 파일이 커밋에 없는 경우** (upstream이 `en.json`만 변경해 ko 번역 추가·제거가 필요해진 경우 등): ko.json을 손대지 않고 sync를 계속 진행한다. 필요 항목만 기록해 두었다가 세션 마감 요약 보고에 "i18n 후속 필요" 목록으로 사용자에게 안내하고, 실제 반영은 별도 작업으로 넘긴다 (constitution 원칙 V의 sync 예외). 커밋마다 보정 커밋을 붙이지 않는다.
- 라이선스·리브랜드 충실성 (constitution 원칙 IV): copyright 헤더·NOTICE.txt 관련 upstream 변경은 그대로 반영, 우리 리브랜드 문자열은 보존.
- **`docs/` 문서 사이트 계보 (2026-11-11 복원)**: 모노레포 `docs/`는 upstream 미러다. 세부 근거와 치환표는 `spec-docs/upstream/upstream-adapted-divergences.md`의 "문서 사이트 계보 복원" 절에 있다.
  - (ㄱ) `docs/main`·`docs/develop` 본문 커밋은 **cherry-pick이 기본**이다. 본문은 고치지 않는다. 본문의 "Mattermost"는 upstream 출처 지칭이라 원칙 IV 위반이 아니다(`docs/` 안에만 해당, `spec-docs/rebrand.md` 상표 절).
  - (ㄴ) 문서 인프라·설정 커밋(`docs/site` 설정, `.github/workflows/docs-*`, `.github/prompts`, `.github/scripts/docs-ai`, `.gitmodules`)은 **"Mattermost 귀속 저장소·도메인·인프라 값을 okrbest 값으로 치환해 받는다"가 기본 판정**이다. 제외 사유가 아니다. 치환 기준은 위 절의 표다. 자동 트리거는 인프라 확보 전까지 꺼 둔 상태를 유지한다. 제품명·로고·슬로건 같은 보이는 브랜드는 바꾸지 않는다(리브랜딩 별도 과제).
  - (ㄷ) 코드 부분은 다른 계보로 제외하면서 `docs/` 부분만 받을 때, 또는 이미 반영한 커밋에서 버렸던 `docs/` 부분을 나중에 받을 때는 `git diff --binary --full-index <hash>^ <hash> -- docs/ | git apply --index --3way`로 적용하고 트레일러를 **`Upstream-docs: <URL>`**로 쓴다. `Upstream: <URL>`이나 `-x`를 쓰면 `upstream-sync.sh`가 코드까지 반영한 것으로 집계해 제외 목록에서 지운다.
