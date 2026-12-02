<!-- SPECKIT START -->
For additional context about technologies to be used, project structure,
shell commands, and other important information, read the current plan
at specs/034-unbundle-forked-plugins/plan.md
<!-- SPECKIT END -->

## Workflow

This repository combines **spec-kit** (specification pipeline) and **superpowers**
(implementation discipline). spec-kit owns the spec/plan artifacts under `specs/`
(`$speckit-specify`, `$speckit-plan`, `$speckit-tasks`); superpowers governs
implementation — test-driven development, verification-before-completion, and
root-cause debugging. See [SPEC_KIT_GUIDE.md](SPEC_KIT_GUIDE.md) for the role
split and combined workflow. Project rules live in
`.specify/memory/constitution.md`.

**이 규율은 자동 적용되지 않는다.** Codex에는 superpowers SessionStart 훅이 없고,
스킬 발견으로 `using-superpowers` 하나만 로드된다. 개별 스킬은 이름으로 호출해야
지침이 로드되며, 호출 지점은
`$speckit-implement`의 구현 규율 로드(3-bis) 단계다. 사실의 정본은
[constitution 원칙 VII](.specify/memory/constitution.md). 배선 확인은
`bash .specify/scripts/bash/check-workflow-wiring.sh`.
배선 원본은 spec-kit preset `.specify/okrbest-preset/`이다. 생성된 `speckit-*` 스킬
파일은 직접 고치지 않는다(업그레이드 때 덮어써진다).

구현 중 남길 증거 — 테스트 과제는 **구현 전 실패 출력**, 게이트는 **기준선 대비 실패
목록 diff**, 종단 판정은 quickstart.md 실주행과 SC-### 실측값. 증거가 없으면 완료가
아니다 (원칙 I·III).

**코드 변경은 작업 브랜치를 먼저 만들고 시작한다 (원칙 VI).** 버그 수정처럼 spec
파이프라인을 타지 않는 작업도 같다 — systematic-debugging·TDD로 들어가기 전에
브랜치부터 만든다. `master` 체크아웃 위에서 편집하지 않으며, 병합은 PR 경유
rebase merge 전용이다.

Upstream(mattermost/mattermost) 커밋 선별 반영은 `$speckit-sync`를 사용한다.
미반영 목록(ledger)은 `spec-docs/upstream/upstream-master-unmerged-commits.md`.

## Brainstorming → $speckit-specify 핸드오프

기능 작업은 **복잡도로 분기**한다.

- **단순/명확**: 브레인스토밍 없이 바로 `$speckit-specify`.
- **복잡**: superpowers `brainstorming`으로 의도·요구사항·설계를 정리한 뒤 `$speckit-specify`로 넘긴다.

**핵심 규칙 — brainstorming → speckit 전환은 반드시 "명시적 사용자 선택 단계"를 거친다.**

- brainstorming을 자동 종료하거나 건너뛰지 않는다. 사용자가 넘기라고 하기 전엔 speckit으로 진입 금지.
- 설계가 정리되면 전환을 눈에 보이게 제시하고 사용자가 고른다:
  ① `$speckit-specify`로 진행  ② 더 다듬기  ③ 중단/보류.
- 핸드오프 시점과 넘길 내용(정리된 설계)을 사용자가 확인한 뒤 결정한다.

**이 규칙은 superpowers `brainstorming`의 기본 동작보다 우선한다** (정본: constitution 원칙 VII).

- 설계 문서가 승인돼도 `writing-plans`를 부르지 않는다. 스킬의 HARD-GATE가
  "`writing-plans`만 부른다"고 지시해도 위 선택 단계로 간다. `executing-plans`·
  `subagent-driven-development`도 쓰지 않는다. 계획·작업·구현은 `$speckit-plan`·
  `$speckit-tasks`·`$speckit-implement`가 맡는다.
- brainstorming이 "바로 하면 되는 작업"으로 판정해도 기능·API 변경이면
  `$speckit-specify`로 간다. 작은 수정이면 브랜치부터 만든다.
- 설계 문서는 `docs/superpowers/specs/`에 쓰되 커밋하지 않는다(.gitignore).
  `$speckit-specify`를 부를 때 그 파일 경로를 입력으로 넘긴다.

## UI 작업

화면을 만들거나 고치는 작업에는 디자인 스킬 세 개를 함께 쓴다. 역할·설치·단계별
연결은 [SPEC_KIT_GUIDE.md 9절](SPEC_KIT_GUIDE.md#9-ui-작업에-디자인-스킬을-결합한다)에 있다.

- UI 변경도 위의 복잡도 분기와 spec-kit·superpowers 흐름을 따른다. 디자인 스킬을
  불렀다고 구현을 바로 시작하지 않는다.
- 기존 토큰·컴포넌트를 먼저 읽는다(`webapp/channels/src/sass/okrbest/_tokens.scss`,
  `specs/019-slack-layout-tokens/usage-guide.md`). 새 UX 근거가 필요하면
  `ui-ux-pro-max`의 관련 검색만 실행한다.
- 새 화면·시각적 재설계에는 `frontend-design`을 읽고 현재 단계에서 설계를 정리한다.
  확정한 설계는 plan.md에서 연결하고, 구현·완료 상태는 tasks.md에서만 관리한다.
- 구현한 사용자 흐름은 `web-design-guidelines`로 변경 파일과 관련 공통 컴포넌트를
  검토한다. 브라우저 확인과 동작 테스트 결과를 별도로 기록한다.
- **세 스킬은 호출해야 읽힌다.** 사용한 스킬·설계 경로·검토 범위·실행 결과·미검증
  항목을 남긴다. 확인하지 않은 항목은 통과로 표시하지 않는다.

**UI 작업을 시작할 때 디자인 스킬 상태를 먼저 확인한다.**
`bash .specify/scripts/bash/check-design-skills.sh`를 실행하고, 자신의 스킬 목록에
`frontend-design`·`web-design-guidelines`·`ui-ux-pro-max`가 보이는지도 확인한다.
스크립트는 알려진 경로만 보므로 실제로 읽히는지는 스킬 목록이 정본이다.

- 스크립트가 `안내`를 내거나 스킬 목록에 빠진 것이 있으면, 작업을 이어가기 전에
  해당 항목과 명령을 사용자에게 알리고 실행할지 묻는다. 한 세션에 한 번만 묻는다.
  - **각자 설치하는 스킬이 없다** — `frontend-design`과 `web-design-guidelines`는
    팀원이 각자 설치한다.

    ```bash
    npx skills add anthropics/skills --skill frontend-design -g -a claude-code codex cursor -y
    npx skills add vercel-labs/agent-skills --skill web-design-guidelines -g -a claude-code codex cursor -y
    ```

  - **개인 홈의 uipro 스킬 사본이 저장소 판과 다르다** — 개인 사본이 프로젝트
    사본보다 먼저 읽히면 팀과 다른 판을 쓰게 된다. 갱신 명령을 안내한다.

    ```bash
    npm install -g ui-ux-pro-max-cli@latest && uipro update --ai codex --global
    ```

  - **저장소의 `ui-ux-pro-max`나 `python3`이 없다** — 체크아웃 상태 또는 `python3`
    설치가 필요하다는 사실을 알린다.
- 사용자가 동의하면 명령을 대신 실행해도 된다. 개인 홈 디렉터리를 바꾸므로 동의
  없이 실행하지 않는다. 설치·갱신한 스킬은 새 세션부터 읽힌다 — 새 세션을 열도록
  안내한다.
- 사용자가 하지 않기로 하면 그대로 진행하되, 스킬 없이 동등한 검토로 대체했다는
  사실이나 개인 사본의 판이 다른 채로 진행했다는 사실을 결과에 적는다.
- **검색은 항상 저장소 사본으로 실행한다.** 읽힌 `SKILL.md`가 `~/` 아래 경로를
  안내해도 이 저장소에서는 `python3 .agents/skills/ui-ux-pro-max/scripts/search.py`로
  실행한다. 팀이 같은 판의 데이터를 쓰기 위해서다.

## 명세 문서 언어와 문체 (Spec artifact language)

이 저장소의 spec-kit 산출물(`specs/<NNN-feature>/`의 `spec.md`, `plan.md`,
`tasks.md`, `checklists/`, 분석 노트 등)은 한국인 기획자·개발자를 위해 **한국어로
작성한다**. `$speckit-specify`, `$speckit-plan`, `$speckit-tasks`,
`$speckit-clarify`, `$speckit-analyze` 등 향후 모든 spec-kit 작업에 적용된다.

- 코드 식별자, 파일 경로(`server/`, `webapp/channels/` 등), 셸 명령
  (`make check-style`, `npm run check` 등), FR/SC 식별자, BDD 키워드
  (Given/When/Then)는 원형을 유지한다.
- 템플릿이 영어로 산출되더라도 작성·갱신 시 한국어로 옮긴다.

문체 요약 — **번역투 금지**("~하는 것을 확실히 하세요"→"~한다", 이중 피동, 불필요한
"~적인·~를 통해"), **명사화 금지**(동사로 쓸 수 있으면 동사로), **영어 은유 직역
금지**(bridge·lever·hub 계열), **소제목에 관형절("~하는 X") 금지**(서술문·의문형으로).
짧은 문장, 능동태, 단정적 서술.

**정본은 [constitution 원칙 VIII](.specify/memory/constitution.md) 한 곳이다.**
여기 있는 것은 압축본이다 — 규칙을 고칠 때는 constitution을 고친다.
