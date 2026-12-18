#!/usr/bin/env bash
# Check tsnet in the builds of a38 (test T60, D89):
# - the darwin build and the linux build contain tailscale.com/tsnet,
# - no binary can send logs to Tailscale: it must not hold the address of
#   the upload. The build tag ts_omit_logtail (GOFLAGS in mise.toml, tags in
#   .goreleaser.yml) removes it.
# The script searches for the URL "https://log.tailscale.com" and for the
# name of the log collection of a node. It does not search for the bare host
# name: tailscale.com/net/tlsdial compares a host with this name in a test
# environment, and the linux/amd64 binary holds the name for this reason,
# also with the build tag.
# Control: a build without the tag must hold both texts. So the check is
# known to guard something.
# Task deps:tsnet:check.
set -euo pipefail
cd "$(dirname "$0")/.."

TAG=ts_omit_logtail
MARKERS=("https://log.tailscale.com" "tailnode.log.tailscale.io")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

grep -qE "^ *- ${TAG}\$" .goreleaser.yml || {
  echo "::error::.goreleaser.yml does not build with the tag $TAG" >&2
  fail=1
}

for os in darwin linux; do
  # No pipe into grep -q (issue 202).
  list=$(GOOS=$os go list -deps ./cmd/a38)
  grep -qxF "tailscale.com/tsnet" <<<"$list" || {
    echo "::error::the $os build of a38 does not contain tsnet" >&2
    fail=1
  }
done

# The flags of the environment (mise.toml) set the tag in the first two
# builds. The control build switches all tags off.
export CGO_ENABLED=0
GOOS=darwin GOARCH=arm64 go build -p 2 -trimpath -ldflags "-s -w" -o "$tmp/darwin" ./cmd/a38 & darwin=$!
GOOS=linux GOARCH=amd64 go build -p 2 -trimpath -ldflags "-s -w" -o "$tmp/linux" ./cmd/a38 & linux=$!
GOOS=linux GOARCH=amd64 go build -p 2 -tags= -trimpath -ldflags "-s -w" -o "$tmp/control" ./cmd/a38 & control=$!
wait "$darwin"
wait "$linux"
wait "$control"

for marker in "${MARKERS[@]}"; do
  for bin in darwin linux; do
    if grep -aqF "$marker" "$tmp/$bin"; then
      echo "::error::the $bin binary of a38 holds $marker; build with the tag $TAG" >&2
      fail=1
    fi
  done
  grep -aqF "$marker" "$tmp/control" || {
    echo "::error::the control build without the tag does not hold $marker; the check would guard nothing" >&2
    fail=1
  }
done
[ "$fail" = 0 ] || exit 1
echo "both builds of a38 contain tsnet and no address for the upload of logs (control build: found)"
