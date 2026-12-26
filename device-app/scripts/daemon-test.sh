#!/usr/bin/env bash
# Runs the UI tests of the app with its own node against a real a38 daemon.
# The daemon is built from the sources in A38_SOURCE (default: this
# repository). It has the fake backend and all its files in a temporary
# directory; an installed a38 and its files are never used. The tailnet is the
# test tailnet on 127.0.0.1, as in node-test.sh.
#
# a38 has no switch for another control server. The build adds one file to
# cmd/a38 with an overlay of the Go compiler. The sources stay as they are, and
# the file accepts 127.0.0.1 only.
#
# Usage: daemon-test.sh [iphone|ipad]   (default: iphone)
# A38_ONLY=<test> runs only this test.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
kind=${1:-iphone}
port=${A38_STUB_PORT:-8790}
source=$(cd "${A38_SOURCE:-$ROOT}" && pwd)
if [ ! -f "$source/cmd/a38/device.go" ]; then
  echo "device-app: $source has no command a38 device; set A38_SOURCE to a checkout that has it" >&2
  exit 1
fi
bash "$ROOT/device-app/scripts/build.sh" node

tmp=$(mktemp -d)
pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$tmp"' EXIT
cat >"$tmp/control.go" <<'GO'
package main

import (
	"net/url"
	"os"
)

func init() {
	control := os.Getenv("A38_TEST_CONTROL")
	if u, err := url.Parse(control); err != nil || u.Hostname() != "127.0.0.1" {
		panic("this a38 is for a test: A38_TEST_CONTROL must be on 127.0.0.1")
	}
	deviceControlURL = func() string { return control }
}
GO
printf '{"Replace": {"%s": "%s"}}\n' "$source/cmd/a38/zz_control.go" "$tmp/control.go" >"$tmp/overlay.json"
echo "device-app: a38 from $(git -C "$source" describe --always --dirty)"
(cd "$source" && CGO_ENABLED=0 go build -tags ts_omit_logtail -overlay "$tmp/overlay.json" -o "$BUILD/a38-test" ./cmd/a38)
(cd "$ROOT/device-app/teststub" && go build -o "$BUILD/realdaemon" ./realdaemon)
(cd "$ROOT/spikes/geraete-app/tailnet" && go test -c -tags ts_omit_logtail -o "$BUILD/control" .)
udid=$(simulator "$kind")
xcrun simctl bootstatus "$udid" -b >/dev/null

A38_CONTROL_FILE="$tmp/control" A38_CONTROL_TIME=30m \
  "$BUILD/control" -test.run TestServeControl -test.timeout 31m >/dev/null 2>&1 &
pids+=($!)
for _ in $(seq 150); do
  if [ -s "$tmp/control" ]; then break; fi
  sleep 0.2
done
"$BUILD/realdaemon" -a38 "$BUILD/a38-test" -control "$(cat "$tmp/control")" -addr "127.0.0.1:$port" &
pids+=($!)
curl -fs --retry 60 --retry-delay 1 --retry-connrefused -o /dev/null "http://127.0.0.1:$port/ready"

code=0
TEST_RUNNER_A38_REAL="http://127.0.0.1:$port" xcode "test-daemon-$kind" test-without-building \
  -derivedDataPath "$BUILD/node" -destination "id=$udid" ARCHS=arm64 "A38_TAILSCALEKIT_DIR=$BUILD/tailscalekit" \
  -only-testing:"DeviceAppUITests/DaemonTests${A38_ONLY:+/$A38_ONLY}" || code=$?
curl -fs -o "$BUILD/test-daemon-a38.log" "http://127.0.0.1:$port/log" || true
exit "$code"
