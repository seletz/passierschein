#!/usr/bin/env bash
# Decide if the nightly run needs the job macos (issue 267). Task
# ci:nightly; the job "changes" of macos.yml runs it on a schedule.
#
# Output: "macos=true|false", on stdout and in $GITHUB_OUTPUT.
#
# The job runs, unless it was green for exactly this commit of develop in
# the last week. So a new commit is checked in the next night, a failed run
# is repeated, and the runner image and 1Password are checked at least once a
# week. If GitHub does not answer, the job runs.
#
# A run whose job macos was skipped is green too, so the script reads the
# result of the job, not the result of the run.
#
# Needs GITHUB_REPOSITORY, GITHUB_SHA and GH_TOKEN (actions: read). It uses
# the gh of the runner image: a pin would install gh only for two requests.
# CI_NOW overrides the time (for tests).
set -euo pipefail

# Half a day less than a week, because a nightly run never starts on time.
MAX_AGE=$((156 * 3600))
now=${CI_NOW:-$(date +%s)}

decide() { # decide <true|false> <reason>
  echo "macos: $2" >&2
  echo "macos=$1"
  [ -z "${GITHUB_OUTPUT:-}" ] || echo "macos=$1" >>"$GITHUB_OUTPUT"
  exit 0
}

api="repos/$GITHUB_REPOSITORY/actions"
# Not pull_request: a fork can have a branch with the name develop.
runs=$(gh api "$api/workflows/macos.yml/runs?branch=develop&status=success&per_page=30" \
  --jq '.workflow_runs[] | select(.event != "pull_request") | "\(.id) \(.head_sha)"') ||
  decide true "GitHub does not list the runs"

while read -r id commit; do
  [ -n "$id" ] || continue
  finished=$(gh api "$api/runs/$id/jobs" \
    --jq '.jobs[] | select(.name == "macos" and .conclusion == "success") | .completed_at | fromdateiso8601') ||
    decide true "GitHub does not list the jobs of run $id"
  [ -n "$finished" ] || continue
  [ "$commit" = "$GITHUB_SHA" ] || decide true "new commits since $commit (run $id)"
  [ $((now - finished)) -lt "$MAX_AGE" ] || decide true "the last check of this commit is a week old (run $id)"
  decide false "this commit is checked (run $id)"
done <<<"$runs"
decide true "no green macos job in the last runs"
