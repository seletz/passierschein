#!/usr/bin/env bash
# Select the CI jobs that a change needs (issue 267). Task ci:changes; the
# job "changes" of ci.yml and macos.yml runs it.
#
# Output: one line "<job>=true|false" for each of check, test, snapshot,
# docs and macos, on stdout and in $GITHUB_OUTPUT. The reason for each job
# goes to stderr.
#
# The rule prefers one run too many: a path that no pattern names, a new
# task or setting in mise.toml, and an unusable base select every job. A
# workflow must run a job unless its output is exactly "false", so that a
# failure of this script skips nothing.
#
# The secret scan and tools:check are not in the list: they always run.
#
#   CI_EVENT   pull_request: HEAD is the merge commit of GitHub; the change
#              is the difference to its first parent, the base branch. So a
#              stacked pull request is compared with the branch below it.
#              push: the difference to CI_BEFORE.
#   CI_BEFORE  the commit before the push (github.event.before)
#
# docs/reference/55-ci.md describes the rule. scripts/ci-changes-test.sh has
# the table of cases; add a case for each new pattern.
set -euo pipefail

JOBS="check test snapshot docs macos"
GO="check test snapshot"
# Modules that macOS alone can check: the 1Password SDK, its WebAssembly
# runtime, the binding to Security.framework and the system calls.
MACOS_MODULES='github\.com/(1password|extism|tetratelabs|dylibso|ebitengine/purego)|golang\.org/x/sys([ /]|$)'

selected=" "

need() { # need <reason> <job>...
  local reason=$1 job
  shift
  for job in "$@"; do
    case "$selected" in
      *" $job "*) ;;
      *)
        selected="$selected$job "
        echo "$job: $reason" >&2
        ;;
    esac
  done
}

finish() {
  local job value
  for job in $JOBS; do
    value=false
    case "$selected" in *" $job "*) value=true ;; esac
    echo "$job=$value"
    [ -z "${GITHUB_OUTPUT:-}" ] || echo "$job=$value" >>"$GITHUB_OUTPUT"
  done
  exit 0
}

# shellcheck disable=SC2086 # the job lists are split into words
all() { # all <reason>
  need "$1" $JOBS
}

show() { # show <commit> <path>: the content, empty if the file is missing
  git show "$1:$2" 2>/dev/null || true
}

# changed_lines prints the lines that differ between two texts.
changed_lines() {
  { diff <(printf '%s\n' "$1") <(printf '%s\n' "$2") || true; } | sed -n 's/^[<>] //p'
}

# only_macos succeeds if macOS compiles or runs the Go source differently: a
# build constraint for darwin, or a branch on runtime.GOOS. "!darwin" alone
# does not count. No pipe into grep -q (issue 202).
only_macos() {
  local constraint
  constraint=$(sed -n '/^\/\/go:build /{s/!darwin//g;p;}' <<<"$1")
  grep -qE 'darwin|unix' <<<"$constraint" || grep -qE '^[^/]*runtime\.GOOS' <<<"$1"
}

# shellcheck disable=SC2086
go_file() {
  need "$1" $GO
  case "$1" in
    *_darwin.go | *_darwin_*.go) need "$1 (darwin)" macos ;;
    internal/keychain/* | internal/service/* | internal/backend/onepassword/* | internal/approval/appui/*)
      need "$1 (package for macOS)" macos
      ;;
    *.go)
      if only_macos "$(show "$BASE" "$1")" || only_macos "$(show HEAD "$1")"; then
        need "$1 (code for darwin)" macos
      fi
      ;;
  esac
}

# shellcheck disable=SC2086
go_module() { # go.mod, go.sum
  local line
  need "$1" $GO
  while IFS= read -r line; do
    line=${line%%//*}
    if grep -qE "$MACOS_MODULES|=>|^(go|toolchain|replace|exclude|godebug|tool|module) " <<<"$line"; then
      need "$1: $line" macos
    fi
  done < <(changed_lines "$(show "$BASE" "$1")" "$(show HEAD "$1")")
}

# sections prints each line of mise.toml that has a meaning as
# "<section>|<line>", without comments and empty lines.
sections() {
  awk '/^\[[A-Za-z0-9_.":-]+\]$/ { s = $0; gsub(/[]["]/, "", s) }
       /^[ \t]*(#|$)/ { next }
       { print s "|" $0 }'
}

# shellcheck disable=SC2086
mise_toml() {
  local entry section line
  while IFS= read -r entry; do
    section=${entry%%|*}
    line=${entry#*|}
    case "$section|$line" in
      "tools|go = "*) need "mise.toml: $line" $GO macos ;;
      "tools|uv = "*) need "mise.toml: $line" docs ;;
      "tools|goreleaser = "*) need "mise.toml: $line" snapshot ;;
      "tools|gitleaks = "*) ;;
      *golangci-lint* | *govulncheck*) need "mise.toml: $line" check ;;
      tasks.*'|tools = '*swift*) need "mise.toml: $line" macos ;;
      # The other tools of the macOS tasks (cyclonedx-gomod, jq) also run in
      # the job snapshot.
      tasks.release:snapshot*'|tools = '* | tasks.release:sbom:check'|tools = '* | tasks.release:app:package'|tools = '*)
        need "mise.toml: $line" snapshot
        ;;
      tasks.build'|'* | tasks.test'|'*) need "mise.toml: $section" $GO macos ;;
      tasks.fmt'|'* | tasks.vet'|'* | tasks.lint'|'* | tasks.vuln'|'* | tasks.check'|'* | tasks.check:static'|'* | tasks.deps:linux:check'|'* | tasks.ci:*)
        need "mise.toml: $section" check
        ;;
      tasks.docs:* | tasks.uv:sync'|'*) need "mise.toml: $section" docs ;;
      tasks.release:snapshot'|'*) need "mise.toml: $section" snapshot ;;
      tasks.release:sbom:check'|'*) need "mise.toml: $section" snapshot macos ;;
      tasks.app:* | tasks.test:* | tasks.release:snapshot:darwin'|'* | tasks.release:app'|'* | tasks.release:app:sign'|'* | tasks.release:app:check'|'* | tasks.release:app:package'|'*)
        need "mise.toml: $section" macos
        ;;
      # No job of ci.yml or macos.yml runs these, or they always run.
      tasks.secrets* | tasks.tools:check'|'* | tasks.hooks:* | tasks.design:* | tasks.pr:* | tasks.demo:* | tasks.release'|'* | tasks.release:*) ;;
      *) all "mise.toml: $section" ;;
    esac
  done < <(changed_lines "$(show "$BASE" mise.toml | sections)" "$(show HEAD mise.toml | sections)")
}

# The first pattern that matches decides.
# shellcheck disable=SC2086
classify() {
  case "$1" in
    cmd/* | internal/*) go_file "$1" ;;
    go.mod | go.sum) go_module "$1" ;;
    mise.toml) mise_toml ;;
    # The Go tests read the samples of the app and of the spike.
    app/Samples/*) need "$1" test macos ;;
    app/*) need "$1" macos ;;
    spikes/ui-popup/samples/*) need "$1" test ;;
    # Only gofmt reads the spikes; each has its own module.
    spikes/*.go) need "$1" check ;;
    docs/* | docs_macros.py | zensical.toml | pyproject.toml | uv.lock | scripts/docs-*.sh) need "$1" docs ;;
    .golangci.yml) need "$1" check ;;
    .goreleaser.yml | scripts/sbom-check.sh) need "$1" snapshot macos ;;
    scripts/linux-deps-check.sh | scripts/ci-*.sh) need "$1" check ;;
    # The scripts that the job macos runs.
    scripts/app-*.sh | scripts/release-app-bundle.sh | scripts/release-app-check.sh | scripts/release-app-lib.sh | \
      scripts/release-app-package.sh | scripts/release-app-sign.sh | scripts/onepassword-integration*.sh | \
      scripts/sdk-core-check.sh | scripts/a38.entitlements)
      need "$1" macos
      ;;
    .github/workflows/ci.yml) need "$1" $GO docs ;;
    .github/workflows/macos.yml) need "$1" macos ;;
    # No job of ci.yml or macos.yml reads these, or only a check that always
    # runs (secrets, tools:check).
    .github/* | .githooks/* | .gitignore | .gitleaks.toml | LICENSE | README.md | CLAUDE.md | design-sets.yaml | \
      examples/* | spikes/* | \
      scripts/demo.sh | scripts/release.sh | scripts/release-finalize.sh | scripts/release-app-notarize.sh | \
      scripts/release-app-upload.sh | scripts/signatures-check.sh | scripts/signing-secrets-check.sh | \
      scripts/pr-screenshots-upload.sh | scripts/term_screenshot.py | scripts/tui_screenshot.py | \
      scripts/tool-versions-check.sh) ;;
    *) all "$1 (no pattern)" ;;
  esac
}

case "${CI_EVENT:-}" in
  pull_request)
    if ! git rev-parse -q --verify 'HEAD^2' >/dev/null; then
      all "HEAD is not a merge commit"
      finish
    fi
    BASE='HEAD^1'
    ;;
  push)
    BASE=${CI_BEFORE:-}
    if [ -z "$BASE" ] || ! git merge-base --is-ancestor "$BASE" HEAD 2>/dev/null; then
      all "the commit before the push is not known here"
      finish
    fi
    ;;
  *)
    all "event ${CI_EVENT:-not set}"
    finish
    ;;
esac

# --no-renames: a renamed file counts with its old and its new path. A file
# and not a pipe, so that a failure of git diff ends the script.
paths=$(mktemp)
trap 'rm -f "$paths"' EXIT
git diff --name-only --no-renames -z "$BASE" HEAD >"$paths"
while IFS= read -r -d '' path; do
  classify "$path"
done <"$paths"
finish
