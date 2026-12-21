# Spec Kit + Superpowers 개발 가이드

**대상 독자:** 이 저장소를 clone해서 기능 개발에 참여하는 팀원.
이 워크플로를 **다른 프로젝트에 이식**하려면 → [WORKFLOW_PORTING_GUIDE.md](WORKFLOW_PORTING_GUIDE.md)

> 예시는 Claude Code(`/speckit-*`) 기준입니다. **Codex CLI**는 접두사만 `$`로
> 바꾸면 전부 동일합니다 (`$speckit-specify …`). **Cursor IDE Agent**는
> `.cursor/skills/`의 동일 스킬을 사용합니다 — 채팅에서 "speckit-specify로
> 명세 작성해줘"처럼 스킬 이름을 언급하면 됩니다.

---

## 1. 두 도구를 왜 함께 쓰나

- **[Spec Kit](https://github.com/github/spec-kit)** — *무엇을·왜* 만들지 정하는 **명세 파이프라인**. 바로 코딩하지 않고 `명세 → 계획 → 작업 → 구현` 순서로 진행. 산출물 `specs/<NNN>/`이 공식 기준 문서(source of truth).
- **[Superpowers](https://github.com/obra/superpowers)** — *어떻게* 만들지 통제하는 **구현 규율**(TDD·검증·디버깅). 구현 단계에서 스킬을 호출해 건다.

> **핵심 개념:** Spec Kit이 **설계도**를 그리고, Superpowers가 **시공 규칙**을 강제합니다. 둘은 겹치지 않고 보완합니다.

| | **Spec Kit** | **Superpowers** |
|---|---|---|
| 담당 | 무엇을·왜 (명세/계획) | 어떻게 (구현 규율) |
| 형태 | 저장소에 커밋된 스킬 (clone하면 있음) | 사용자 전역 플러그인 (각자 설치) |
| 호출 | 수동 `/speckit-*` | `/speckit-implement`의 3-bis 단계가 `Skill`로 호출 |

> ⚠️ **규율은 저절로 걸리지 않습니다.** superpowers가 세션 시작 때 로드하는 스킬은
> `using-superpowers` 하나뿐입니다(Claude Code·Cursor는 SessionStart 훅, Codex는 스킬
> 발견). `test-driven-development` 같은 개별 스킬은 호출해야 지침이 로드됩니다.
> 그래서 `/speckit-implement` 스킬에 호출 단계(3-bis)를 넣어 두었습니다 — 세 surface
> 모두. 사실의 정본은 [constitution 원칙 VII](.specify/memory/constitution.md)입니다.

---

## 2. 시작하기 — clone 후 각자 1회씩 두 가지 설치

**Spec Kit 기본 구성 파일(스캐폴딩)은 이미 저장소에 커밋되어 있습니다** (`.specify/`,
`.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `CLAUDE.md`,
`AGENTS.md`, `.cursor/rules/`) — 프로젝트 쪽 준비는 끝난 상태. 각자 개인
환경에 아래 **두 가지만 1회씩** 설치하면 됩니다.

> **Cursor IDE Agent만 쓰는 경우**: Superpowers 플러그인 설치를 권장합니다(아래
> 표). 설치하지 않아도 같은 구현 규율(TDD·검증·근본 원인 디버깅)이
> `.cursor/rules/okrbest-workflow.mdc`로 적용되지만, 플러그인 스킬보다 지침이 짧습니다.

### 2-1. `specify` CLI (Spec Kit) — 각자 1회

터미널에서 실행합니다. 준비물: [uv](https://docs.astral.sh/uv/), Python 3.11+.

```bash
uv tool install specify-cli --from git+https://github.com/github/spec-kit.git
specify version   # 설치 확인
```

버전 확인·업그레이드 용도의 전역 CLI입니다. CLI 자체는 `specify self upgrade`로
올립니다(`--dry-run`으로 미리 보기). `/speckit-*` 스킬은 저장소에 커밋된 스크립트로
동작하므로, CLI 버전이 저장소 스캐폴딩 버전(`.specify/integration.json`의 `version`)과
달라도 일상 명령은 돌아갑니다.

스캐폴딩 버전 변경은 관리자가 관리합니다. 개인이 임의로 `specify integration upgrade`·
`specify integration install`·`specify init --force`를 실행하지 마세요. 세 명령 모두
구현 배선(`speckit-implement`)과 tasks 템플릿의 검증 과제를 덮어쓸 수 있고,
`integration install`은 경고도 하지 않습니다. 절차는
[WORKFLOW_PORTING_GUIDE.md 8절](WORKFLOW_PORTING_GUIDE.md)에 있습니다.

### 2-2. Superpowers 플러그인 — 각자 1회

에이전트 안에서 입력하는 대화형 명령입니다.

| 환경 | 설치 명령 |
|---|---|
| Claude Code | `/plugin install superpowers@claude-plugins-official` |
| Codex CLI | `/plugins` → `superpowers` 검색 → Install |
| Cursor IDE Agent | 채팅에서 `/add-plugin superpowers` |

설치 후 **새 세션을 시작하거나 `/clear`** 하세요. Claude Code·Cursor는 이때
SessionStart 훅이 걸리고, Codex는 새 세션에서 스킬 목록을 다시 읽습니다.
플러그인을 업데이트한 뒤에도 같습니다.

**확인:** 새 세션에서 `brainstorming`, `test-driven-development` 스킬이 보이면 준비 끝.

화면을 만들거나 고치는 작업을 한다면 디자인 스킬 두 개(`frontend-design`,
`web-design-guidelines`)를 추가로 설치합니다. 선택 사항이며 절차는
[9-2](#9-2-어디에-설치되어-있고-누가-설치하나)에 있습니다.

---

## 3. 기능 개발 흐름 (따라하기)

전체 흐름 한 줄:

```
아이디어 → (0.brainstorming) → 1.specify → 2.clarify → 3.plan → 4.tasks → 5.analyze → 6.implement
              복잡할 때만                    권장                              권장      ← 여기서 구현 규율을 건다
```

**시작 분기 — 아이디어가 얼마나 명확한가?**

- **단순·명확** (설정 변경, 버그픽스, 요구사항이 뻔한 기능) → 0단계 건너뛰고 바로 `1. specify`
- **복잡·막연** (요구사항·설계를 먼저 정리해야 하는 기능) → `0. brainstorming`부터

화면을 만들거나 고치는 작업이라면 [9절](#9-ui-작업에-디자인-스킬을-결합한다)을 함께 봅니다.
분기와 단계 순서는 그대로이고, 단계마다 읽을 디자인 스킬이 더해집니다.

### 0. (복잡할 때만) 아이디어 다듬기 — brainstorming

```
이 기능 brainstorming부터 하자: <아이디어>
```

에이전트는 먼저 프로젝트와 여러분이 가리킨 자료를 읽고, 왜 이 기능이 필요한지부터
묻습니다. 이미 답이 있는 것은 묻지 않습니다. 이어서 구현 방식 두세 가지를 장단점과
함께 내놓고 하나를 추천합니다. 여러분이 고르면 설계 문서
(`docs/superpowers/specs/YYYY-MM-DD-<주제>-design.md`)를 쓰고 승인을 받습니다.

설계 문서가 승인되면 에이전트가 다음 선택지를 제시합니다 — **여러분이 고르면 됩니다**:

> ① `/speckit-specify`로 진행 ② 더 다듬기 ③ 중단/보류

①을 고르면 승인된 설계 문서가 명세의 입력으로 넘어갑니다. superpowers 스킬은 원래
이 자리에서 `writing-plans`를 부르지만, 이 저장소에서는 spec-kit이 계획을 맡으므로
부르지 않습니다. (에이전트가 선택지 없이 `writing-plans`로 가거나 바로 구현을
시작하면 → 8절 문제 해결 참고)

### 1. 명세 작성 — specify

```
/speckit-specify <기능 설명 또는 승인된 설계>
```

→ 기능 브랜치 + `specs/<NNN>-<이름>/spec.md` 생성. User Story(P1/P2/P3),
요구사항(FR-001…), 성공 기준(SC-001…), 품질 체크리스트가 채워집니다.

### 2. (권장) 모호함 해소 — clarify

```
/speckit-clarify
```

→ spec.md의 모호한 부분을 최대 5개 질문으로 정리해 반영. spec에
`[NEEDS CLARIFICATION]`이 남아 있으면 반드시 실행하세요.

### 3. 기술 계획 — plan

```
/speckit-plan server는 Go 1.24 + Makefile, webapp은 React + TypeScript + npm workspaces 스택에 맞춰 작성
```

→ `plan.md`와 설계 문서 생성. [Constitution](.specify/memory/constitution.md) 제약이 자동 반영됩니다.

### 4. 작업 분해 — tasks

```
/speckit-tasks
```

→ 의존성 순서로 정렬된 실행 가능한 `tasks.md` 생성.

### 5. (권장) 일관성 점검 — analyze

```
/speckit-analyze
```

→ spec·plan·tasks 간 불일치를 구현 전에 잡아냅니다.

### 6. 구현 — implement

```
/speckit-implement
```

→ `tasks.md`를 순서대로 구현. 스킬이 **구현 규율 로드(3-bis)** 단계에서 TDD·검증
스킬을 부르고, 그때부터 모든 과제에 증거를 요구합니다 (4절).

---

## 4. 구현 중 무엇을 증거로 남기나

`/speckit-implement`는 문서를 읽은 직후 **구현 규율 로드(3-bis)** 단계를 거칩니다.
거기서 TDD·검증 스킬을 `Skill` 도구로 부르고, 읽은 문서를 아래 표대로 규율로 바꿉니다.
**각 행의 증거가 없으면 그 과제는 완료가 아닙니다.**

| 문서 | 뽑는 것 | 남길 증거 |
|---|---|---|
| tasks.md 테스트 과제 | TDD 대상 | 구현 전 **실패 출력** |
| tasks.md 구현 과제 | 위 실패가 통과로 바뀔 대상 | 같은 테스트의 통과 출력 |
| plan.md Constitution Check | 단계별 게이트 | 게이트 출력 + **기준선 diff** |
| spec.md SC-### | 종단 판정 기준 | 실측값 (추정 금지) |
| quickstart.md | 종단 검증 절차 | 절별 통과·실패 기록 |
| contracts/ | 계약 테스트 대상 | 응답·문턱마다 대응하는 테스트 |

### 규율 스킬은 어디서 오나

| 환경 | 규율의 출처 |
|---|---|
| Claude Code · Codex CLI | superpowers 플러그인. 3-bis에서 `test-driven-development`·`verification-before-completion`을 호출. 예상 밖 실패를 만나면 `systematic-debugging` |
| Cursor IDE Agent | 플러그인을 설치했으면 Claude Code와 같습니다. 설치하지 않았으면 3-bis가 [`.cursor/rules/okrbest-workflow.mdc`](.cursor/rules/okrbest-workflow.mdc)의 구현 규율 절을 다시 읽게 합니다 |

어느 도구를 쓰든 **남겨야 하는 증거는 같습니다**. 도구가 다르다고 기준이 낮아지지
않습니다.

### 세 가지를 기억하세요

- **기준선을 먼저 잰다** — 구현 전에 게이트를 돌려 실패 목록을 저장합니다. 회귀는
  실패 *개수*가 아니라 *목록 diff*로 판정합니다. 이 저장소는 기준선이 깨끗하지 않아서
  개수 비교가 무의미합니다. superpowers TDD 스킬이 "프로젝트 테스트 명령을 돌려 모든
  실패를 이름으로 보고하라"고 할 때, 그 명령은 접촉 패키지 게이트이고 보고는 이
  목록 diff입니다.
- **종단 검증은 게이트와 별개다** — 게이트를 다 통과해도 화면을 조작해야만 드러나는
  결함은 남습니다. `quickstart.md`를 실제 환경에서 훑는 단계가 따로 있습니다.
- **못 돌렸으면 `미실행`으로 적는다** — 환경이 없어 검증을 못 했으면 그렇게 적습니다.
  통과로 적지 않습니다.

에이전트가 이 규율을 건너뛰면 지적하세요 ("테스트 먼저 작성해줘", "기준선 diff
보여줘"). 배선 자체가 빠졌는지는 아래로 확인합니다.

```bash
bash .specify/scripts/bash/check-workflow-wiring.sh
```

---

## 5. 명령 치트시트

| 명령 | 용도 | 언제 |
|---|---|---|
| `/speckit-specify <설명>` | 명세 생성 | 기능 시작 (필수) |
| `/speckit-clarify` | 모호함 해소 | specify 직후 (권장) |
| `/speckit-plan <스택 힌트>` | 기술 계획 | 필수 |
| `/speckit-tasks` | 작업 분해 | 필수 |
| `/speckit-analyze` | 문서 일관성 점검 | implement 전 (권장) |
| `/speckit-implement` | 구현 실행 | 필수 |
| `/speckit-converge` | 코드베이스를 spec·plan·tasks와 대조해 남은 작업을 tasks.md에 덧붙임 | implement 뒤 빠진 것이 의심될 때 (선택) |
| `/speckit-checklist` | 품질 체크리스트 생성 | 필요 시 |
| `/speckit-constitution` | 프로젝트 원칙 편집 | 원칙 변경 시에만 |
| `/speckit-sync` | upstream 커밋 선별 반영 (okrbest 전용 — 상세: 6절) | upstream 동기화 세션 |

명령 뒤에 자연어를 붙이면 그대로 입력으로 전달됩니다. Codex는 `/` 대신 `$`.

---

## 6. upstream 동기화 — `/speckit-sync`

okrbest는 mattermost/mattermost의 **heavily-diverged 포크**라 원본 커밋을
그대로 merge/cherry-pick할 수 없습니다. `/speckit-sync`는 upstream 개선을
"우리 프로젝트의 개선·신규 기능" 개념으로 **오래된 순서대로 한 커밋씩 선별
반영**하고, 어디까지 반영했는지 추적하는 okrbest 전용 스킬입니다.

세 에이전트 모두 지원: Claude Code `/speckit-sync`, Codex `$speckit-sync`,
Cursor는 채팅에서 "speckit-sync 스킬로 upstream 동기화하자" 등으로 호출
(스킬 정의: `.claude/skills/` · `.agents/skills/` · `.cursor/skills/`).

### 6-1. 준비 조건

- git remote `upstream` = `https://github.com/mattermost/mattermost.git`
- 로컬 브랜치 `upstream-master` (upstream/master 추적)
- 미반영 목록(ledger): [spec-docs/upstream/upstream-master-unmerged-commits.md](spec-docs/upstream/upstream-master-unmerged-commits.md)

### 6-2. 사용법

```
/speckit-sync
```

옵션 없이 실행하면 목록을 갱신하고 가장 오래된 미반영 커밋부터 처리를
시작합니다. "5개만 처리하자" 같은 자연어 힌트를 붙일 수 있습니다.

### 6-3. 커밋별 처리 분기

각 upstream 커밋은 **LLM 정밀 분석**(커밋 의도 파악 + 우리 포크의 자체 변경
이력 대조 + 의미 충돌 검토)을 거쳐 넷 중 하나로 처리됩니다:

| 처리 | 조건 | 결과 |
|---|---|---|
| **cherry-pick** | 충돌 없음 + 의미 충돌 없음 | `git cherry-pick -x`로 그대로 반영 |
| **adapt** | 충돌 있으나 간단 (≤5 파일·≤150라인 가이드) | Superpowers 규율로 프로젝트에 맞게 수정 후 새 커밋 |
| **exclude** | 우리가 자체 커밋으로 해당 기능을 변경/제거함 | ledger 부록에 사유 기록, 코드 변경 없음 |
| **spec** | 대규모·큰 영향 (>15 파일, >500라인, DB 마이그레이션, enterprise 등) | 3절의 spec-kit 파이프라인으로 신규 기능처럼 개발 |

**모든 커밋은 처리 전에 상세 보고(커밋 요약·포크와의 관계·선택지별 결과와
장단점·권고와 이유)가 제시되고, 열린 대화로 질문을 해소한 뒤 사용자가 명확히
결정해야 합니다** — 단답 선택 강요·자동 대량 처리는 하지 않습니다.
"추천해줘"는 결정으로 간주하지 않습니다.

### 6-4. 세션 워크플로

```
1. 준비    master 최신화 → sync/upstream-YYYYMMDD 브랜치 생성 → 목록 갱신·요약
2. 루프    오래된 순으로 한 커밋씩: 신호 수집 → LLM 분석 → 권고 제시
           → 사용자 승인 → 실행(cherry-pick/adapt/exclude/spec) → 목록 갱신
3. 마감    변경 패키지 품질 게이트(make check-style / npm run check 등)
           → ledger 커밋(SYNC_BASE_BRANCH=HEAD) → gh pr create → gh pr merge --rebase
```

sync 세션 중에는 반영 커밋마다 커밋이 만들어집니다(워크플로 자체가 커밋 단위).

### 6-5. 추적 원리 — 별도 상태 파일 없음

- **반영 기록 = 커밋 본문**: cherry-pick/adapt 커밋 본문의
  `(cherry picked from commit <hash>)` / `Upstream: <GitHub 링크>` 참조가 기록.
- **제외/spec 기록 = ledger 부록**: 문서 하단 "제외된 커밋"·"spec 전환 커밋" 표.
- 목록 갱신 시 `git log master..upstream-master`에서 위 기록들을 **차감**해
  미반영 목록을 재생성 — 반영하면 목록에서 자동으로 사라지고 헤더의
  "마지막 반영 커밋"이 전진합니다.

### 6-6. 도우미 스크립트 (직접 실행 가능)

`.specify/scripts/bash/upstream-sync.sh`:

| 서브커맨드 | 용도 |
|---|---|
| `update` | fetch + 차감 규칙으로 미반영 목록 재생성 |
| `status` | 남은 개수·마지막 반영 커밋·부록 집계 |
| `next [n]` | 오래된 순 앞 n개 출력 (기본 1) |
| `signals <hash>` | 판단 재료: 충돌 예측(merge-tree)·규모·부재 경로·보호 경로·포크 자체 변경 이력 |
| `exclude <hash> <사유>` | 제외 부록 기록 후 목록 갱신 |
| `to-spec <hash> <specID>` | spec 전환 부록 기록 후 목록 갱신 |

### 6-7. 주의

- 오래된 순서를 건너뛰고 최신 커밋을 먼저 반영하지 않습니다 (의존성 붕괴).
- Translations(Weblate) 커밋은 우리 `ko.json` 변경과 상시 충돌 — adapt 시
  우리 문자열 보존.
- 리브랜드(O'talk) 문자열과 Mattermost copyright 헤더는 보존. 반영 뒤 `node i18n/scripts/check_rebrand.mjs`로 확인
  (constitution 원칙 IV).

---

## 7. 결과물과 커밋 정책

| 경로 | 용도 | git |
|---|---|---|
| `specs/<NNN-기능>/` | spec·plan·tasks 등 명세 문서 (**공식 기준**) | 커밋 |
| `.specify/` | constitution·템플릿·스크립트 | 커밋 |
| `.specify/okrbest-preset/` | 구현 배선(`speckit-implement` Outline)과 tasks 템플릿 커스터마이즈의 **원본**. 고친 뒤 `bash .specify/scripts/bash/reinstall-okrbest-preset.sh`로 다시 설치한다 | 커밋 |
| `.claude/skills/speckit-*` · `.agents/skills/speckit-*` · `.cursor/skills/speckit-*` | spec-kit이 생성한 스킬. **직접 고치지 않는다** — 업그레이드 때 덮어써진다. 커스터마이즈는 preset 원본에서 | 커밋 |
| `.claude/skills/ui-ux-pro-max` · `.agents/skills/ui-ux-pro-max` · `.cursor/skills/ui-ux-pro-max` | `uipro`가 생성한 디자인 검색 스킬(9절). **직접 고치지 않는다** — 갱신은 `uipro update`로 세 곳을 함께 한다 | 커밋 |
| `CLAUDE.md` / `AGENTS.md` / `.cursor/rules/*.mdc` | 에이전트 컨텍스트 | 커밋 |
| `specs/<NNN-기능>/ui-design.md` | 화면 설계가 길 때 두는 참고 자료(9-5). 실행 상태는 `tasks.md`에만 둔다 | 커밋 |
| `spec-docs/` | 가이드·계획서·upstream sync 장부(`upstream/`·`guides/`·`feat-plan/`) | 커밋 |
| `docs/superpowers/` | brainstorming 설계 문서(`specs/…-design.md`). 스킬은 커밋하라고 하지만 이 저장소에서는 `/speckit-specify` 입력용 임시 문서다 | .gitignore |
| `.superpowers/` | brainstorming 시각 도구 화면·작업 공간 | .gitignore |
| `.worktrees/` | 격리 워크스페이스 | .gitignore |
| `.claude/settings.local.json` | 개인 권한 설정 | 커밋 안 함 |

`.specify/`에 자격증명·비밀값 금지.

**명세 문서 언어와 문체:** `specs/` 문서는 **한국어**로 작성합니다. 코드 식별자,
파일 경로, FR/SC 식별자, BDD 키워드(Given/When/Then)는 원형 유지. 언어만 정하면
절반입니다 — 번역투·명사화·관형절 소제목을 막는 문체 규칙이 함께 걸립니다.
정본: [constitution 원칙 VIII](.specify/memory/constitution.md).

**프로젝트 규칙 (Constitution 요약):** ① 패키지별 품질 게이트 + **그 출력을 완료
근거로 제시** (server: `make check-style` + `make test-server`, webapp:
`npm run check` + `npm run check-types` + `npm run test`) ② webapp은 npm workspaces
전용 ③ **실패를 본 테스트만 인정** ④ 라이선스·리브랜드 충실성
(`spec-docs/rebrand.md`) ⑤ i18n `en.json`+`ko.json` 동기화 ⑥ 작업당 브랜치(구현
시작 전 생성) + Conventional Commits + PR (rebase 전용) ⑦ Spec 주도 워크플로 —
구현 규율은 호출해야 걸린다 ⑧ 명세 문서 언어와 문체.
전문: [constitution.md](.specify/memory/constitution.md)

---

## 8. 문제 해결

| 증상 | 해결 |
|---|---|
| Superpowers 스킬이 안 보임 | 설치 후 새 세션/`/clear` 했는지 확인. 그래도 안 되면 재설치 (`/plugin`·`/plugins`) |
| brainstorming이 설계 승인 뒤 선택지 없이 `writing-plans`를 부름 | 스킬의 HARD-GATE가 그렇게 지시합니다. "멈추고, 승인된 설계로 `/speckit-specify` 실행해줘"라고 지시. CLAUDE.md 핸드오프 규칙이 스킬 기본 동작보다 우선 |
| brainstorming이 "바로 하면 되는 작업"이라며 명세 없이 구현을 시작함 | 기능·API 변경이면 멈추고 `/speckit-specify`로 갑니다. 작은 수정이면 브랜치부터 만들었는지 확인 |
| brainstorming 설계 문서가 커밋되려 함 | 스킬은 커밋하라고 하지만 `docs/superpowers/`는 .gitignore 대상입니다. 공식 기준 문서는 `specs/<NNN>/spec.md` — 커밋 대상에서 제외 지시 |
| 규율이 왜 안 걸렸는지 세션을 되짚고 싶음 | superpowers `diagnosing-superpowers` 스킬에 "이 세션에서 superpowers가 왜 그렇게 동작했는지 찾아줘"라고 요청. 대화 기록을 읽고 근거를 `path:line`으로 보고합니다 |
| spec에 `[NEEDS CLARIFICATION]`이 남음 | `/speckit-clarify` 실행 |
| Codex에서 명령이 안 먹음 | 접두사 `$` 확인 (`$speckit-specify`) |
| implement 중 TDD·검증이 안 지켜짐 | 배선이 빠졌는지 먼저 봅니다. `bash .specify/scripts/bash/check-workflow-wiring.sh` |
| 게이트를 통과했는데 결함이 남음 | 종단 검증을 건너뛴 것. `quickstart.md`를 실제 환경에서 훑습니다 (4절) |
| 테스트를 썼는데 아무것도 못 잡음 | 구현 후에 써서 첫 실행부터 통과한 것. 되돌려 실패를 확인하거나 `미검증`으로 표시 |
| 에이전트마다 SPECKIT 블록 내용이 다름 | agent-context 확장이 `/speckit-specify`·`/speckit-plan` 뒤 세 파일을 갱신합니다(`.specify/extensions/agent-context/agent-context-config.yml`의 `context_files`). 수동 갱신은 `/speckit-agent-context-update` |
| `speckit-implement` 스킬을 고쳤는데 사라짐 | 생성된 스킬을 직접 고쳤다. `.specify/okrbest-preset/`을 고치고 `bash .specify/scripts/bash/reinstall-okrbest-preset.sh`로 다시 설치합니다 |
| 디자인 스킬(`frontend-design`·`web-design-guidelines`)이 안 보임 | 각자 설치하는 스킬입니다. [9-2](#9-2-어디에-설치되어-있고-누가-설치하나)의 명령으로 설치하고 새 세션을 엽니다. 없이 진행했다면 동등한 검토로 대체한 사실을 기록합니다 |
| 저장소의 `ui-ux-pro-max`를 갱신했는데 내 환경의 검색 결과가 팀원과 다름 | 개인 홈의 사본이 예전 판으로 남아 먼저 읽힌 것. `bash .specify/scripts/bash/check-design-skills.sh`가 안내하는 `uipro update --global` 명령으로 맞춥니다 |
| 에이전트가 `~/.claude/skills/ui-ux-pro-max/…`의 검색 스크립트를 실행함 | 개인 홈에 같은 이름의 사본이 있어 그쪽이 읽힌 것. "저장소 경로의 search.py로 실행해줘"라고 지시합니다. 정리 방법은 [9-2](#9-2-어디에-설치되어-있고-누가-설치하나) |
| 스킬이 없는데 에이전트가 설치 안내 없이 UI 작업을 진행함 | "디자인 스킬 설치 상태부터 확인해줘"라고 지시합니다. 에이전트 파일의 "UI 작업" 규칙이 UI 작업 시작 시점의 확인을 요구합니다 |
| 에이전트가 단순 UI 버그에서 색·글꼴을 새로 정하거나 화면 전체를 다시 설계함 | 범위를 벗어난 것. "기존 토큰을 유지하고 이 버그만 고쳐줘"라고 지시합니다. 요청별 적용 범위는 [9-3](#9-3-요청에-맞춰-고른다) |
| `web-design-guidelines` 검토가 깨끗한데 화면이 깨짐 | 코드 리뷰는 실행 검증이 아닙니다. 브라우저에서 화면·키보드 동작을 따로 확인합니다 ([9-7](#9-7-코드-검토와-실행-검증은-다르다)) |
| Spec Kit 버전 확인 | `specify version` |
| Spec Kit 업그레이드 | 관리자가 수행. 먼저 `specify integration status`(읽기 전용)로 수정된 관리 파일을 봅니다. ⚠️ `integration upgrade --force`·`integration install`·`init --force`는 구현 배선과 tasks 템플릿을 덮어씁니다. constitution과 `specs/`는 보존됩니다(1.4.5 기준). 절차: [WORKFLOW_PORTING_GUIDE.md 8절](WORKFLOW_PORTING_GUIDE.md) |
| Superpowers 업데이트 뒤 동작이 달라짐 | 새 세션/`/clear` 후 설치본의 `RELEASE-NOTES.md`를 읽고 배선 검사를 돌립니다. 절차: [WORKFLOW_PORTING_GUIDE.md 8절](WORKFLOW_PORTING_GUIDE.md) |

- 설치본 확인: Spec Kit `specify version`, Superpowers
  `~/.claude/plugins/cache/claude-plugins-official/superpowers/<버전>/`
- 원본 도구 로컬 체크아웃(관리자용): Spec Kit `/home/sdh/dev-tools/spec-kit`,
  Superpowers `/home/sdh/dev-tools/superpowers`. 설치본보다 오래됐을 수 있으니
  버전을 대조하고 씁니다.
- 처음부터 설치·다른 프로젝트 적용: [WORKFLOW_PORTING_GUIDE.md](WORKFLOW_PORTING_GUIDE.md)

---

## 9. UI 작업에 디자인 스킬을 결합한다

화면을 만들거나 고칠 때는 `ui-ux-pro-max`로 필요한 UX 규칙을 찾고,
`frontend-design`으로 화면의 시각적 방향을 정합니다. 구현 뒤에는
`web-design-guidelines`로 코드를 검토하고 실제 브라우저에서 확인합니다.

이 절은 UI 작업에만 적용하는 운영 가이드입니다. 요청 분류, 단계 순서, 증거
규칙(3·4절)은 그대로입니다. 디자인 스킬을 불렀다고 구현을 바로 시작하지 않습니다.
원본은 [spec-workflow 13 UI 디자인 스킬 결합](https://github.com/okrbest/spec-workflow/blob/main/docs/13-ui-design-workflow.md)이고,
여기에는 이 저장소의 경로와 설치 방식에 맞춘 내용을 적었습니다.

> ⚠️ **세 스킬은 호출해야 읽힙니다.** 설치되어 있다는 사실만으로는 적용되지 않습니다.
> 이미 정한 디자인을 과제마다 다시 만들지도 않습니다 — 필요할 때만 읽습니다.

### 9-1. 세 스킬은 무엇을 맡나

| 스킬 | 주 역할 | 언제 부르나 | 반복을 줄이는 기준 |
|---|---|---|---|
| [ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) | 제품·플랫폼에 맞는 UX 규칙, 색상·글꼴·차트·스택 지침을 검색한다 | 새 디자인 방향을 검토하거나 특정 상호작용의 근거가 필요할 때 | 기존 토큰이 있으면 재사용한다. 국소 문제는 해당 도메인만 검색한다 |
| [frontend-design](https://github.com/anthropics/skills/blob/main/skills/frontend-design/SKILL.md) | 실제 콘텐츠를 바탕으로 정보 위계·글꼴·색상·레이아웃을 구체화한다 | 새 화면이나 시각적 재설계의 방향을 정할 때 | 확정한 토큰·레이아웃을 구현 입력으로 넘긴다. 단순 버그에서 스타일을 다시 정하지 않는다 |
| [web-design-guidelines](https://github.com/vercel-labs/agent-skills/blob/main/skills/web-design-guidelines/SKILL.md) | UI 코드의 접근성·입력·포커스·반응형 문제를 검토한다 | 한 사용자 흐름의 구현이 끝났거나 UI 리뷰를 요청받았을 때 | 변경 파일과 관련 공통 컴포넌트를 지정한다. 수정 뒤 영향받는 항목만 다시 본다 |

스킬의 검색 결과와 미적 권고는 설계 재료입니다. 사용자 요구와 constitution을
덮어쓰는 새 요구사항이 아닙니다.

### 9-2. 어디에 설치되어 있고 누가 설치하나

| 스킬 | 설치 범위 | 기준 판 (2026-12-02 확인) | 경로 |
|---|---|---|---|
| `ui-ux-pro-max` | 저장소에 커밋 (clone하면 있음) | `ui-ux-pro-max-cli` 2.15.0 | `.claude/skills/` · `.agents/skills/` · `.cursor/skills/` |
| `frontend-design` | 각자 1회 설치 | `anthropics/skills` (폴더 해시 `d79e2a5`) | 설치할 때 고른 범위 |
| `web-design-guidelines` | 각자 1회 설치 | `vercel-labs/agent-skills` 1.1.0 (규칙 스냅샷 `434b7f9`) | 설치할 때 고른 범위 |

각자 설치하는 두 스킬은 터미널에서 다음 명령으로 설치합니다
([Skills CLI](https://github.com/vercel-labs/skills) 1.9.1에서 확인).

```bash
npx skills add anthropics/skills --skill frontend-design -g -a claude-code codex cursor -y
npx skills add vercel-labs/agent-skills --skill web-design-guidelines -g -a claude-code codex cursor -y
```

- `-g`는 개인 홈 디렉터리에 설치합니다. 저장소에는 파일이 생기지 않습니다.
- `-a claude-code codex cursor`는 세 에이전트에 한 번에 설치합니다. 원본은
  `~/.agents/skills/`에 놓이고(Codex·Cursor가 읽는 위치), Claude Code용으로
  `~/.claude/skills/`에 심볼릭 링크가 생깁니다.
- `-y`는 확인 질문을 건너뜁니다. 범위와 에이전트를 직접 고르려면 `-g -a … -y`를
  빼고 실행합니다.

**빠지거나 어긋난 것은 에이전트가 안내합니다.** UI 작업을 시작할 때 에이전트는
아래 검사를 실행하고 자신의 스킬 목록도 확인합니다(`CLAUDE.md`·`AGENTS.md`·
`.cursor/rules/`의 "UI 작업" 규칙). 직접 실행해도 됩니다.

```bash
bash .specify/scripts/bash/check-design-skills.sh
```

| 검사 | 어긋났을 때 안내하는 것 |
|---|---|
| 저장소에 커밋된 `ui-ux-pro-max`가 세 surface에 있나 | 체크아웃 상태 확인 |
| 각자 설치하는 두 스킬이 개인 홈에 있나 | 위의 `npx skills add` 명령 |
| 개인 홈에도 설치한 uipro 스킬 사본이 저장소 판과 같은가 | `uipro update --ai <에이전트> --global` |

안내가 나오면 에이전트는 작업을 이어가기 전에 해당 항목과 명령을 알리고 실행할지
묻습니다. 동의하면 대신 실행할 수 있고, 설치·갱신한 스킬은 새 세션부터 읽힙니다.
하지 않기로 하면 그대로 진행하되 그 사실을 결과에 적습니다. 이 검사는 알려진 경로만
보고 아무것도 고치지 않습니다. 종료 코드는 조치할 것이 없으면 0, 안내가 있으면 1입니다.

설치 후 새 세션에서 실제로 읽히는지 확인합니다. 한 에이전트에 설치한 스킬을 다른
에이전트도 읽는다고 가정하지 않습니다.

```text
파일을 수정하거나 스크립트를 실행하지 말고 frontend-design, ui-ux-pro-max,
web-design-guidelines의 발견 여부와 실제 경로를 알려 줘.
발견한 SKILL.md를 읽고 각 스킬의 역할을 한 줄씩 설명해 줘.
이름이 겹치는 사본이 있으면 원본과 현재 선택한 경로를 알려 줘.
```

- `ui-ux-pro-max`를 개인 홈에도 설치했다면(`uipro init --global`) 같은 이름의
  사본이 둘이 됩니다. Claude Code는 이름이 같으면 개인 사본을 프로젝트 사본보다
  먼저 읽습니다([문서](https://code.claude.com/docs/en/skills), 2026-12-02 실측과
  일치). 개인 사본의 `SKILL.md`는 `~/.claude/skills/…` 경로의 검색 스크립트를
  안내하므로, 그대로 두면 팀과 다른 판의 데이터를 쓸 수 있습니다.
  - 이 저장소에서는 검색을 **항상 저장소 경로로** 실행합니다(9-6). 에이전트 파일의
    "UI 작업" 규칙이 이를 요구합니다.
  - `uipro init --global`은 동반 스킬(`design`·`brand`·`ui-styling` 등)까지 7개를
    설치하므로 7개 모두 개인 사본이 읽힙니다.
  - 개인 사본을 유지한다면 저장소 판이 바뀔 때 함께 맞춥니다. 위 검사가 판이
    다른 사본을 찾아 `npm install -g ui-ux-pro-max-cli@latest && uipro update --ai
    claude --global`을 안내합니다. 맞춘 뒤에도 다르면 저장소 사본이 뒤처진 것이므로
    관리자에게 알립니다.
  - 다른 프로젝트에서 쓰지 않는다면 `uipro uninstall --ai claude --global`로 지우는
    편이 단순합니다(7개만 지우고 다른 개인 스킬은 남깁니다).
- `ui-ux-pro-max`의 갱신은 관리자가 합니다. `uipro update --ai claude`,
  `--ai cursor`, `--ai codex`를 모두 실행해 세 사본을 같은 판으로 맞춥니다. 갱신
  PR에는 "개인 홈에 사본이 있는 팀원은 `check-design-skills.sh`를 다시 실행한다"는
  안내를 적습니다.
- `web-design-guidelines`는 동봉된 `references/command.md`를 읽습니다. 리뷰마다
  네트워크에서 규칙을 받지 않습니다.
- `check-workflow-wiring.sh`는 이 세 스킬의 설치·실행을 검사하지 않습니다. 개인
  환경은 `check-design-skills.sh`가 봅니다. 두 검사의 통과와 위의 로드 확인을
  구분해서 기록합니다.

### 9-3. 요청에 맞춰 고른다

| 요청 | 적용 순서 | 하지 않는 일 |
|---|---|---|
| 제품의 새 시각적 방향·전면 개편 | 기존 자산 확인 → `ui-ux-pro-max` 설계 후보 → `frontend-design` 구체화 → spec-kit → 구현·검토 | 근거 없는 기본 테마 적용 |
| 기존 제품의 새 화면 | 기존 토큰·컴포넌트 확인 → 필요한 UX 검색 → `frontend-design`으로 미정인 화면 구성 결정 → 구현·검토 | 제품 전체 디자인 시스템 재생성 |
| 특정 입력·포커스·줄바꿈 버그 | 기대 동작·원인 확인 → 필요한 UX·스택 검색 → 회귀 테스트와 수정 → 관련 규칙 검토 | 새 색상·글꼴 선정, 화면 전체 재설계 |
| UI 검토만 요청 | `web-design-guidelines` → 필요하면 UX 근거 검색·브라우저 확인 → 발견 사항 보고 | 요청하지 않은 수정 |
| UI와 무관한 서버·문서 작업 | 기존 흐름 | 세 스킬 로드 |

새 상호작용이나 수용 기준을 정해야 하면 3절의 전체 흐름으로 갑니다. 기존 기준을
복원하는 국소 버그는 브랜치를 만든 뒤 `systematic-debugging`·TDD로 처리합니다.

### 9-4. 단계마다 무엇을 남기나

| 단계 | UI 작업 | 다음 단계에 남길 결과 |
|---|---|---|
| brainstorming | 사용자·주요 과업·실제 콘텐츠·기존 디자인을 확인한다. 필요한 UX 근거를 찾고 시각적 대안을 좁힌다 | 대상 화면, 상태·흐름, 채택한 방향과 이유, 미정 사항 |
| specify / clarify | 사용자가 할 수 있어야 할 행동과 화면 상태를 정의한다 | `spec.md`의 사용자 시나리오·FR·측정 가능한 SC. CSS 값과 라이브러리 선정은 plan으로 넘긴다 |
| plan | `frontend-design`으로 시각적 결정을 구체화한다. `ui-ux-pro-max`는 빠진 UX·스택 지침만 보완한다 | `plan.md`의 토큰·컴포넌트 재사용, 레이아웃·반응형·포커스·상태 설계와 근거 경로 |
| tasks / analyze | 구현·동작 테스트·UI 리뷰·브라우저 검증 과제를 나누고 선후 관계를 확인한다 | `tasks.md`의 과제 ID, 대상 파일, 검증 방법과 FR/SC 연결 |
| implement | 승인된 설계와 기존 토큰으로 구현한다. 동작 변경에는 TDD를 적용한다 | 구현 코드, 테스트 실패·통과 출력, 설계에서 벗어난 사항 |
| 리뷰·완료 전 검증 | `web-design-guidelines`로 변경 코드를 검토한다. 브라우저에서 화면과 상호작용을 확인한다 | 발견 사항·조치·재검사 기록, 실제 실행 결과와 SC 실측값 |
| converge | 미충족 요구와 검증 누락을 확인한다 | 남은 일은 기존 `tasks.md`에 덧붙인다 |

- brainstorming에서 방향을 정했다면 plan에서 같은 대안을 다시 만들지 않습니다.
- `frontend-design`의 내부 계획·구현 절차는 현재 spec-kit 단계 안에서 수행합니다.
  `writing-plans`를 부르거나 두 번째 `tasks.md`를 만들지 않습니다.
- brainstorming → `/speckit-specify` 전환의 사용자 선택 단계(3절 0단계)는 UI
  작업에서도 유지합니다.

### 9-5. 설계 정본은 하나로 둔다

새 값을 정하기 전에 이 저장소의 기존 자산을 먼저 읽고 `plan.md`에서 참조합니다.

| 자산 | 경로 |
|---|---|
| 길이 토큰(간격·아이콘·버튼 타깃·행 높이)과 선택 절차 | `webapp/channels/src/sass/okrbest/_tokens.scss`, [specs/019-slack-layout-tokens/usage-guide.md](specs/019-slack-layout-tokens/usage-guide.md) |
| 색·글꼴 체계 | [specs/014-slack-design-benchmark/](specs/014-slack-design-benchmark/), `webapp/channels/src/sass/base/_css_variables.scss`, `_typography.scss` |
| okrbest 재정의 | `webapp/channels/src/sass/okrbest/_overrides.scss` |
| 공통 컴포넌트 | `webapp/platform/components/`, `webapp/platform/shared/src/components/` |
| 브랜드·문구 규칙 | [spec-docs/rebrand.md](spec-docs/rebrand.md) (constitution 원칙 IV), `en.json`·`ko.json` 동기화 (원칙 V) |

- 업무용 화면에서는 정보 밀도와 반복 작업의 효율을 우선합니다. 기존 글꼴이나
  구성을 단지 흔하다는 이유로 교체하지 않습니다. 랜딩 페이지의 장식·동작을
  채널·관리자 화면에 그대로 적용하지 않습니다.
- 한국어 글꼴 지원, 긴 번역문, 숫자·날짜 표시는 실제 콘텐츠로 확인합니다.
- 세부 설계가 길면 `specs/<NNN-기능>/ui-design.md`에 두고 `plan.md`에서
  연결합니다. 이 파일은 설계 참고 자료이며 실행 상태는 `tasks.md`에만 둡니다.
  적을 내용: 대상 사용자·과업·화면, 재사용할 토큰·컴포넌트와 새로 정할 부분,
  정보 위계·레이아웃·반응형 전환, 화면에 필요한 상태(loading·empty·error·disabled
  등), 키보드 이동·포커스·레이블, 검증할 시나리오와 FR/SC.
- 같은 토큰 값을 `ui-design.md`에 다시 복사하지 않습니다. 정본 경로를 가리킵니다.
- `ui-ux-pro-max --persist`는 기본으로 실행하지 않습니다. 저장소에
  `design-system/` 디렉터리를 만들기 때문에, 검색 출력을 검토하고 팀이 합의한
  뒤에만 저장합니다.
- 규칙이 충돌하면 제품 요구·플랫폼·접근성 목표를 확인해 결정합니다. 미적 권고로
  기능이나 접근성 기준을 낮추지 않습니다.

### 9-6. 검색은 한 번에 한 목적만 넣는다

새 방향이 필요하면 `--design-system`, 국소 문제면 `--domain`, 구현 방식이 필요하면
`--stack react`를 고릅니다. 준비물은 Python 3뿐이고 스크립트는 네트워크를 쓰지
않습니다. Codex·Cursor에서는 경로의 `.claude`를 `.agents`·`.cursor`로 바꿉니다.
읽힌 `SKILL.md`가 `~/` 아래 경로를 안내하더라도 아래처럼 저장소 경로로 실행합니다.

```bash
UI_SKILL=.claude/skills/ui-ux-pro-max/scripts/search.py

# 입력 오류 안내처럼 특정 상호작용의 근거가 필요할 때
python3 "$UI_SKILL" "error summary validation" --domain ux

# React 구현 지침이 추가로 필요할 때
python3 "$UI_SKILL" "form error focus" --stack react

# 제품 전체의 새 방향이 필요할 때만 실행한다
python3 "$UI_SKILL" "team messaging workspace" --design-system
```

검색 결과가 실제 문제와 관련 있는지 확인합니다. 빗나가면 질의를 좁혀 한 번 더
검색하고, 그래도 맞지 않으면 "확인한 근거 없음"으로 적어 일반 지침과 구분합니다.
관련 없는 검색 결과를 설계 문서에 넣지 않습니다. 다른 세션이나 실행자에게는 대상
과제, 설계 정본 경로, 관련 파일, 적용할 규칙과 검증 방법만 넘깁니다.

### 9-7. 코드 검토와 실행 검증은 다르다

`web-design-guidelines`는 코드 리뷰입니다. 결과가 깨끗해도 브라우저의 화면·키보드
동작이나 접근성 목표를 충족했다는 뜻은 아닙니다. 4절의 증거 규칙이 그대로 걸립니다.

1. 구현 전 기준선과 비교해 기존 문제와 새 문제를 구분합니다. `file:line`, 재현
   조건, 적용 규칙을 남깁니다.
2. 기능·접근성을 막는 문제를 해결합니다. 제품에 맞지 않는 권고는 이유를 적어
   구분합니다. 규칙을 무조건 코드로 옮기지 않습니다.
3. 접촉 패키지 게이트(`npm run check`·`npm run check-types`·`npm run test`)를
   돌리고 기준선 대비 실패 목록 diff를 봅니다.
4. 브라우저에서 실제 콘텐츠로 확인합니다. 긴 한국어·URL, 빈 데이터, 로딩·오류
   상태, 키보드 이동·포커스 복귀, 지원 테마와 화면 크기를 해당 범위에서 점검합니다.
   새 섹션을 넣었다면 부모 컨테이너의 레이아웃이 깨지지 않았는지도 봅니다.
5. 스크린샷에는 화면·상태·viewport·테마를 표시합니다. 자동 접근성 검사, 수동
   키보드 확인, 스크린리더 확인은 각각 실행 여부와 결과를 적습니다.
6. 실행하지 못한 브라우저·보조 기술 검사는 `미실행`으로 적습니다. 통과로 적지
   않습니다.

스크린샷만으로 입력·포커스 동작을 검증할 수 없고, 정적 리뷰만으로 접근성 준수를
선언할 수 없습니다. 리뷰 범위는 변경 파일에서 시작하되 공통 토큰·컴포넌트를
바꿨다면 대표 사용 화면까지 넓힙니다.

### 9-8. 이렇게 요청한다

```text
# plan 단계
/speckit-plan 기존 디자인 토큰과 컴포넌트를 먼저 확인해 줘.
ui-ux-pro-max로 빠진 UX 근거만 검색하고, frontend-design으로 이번 화면의
정보 위계와 레이아웃을 구체화해 plan.md에 연결해 줘. 아직 구현하지 마.

# 구현 뒤 리뷰
web-design-guidelines로 이번 과제에서 변경한 UI 파일과 관련 공통 컴포넌트를
검토해 줘. file:line 발견 사항과 기존 문제·새 문제를 구분해 줘. 코드는 수정하지 마.
브라우저 검증이 필요한 항목은 따로 적어 줘.
```

Codex는 `$speckit-plan`, `$ui-ux-pro-max`처럼 `$`를 붙입니다. Cursor는 채팅에서
스킬 이름을 언급합니다.

### 9-9. 도입 상태

2026-12-02에 이 절을 도입했습니다. 현재는 **설치 확인만 마친 상태**입니다.
대표 UI 과제 하나에서 스킬 로드 → 설계 참조 → 코드 리뷰 → 브라우저 확인 → 검증
기록까지 실주행한 뒤 이 문장을 고칩니다. 스킬을 갱신하면 `SKILL.md`·참조 파일·검색
옵션의 diff를 확인하고, 이 절의 기준 판과 명령이 실제와 맞는지 다시 봅니다.
