#!/usr/bin/env bash

# 디자인 스킬 설치 상태 검사
#
# UI 작업을 시작하기 전에 개발자 환경을 확인한다 (SPEC_KIT_GUIDE.md 9절).
#   1. 저장소에 커밋된 ui-ux-pro-max 사본이 세 surface에 있나
#   2. 각자 설치하는 frontend-design·web-design-guidelines가 개인 홈에 있나
#   3. uipro 스킬을 개인 홈에도 설치했다면 저장소 판과 같은가
# 빠지거나 어긋난 것마다 실행할 명령을 출력한다. 아무것도 고치지 않는다.
#
# Usage: bash .specify/scripts/bash/check-design-skills.sh
#
# 알려진 경로만 본다. 스킬이 실제로 읽히는지는 에이전트의 스킬 목록이 정본이다.
#
# 종료 코드: 0 = 조치할 것 없음, 1 = 안내 항목 있음

set -uo pipefail

case "${1:-}" in
    --help|-h)
        sed -n '3,16p' "$0" | sed 's/^# \{0,1\}//'
        exit 0
        ;;
    "") ;;
    *)
        echo "알 수 없는 옵션: $1" >&2
        exit 2
        ;;
esac

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
cd "$REPO_ROOT" || exit 2

# uipro가 한 번에 설치하는 스킬. 개인 사본이 있으면 프로젝트 사본보다 먼저 읽힐 수 있다.
UIPRO_SKILLS=(ui-ux-pro-max ui-styling design design-system brand banner-design slides)

# "저장소·개인 홈의 surface 디렉터리:uipro --ai 값". uipro --global은 같은 이름의
# 디렉터리를 홈 아래에 만든다 (claude → ~/.claude, cursor → ~/.cursor, codex → ~/.agents).
SURFACES=(".claude:claude" ".cursor:cursor" ".agents:codex")

# 각자 설치하는 스킬. "이름:원본 저장소"
PERSONAL_SKILLS=("frontend-design:anthropics/skills" "web-design-guidelines:vercel-labs/agent-skills")
PERSONAL_DIRS=(".claude/skills" ".agents/skills" ".cursor/skills" ".codex/skills")

NOTICES=0

ok() {
    printf '  OK    %s\n' "$1"
}

notice() {
    NOTICES=$((NOTICES + 1))
    printf '  안내  %s\n' "$1"
    shift
    local line
    for line in "$@"; do
        printf '        %s\n' "$line"
    done
}

section() {
    printf '\n%s\n' "$1"
}

# 개인 사본과 저장소 사본이 같은 판인가. SKILL.md는 글자 그대로 같거나, uipro가
# 설치 위치에 맞춰 바꾼 스크립트 경로(~/.claude/skills ↔ .claude/skills)만 다르면 같은 판이다.
# 저장소 사본이 원래 ~/ 경로를 담고 있는 스킬(design 등)이 있어 글자 비교를 먼저 한다.
same_version() {
    local home_dir="$1" repo_dir="$2" surface="$3"
    diff -rq -x __pycache__ -x SKILL.md "$home_dir" "$repo_dir" >/dev/null 2>&1 || return 1
    [ -f "$home_dir/SKILL.md" ] && [ -f "$repo_dir/SKILL.md" ] || return 1
    cmp -s "$home_dir/SKILL.md" "$repo_dir/SKILL.md" && return 0
    diff <(sed "s#~/$surface/skills#$surface/skills#g" "$home_dir/SKILL.md") "$repo_dir/SKILL.md" \
        >/dev/null 2>&1
}

# ---------------------------------------------------------------------------
section "1. 저장소에 커밋된 ui-ux-pro-max"

for entry in "${SURFACES[@]}"; do
    surface="${entry%%:*}"
    script="$surface/skills/ui-ux-pro-max/scripts/search.py"
    if [ -f "$script" ]; then
        ok "$script"
    else
        notice "$script 없음" \
            "저장소에 커밋된 파일이다. git status로 체크아웃 상태를 확인하고 git checkout -- $surface/skills/ui-ux-pro-max 로 되살린다."
    fi
done

# ---------------------------------------------------------------------------
section "2. 각자 설치하는 스킬"

for entry in "${PERSONAL_SKILLS[@]}"; do
    skill="${entry%%:*}"
    source_repo="${entry##*:}"
    found=""
    for dir in "${PERSONAL_DIRS[@]}"; do
        if [ -f "$HOME/$dir/$skill/SKILL.md" ]; then
            found="$found ~/$dir"
        fi
    done
    if [ -n "$found" ]; then
        ok "$skill (${found# })"
    else
        notice "$skill 없음 — 개인 홈에 설치한다 (세 에이전트 공통)" \
            "npx skills add $source_repo --skill $skill -g -a claude-code codex cursor -y" \
            "설치한 스킬은 새 세션부터 읽힌다."
    fi
done

# ---------------------------------------------------------------------------
section "3. 개인 홈의 uipro 스킬 사본이 저장소 판과 같나"

home_copies=0
stale_copies=0
for entry in "${SURFACES[@]}"; do
    surface="${entry%%:*}"
    ai="${entry##*:}"
    stale=()
    for skill in "${UIPRO_SKILLS[@]}"; do
        home_dir="$HOME/$surface/skills/$skill"
        repo_dir="$surface/skills/$skill"
        [ -d "$home_dir" ] || continue
        [ -d "$repo_dir" ] || continue
        home_copies=$((home_copies + 1))
        if ! same_version "$home_dir" "$repo_dir" "$surface"; then
            stale+=("~/$surface/skills/$skill")
        fi
    done
    if [ "${#stale[@]}" -gt 0 ]; then
        stale_copies=$((stale_copies + ${#stale[@]}))
        notice "개인 사본이 저장소 판과 다르다: ${stale[*]}" \
            "개인 사본이 프로젝트 사본보다 먼저 읽히면 팀과 다른 판을 쓰게 된다. 다음으로 맞춘다." \
            "npm install -g ui-ux-pro-max-cli@latest && uipro update --ai $ai --global" \
            "맞춘 뒤에도 다르면 저장소 사본이 뒤처진 것이다. 관리자에게 알린다." \
            "다른 프로젝트에서 쓰지 않는다면 지워도 된다: uipro uninstall --ai $ai --global"
    fi
done
if [ "$home_copies" = 0 ]; then
    ok "개인 홈에 uipro 스킬 사본 없음 — 저장소 사본이 읽힌다"
elif [ "$stale_copies" = 0 ]; then
    ok "개인 사본 ${home_copies}개가 저장소 판과 같다"
fi

# ---------------------------------------------------------------------------
if [ "$NOTICES" = 0 ]; then
    printf '\n조치할 것 없음\n'
    exit 0
fi
printf '\n안내 %d건 — 위 명령은 사용자에게 알리고 동의를 받은 뒤 실행한다\n' "$NOTICES"
exit 1
