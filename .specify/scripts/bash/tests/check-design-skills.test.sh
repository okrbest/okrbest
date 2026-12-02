#!/usr/bin/env bash
# check-design-skills.sh 테스트
#
# 실행: bash .specify/scripts/bash/tests/check-design-skills.test.sh
#
# 각 테스트는 임시 디렉터리에 가짜 저장소와 가짜 홈을 만들고, 그 저장소 안에
# 복사한 스크립트를 돌린다. 실제 저장소와 실제 홈은 건드리지 않는다.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="$SCRIPT_DIR/check-design-skills.sh"

PASS=0
FAIL=0
CURRENT=""
FAILED_CURRENT=0

fail() {
    printf '  ✗ %s\n    %s\n' "$CURRENT" "$1"
    FAIL=$((FAIL + 1))
    FAILED_CURRENT=1
}

assert_eq() {
    local want="$1" got="$2" what="${3:-값}"
    if [[ "$want" == "$got" ]]; then return 0; fi
    fail "$what 불일치
      기대: $want
      실제: $got"
}

assert_contains() {
    local haystack="$1" needle="$2"
    if [[ "$haystack" == *"$needle"* ]]; then return 0; fi
    fail "출력에 '$needle' 없음
      실제: $haystack"
}

assert_not_contains() {
    local haystack="$1" needle="$2"
    if [[ "$haystack" != *"$needle"* ]]; then return 0; fi
    fail "출력에 '$needle'가 있으면 안 된다
      실제: $haystack"
}

UIPRO_SKILLS=(ui-ux-pro-max ui-styling design design-system brand banner-design slides)

# 저장소 사본: surface마다 SKILL.md가 자기 경로(.claude/skills/…)를 안내한다.
make_repo_skill() {
    local root="$1" surface="$2" skill="$3"
    local dir="$root/$surface/skills/$skill"
    mkdir -p "$dir/scripts" "$dir/data"
    printf 'run: python3 %s/skills/%s/scripts/search.py\n' "$surface" "$skill" >"$dir/SKILL.md"
    echo 'print("search")' >"$dir/scripts/search.py"
    echo 'style,v1' >"$dir/data/styles.csv"
}

# 개인 사본: uipro --global이 만드는 것처럼 SKILL.md가 ~/ 아래 경로를 안내한다.
make_home_skill() {
    local home="$1" surface="$2" skill="$3"
    local dir="$home/$surface/skills/$skill"
    mkdir -p "$dir/scripts" "$dir/data"
    printf 'run: python3 ~/%s/skills/%s/scripts/search.py\n' "$surface" "$skill" >"$dir/SKILL.md"
    echo 'print("search")' >"$dir/scripts/search.py"
    echo 'style,v1' >"$dir/data/styles.csv"
}

make_personal_skill() {
    local home="$1" skill="$2"
    mkdir -p "$home/.agents/skills/$skill" "$home/.claude/skills"
    echo "# $skill" >"$home/.agents/skills/$skill/SKILL.md"
    ln -s "../../.agents/skills/$skill" "$home/.claude/skills/$skill"
}

# 저장소 세 surface에 uipro 스킬 7개, 개인 홈에 각자 설치하는 스킬 2개가 있는 정상 상태.
setup() {
    WORK="$(mktemp -d)"
    REPO="$WORK/repo"
    FAKE_HOME="$WORK/home"
    mkdir -p "$REPO/.specify/scripts/bash" "$FAKE_HOME"
    cp "$TARGET" "$REPO/.specify/scripts/bash/check-design-skills.sh" 2>/dev/null
    local surface skill
    for surface in .claude .agents .cursor; do
        for skill in "${UIPRO_SKILLS[@]}"; do
            make_repo_skill "$REPO" "$surface" "$skill"
        done
    done
    make_personal_skill "$FAKE_HOME" frontend-design
    make_personal_skill "$FAKE_HOME" web-design-guidelines
}

run_check() {
    OUT="$(HOME="$FAKE_HOME" bash "$REPO/.specify/scripts/bash/check-design-skills.sh" 2>&1)"
    CODE=$?
}

run_test() {
    CURRENT="$1"
    FAILED_CURRENT=0
    setup
    "$2"
    rm -rf "$WORK"
    if [ "$FAILED_CURRENT" = 0 ]; then
        printf '  ✓ %s\n' "$CURRENT"
        PASS=$((PASS + 1))
    fi
}

test_all_present() {
    run_check
    assert_eq 0 "$CODE" "종료 코드"
    assert_contains "$OUT" "조치할 것 없음"
    assert_not_contains "$OUT" "npx skills add"
    assert_not_contains "$OUT" "uipro update"
}

test_missing_personal_skill() {
    rm -rf "$FAKE_HOME/.agents/skills/frontend-design" "$FAKE_HOME/.claude/skills/frontend-design"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" "npx skills add anthropics/skills --skill frontend-design -g -a claude-code codex cursor -y"
    assert_not_contains "$OUT" "--skill web-design-guidelines"
}

test_identical_home_copy() {
    local skill
    for skill in "${UIPRO_SKILLS[@]}"; do
        make_home_skill "$FAKE_HOME" .claude "$skill"
    done
    run_check
    assert_eq 0 "$CODE" "종료 코드"
    assert_contains "$OUT" "조치할 것 없음"
    assert_not_contains "$OUT" "uipro update"
}

test_stale_home_data() {
    make_home_skill "$FAKE_HOME" .claude ui-ux-pro-max
    echo 'style,OLD' >"$FAKE_HOME/.claude/skills/ui-ux-pro-max/data/styles.csv"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" "~/.claude/skills/ui-ux-pro-max"
    assert_contains "$OUT" "uipro update --ai claude --global"
    assert_not_contains "$OUT" "--ai cursor --global"
}

test_stale_companion_skill() {
    make_home_skill "$FAKE_HOME" .claude ui-ux-pro-max
    make_home_skill "$FAKE_HOME" .claude design
    echo 'changed prose' >>"$FAKE_HOME/.claude/skills/design/SKILL.md"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" "~/.claude/skills/design"
    assert_not_contains "$OUT" "~/.claude/skills/ui-ux-pro-max"
}

# 저장소 사본의 SKILL.md가 원래 ~/ 경로를 담고 있는 스킬도 있다(design 등).
# 두 사본이 글자 그대로 같으면 접두사를 맞추는 과정에서 달라졌다고 판정하면 안 된다.
test_identical_copy_with_home_paths() {
    make_home_skill "$FAKE_HOME" .claude design
    echo 'see ~/.claude/skills/ui-ux-pro-max/scripts/search.py' >>"$FAKE_HOME/.claude/skills/design/SKILL.md"
    cp "$FAKE_HOME/.claude/skills/design/SKILL.md" "$REPO/.claude/skills/design/SKILL.md"
    run_check
    assert_eq 0 "$CODE" "종료 코드"
    assert_not_contains "$OUT" "uipro update"
}

test_stale_cursor_copy() {
    make_home_skill "$FAKE_HOME" .cursor ui-ux-pro-max
    echo 'extra' >"$FAKE_HOME/.cursor/skills/ui-ux-pro-max/data/new.csv"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" "uipro update --ai cursor --global"
}

test_stale_codex_copy() {
    make_home_skill "$FAKE_HOME" .agents ui-ux-pro-max
    rm "$FAKE_HOME/.agents/skills/ui-ux-pro-max/data/styles.csv"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" "uipro update --ai codex --global"
}

test_missing_repo_copy() {
    rm "$REPO/.cursor/skills/ui-ux-pro-max/scripts/search.py"
    run_check
    assert_eq 1 "$CODE" "종료 코드"
    assert_contains "$OUT" ".cursor/skills/ui-ux-pro-max/scripts/search.py"
}

echo "check-design-skills.sh"
run_test "전부 갖춰져 있으면 조치할 것이 없다" test_all_present
run_test "각자 설치하는 스킬이 없으면 그 스킬의 설치 명령만 알린다" test_missing_personal_skill
run_test "개인 사본이 저장소 판과 같으면(경로 접두사만 다름) 알리지 않는다" test_identical_home_copy
run_test "개인 사본의 데이터가 저장소 판과 다르면 갱신 명령을 알린다" test_stale_home_data
run_test "동반 스킬의 개인 사본이 다르면 그 스킬만 알린다" test_stale_companion_skill
run_test "두 사본이 글자 그대로 같으면 ~/ 경로를 담고 있어도 알리지 않는다" test_identical_copy_with_home_paths
run_test "Cursor 개인 사본이 다르면 cursor용 갱신 명령을 알린다" test_stale_cursor_copy
run_test "Codex 개인 사본이 다르면 codex용 갱신 명령을 알린다" test_stale_codex_copy
run_test "저장소 사본의 검색 스크립트가 없으면 경로를 알린다" test_missing_repo_copy

printf '\n통과 %d건, 실패 %d건\n' "$PASS" "$FAIL"
[ "$FAIL" = 0 ]
