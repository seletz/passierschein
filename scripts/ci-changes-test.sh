#!/usr/bin/env bash
# Tests of scripts/ci-changes.sh and scripts/ci-nightly.sh (issue 267).
# Each case of the table changes a small throwaway repository and compares
# the jobs that the script selects. No network. Task ci:changes:test.
# shellcheck disable=SC2329 # run_case calls the helpers by name
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
CHANGES="$ROOT/scripts/ci-changes.sh"
NIGHTLY="$ROOT/scripts/ci-nightly.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
count=0

# The tests must not depend on the git configuration or the CI variables.
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
unset GITHUB_OUTPUT CI_EVENT CI_BEFORE GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE

check() { # check <name> <want> <got>
  count=$((count + 1))
  if [ "$2" != "$3" ]; then
    printf 'FAIL %s\n  want: %s\n  got:  %s\n' "$1" "$2" "$3" >&2
    fail=1
  fi
}

# selected reads the output of ci-changes.sh and prints the jobs that run.
selected() {
  local jobs
  jobs=$(sed -n 's/=true$//p' | xargs)
  echo "${jobs:-none}"
}

repo="$tmp/repo"
git init -q -b develop "$repo"
cd "$repo"

put() { # put <path> <content>
  mkdir -p "$(dirname "$1")"
  printf '%s\n' "$2" >"$1"
}
sub() { # sub <path> <sed expression>; fails if nothing changes
  cp "$1" "$tmp/before"
  sed -E "$2" "$tmp/before" >"$1"
  ! cmp -s "$tmp/before" "$1" || { echo "sub: no change in $1: $2" >&2; exit 1; }
}

put docs/index.md "# Start"
put README.md "# Readme"
put cmd/a38/main.go "package main"
put cmd/a38/tui_other.go $'//go:build !darwin\n\npackage main'
put cmd/a38/e2e_test.go $'//go:build darwin && appe2e\n\npackage main'
put cmd/a38/skip_test.go $'package main\n\nvar skip = runtime.GOOS != "darwin"'
put internal/daemon/peer_darwin.go "package daemon"
put internal/broker/broker.go $'package broker\n\n// See peer_darwin.go.'
put internal/keychain/keychain.go "package keychain"
put internal/backend/onepassword/api.go "package onepassword"
put internal/skill/SKILL.md "# Skill"
put app/Sources/main.swift "print(1)"
put app/Samples/a.json "{}"
put spikes/x/main.go "package main"
put spikes/x/go.mod "module x"
put .golangci.yml "version: 2"
put .goreleaser.yml "version: 2"
put scripts/app-build.sh "echo app"
put scripts/demo.sh "echo demo"
put scripts/a38.entitlements "<plist/>"
put uv.lock "version = 1"
for wf in ci macos pages release; do put ".github/workflows/$wf.yml" "name: $wf"; done
cp "$ROOT/mise.toml" "$ROOT/go.mod" "$ROOT/go.sum" .
git add -A
git commit -qm base
base=$(git rev-parse HEAD)

ALL="check test snapshot docs macos"
GO="check test snapshot"

# run_case <name> <want> <command...>: apply the command, commit, compare.
run_case() {
  local name=$1 want=$2
  shift 2
  git checkout -q --detach "$base"
  "$@"
  git add -A
  git commit -q --allow-empty -m "$name"
  check "$name" "$want" "$(CI_EVENT=push CI_BEFORE=$base bash "$CHANGES" 2>/dev/null | selected)"
}
both() { put docs/index.md new; put app/Sources/main.swift new; }
pin() { sub mise.toml "s|^($1 = \")[0-9.]+|\\19.9.9|"; }
gomod() { sub go.mod "s|($1) v[0-9.]+|\\1 v9.9.9|"; }

#        name                       jobs that run      change
run_case "docs only"                "docs"             put docs/index.md new
run_case "docs toolchain"           "docs"             put uv.lock new
run_case "readme"                   "none"             put README.md new
run_case "portable go"              "$GO"              put cmd/a38/main.go "package main // new"
run_case "darwin only in a comment" "$GO"              put internal/broker/broker.go $'package broker\n\n// See sdk_darwin.go.'
run_case "embedded markdown"        "$GO"              put internal/skill/SKILL.md new
run_case "darwin file name"         "$GO macos"        put internal/daemon/peer_darwin.go "package daemon // new"
run_case "darwin build tag"         "$GO macos"        put cmd/a38/e2e_test.go $'//go:build darwin && appe2e\n\npackage main // new'
run_case "darwin build tag removed" "$GO macos"        put cmd/a38/e2e_test.go "package main"
run_case "darwin build tag added"   "$GO macos"        put cmd/a38/main.go $'//go:build darwin\n\npackage main'
run_case "not darwin build tag"     "$GO"              put cmd/a38/tui_other.go $'//go:build !darwin\n\npackage main // new'
run_case "runtime.GOOS"             "$GO macos"        put cmd/a38/skip_test.go $'package main\n\nvar skip = runtime.GOOS == "darwin"'
run_case "darwin file deleted"      "$GO macos"        git rm -q internal/daemon/peer_darwin.go
run_case "darwin file renamed"      "$GO macos"        git mv internal/daemon/peer_darwin.go internal/daemon/peer.go
run_case "keychain package"         "$GO macos"        put internal/keychain/keychain.go "package keychain // new"
run_case "1password package"        "$GO macos"        put internal/backend/onepassword/api.go "package onepassword // new"
run_case "app"                      "macos"            put app/Sources/main.swift new
run_case "app sample, read by go"   "test macos"       put app/Samples/a.json "[]"
run_case "docs and app"             "docs macos"       both
run_case "spike go file"            "check"            put spikes/x/main.go "package main // new"
run_case "spike module"             "none"             put spikes/x/go.mod "module y"
run_case "linter configuration"     "check"            put .golangci.yml new
run_case "goreleaser configuration" "snapshot macos"   put .goreleaser.yml new
run_case "script of the macos job"  "macos"            put scripts/app-build.sh new
run_case "entitlements"             "macos"            put scripts/a38.entitlements new
run_case "demo script"              "none"             put scripts/demo.sh new
run_case "unknown script"           "$ALL"             put scripts/new.sh new
run_case "unknown path"             "$ALL"             put new/file new
run_case "file name with umlaut"    "docs"             put "docs/prüfung neu.md" new
run_case "workflow ci"              "$GO docs"         put .github/workflows/ci.yml new
run_case "workflow macos"           "macos"            put .github/workflows/macos.yml new
run_case "other workflow"           "none"             put .github/workflows/pages.yml new
run_case "mise: go"                 "$GO macos"        pin go
run_case "mise: uv"                 "docs"             pin uv
run_case "mise: goreleaser"         "snapshot"         pin goreleaser
run_case "mise: gitleaks"           "none"             pin gitleaks
run_case "mise: golangci-lint"      "check"            pin '"go:github.com/golangci/[^"]*"'
run_case "mise: swift"              "macos"            sub mise.toml 's|("swift" = ")[0-9.]+|\19.9.9|'
run_case "mise: cyclonedx"          "snapshot"         sub mise.toml 's|(cyclonedx-gomod" = ")[0-9.]+|\19.9.9|'
run_case "mise: gh"                 "none"             sub mise.toml 's|(gh = ")[0-9.]+|\19.9.9|'
run_case "mise: playwright"         "none"             sub mise.toml 's|(playwright==)[0-9.]+|\19.9.9|'
run_case "mise: comment"            "none"             sub mise.toml 's|^# Tasks and tool|# New|'
run_case "mise: macos task"         "macos"            sub mise.toml 's|^cd app && swift test|& -v|'
run_case "mise: darwin snapshot"    "macos"            sub mise.toml 's|^set -eu$|set -eux|'
run_case "mise: test task"          "$GO macos"        sub mise.toml 's|go test -race|& -v|'
run_case "mise: environment"        "$ALL"             sub mise.toml 's|^CGO_ENABLED = "0"|CGO_ENABLED = "1"|'
run_case "mise: new task"           "$ALL"             put mise.toml "$(cat mise.toml; printf '\n[tasks.new]\nrun = "x"')"
run_case "go.mod: other module"     "$GO"              gomod modernc.org/sqlite
run_case "go.mod: 1password sdk"    "$GO macos"        gomod github.com/1password/onepassword-sdk-go
run_case "go.mod: wasm runtime"     "$GO macos"        gomod github.com/tetratelabs/wazero
run_case "go.mod: system calls"     "$GO macos"        gomod golang.org/x/sys
run_case "go.mod: go version"       "$GO macos"        sub go.mod 's|^go [0-9.]+|go 9.9.9|'
run_case "go.mod: replace"          "$GO macos"        put go.mod "$(cat go.mod; echo 'replace a.example/b => ./b')"
run_case "go.sum only"              "$GO"              sub go.sum 's|^(modernc.org/sqlite v[^ ]* h1:).*|\1new|'
run_case "go.sum: 1password sdk"    "$GO macos"        sub go.sum 's|^(github.com/1password/[^ ]* v[^ ]* h1:).*|\1new|'
run_case "no change"                "none"             true

# A push without a usable commit before it runs everything.
changes() { env "$@" bash "$CHANGES" 2>/dev/null | selected; }
git checkout -q --detach "$base"
check "push: new branch" "$ALL" "$(changes CI_EVENT=push CI_BEFORE=0000000000000000000000000000000000000000)"
check "push: unknown commit" "$ALL" "$(changes CI_EVENT=push CI_BEFORE=1234567890123456789012345678901234567890)"
check "push: no commit" "$ALL" "$(changes CI_EVENT=push CI_BEFORE=)"
check "unknown event" "$ALL" "$(changes CI_EVENT=workflow_dispatch)"
git checkout -q --detach "$base"
put docs/index.md forced
git commit -qam forced
forced=$(git rev-parse HEAD)
git checkout -q --detach "$base"
check "push: force push, commit before is no ancestor" "$ALL" "$(changes CI_EVENT=push CI_BEFORE="$forced")"

# A push with two commits: the first one counts too.
put app/Sources/main.swift two
git commit -qam one
put docs/index.md two
git commit -qam two
check "push: two commits" "docs macos" "$(changes CI_EVENT=push CI_BEFORE="$base")"

# A stacked pull request: its base branch changes the app, the pull request
# only the docs. GitHub checks out the merge commit of base and head.
git checkout -q -b lower "$base"
git checkout -q -b upper
put docs/index.md upper
git commit -qam upper
git checkout -q lower
put app/Sources/main.swift lower
git commit -qam lower
git checkout -q --detach lower
git merge -q --no-ff -m merge upper
check "pull request: compared with its base branch" "docs" "$(changes CI_EVENT=pull_request)"
git checkout -q --detach upper
check "pull request: no merge commit" "$ALL" "$(changes CI_EVENT=pull_request)"

# GITHUB_OUTPUT gets the same lines.
git checkout -q --detach "$forced"
CI_EVENT=push CI_BEFORE=$base GITHUB_OUTPUT="$tmp/output" bash "$CHANGES" >"$tmp/stdout" 2>/dev/null
check "GITHUB_OUTPUT" "$(cat "$tmp/stdout")" "$(cat "$tmp/output" 2>/dev/null)"

# The nightly run. The fake gh answers the two requests of the script: the
# runs of the workflow, and for each run the end of a successful macos job.
# FAKE_RUNS: lines "<id> <commit>"; FAKE_JOBS: lines "<id> <epoch>".
mkdir "$tmp/bin"
cat >"$tmp/bin/gh" <<'GH'
#!/usr/bin/env bash
[ -z "${FAKE_FAIL:-}" ] || exit 1
case "$2" in
  */workflows/macos.yml/runs*) printf '%s\n' "$FAKE_RUNS" ;;
  */runs/*/jobs*) id=${2#*/runs/}; id=${id%%/*}; sed -n "s/^$id //p" <<<"$FAKE_JOBS" ;;
  *) exit 1 ;;
esac
GH
chmod +x "$tmp/bin/gh"
now=2000000000
day=86400
nightly() { # nightly <name> <want> <runs> <jobs> [variable]
  check "nightly: $1" "macos=$2" "$(env PATH="$tmp/bin:$PATH" GITHUB_REPOSITORY=o/r GITHUB_SHA=head CI_NOW=$now \
    FAKE_RUNS="$3" FAKE_JOBS="$4" ${5:+"$5"} bash "$NIGHTLY" 2>/dev/null)"
}
nightly "commit is checked"             false "1 head"          "1 $((now - day))"
nightly "new commit"                    true  "1 old"           "1 $((now - day))"
nightly "macos job was skipped"         true  $'2 head\n1 old'  "1 $((now - day))"
nightly "skipped run after the check"   false $'2 head\n1 head' "1 $((now - day))"
nightly "last check is a week old"      true  "1 head"          "1 $((now - 7 * day + 3600))"
nightly "last check is six days old"    false "1 head"          "1 $((now - 6 * day))"
nightly "no run"                        true  ""                ""
nightly "gh fails"                      true  ""                "" FAKE_FAIL=1

[ "$fail" = 0 ] && echo "ci-changes-test: $count cases ok"
exit "$fail"
