#!/usr/bin/env bash
# Runs the UI tests over the own node of the app (TailscaleKit): the app in the
# simulator joins a test tailnet whose control server runs on 127.0.0.1, and
# reaches the test stub through a second node. No real tailnet is involved;
# the app refuses any other control server in the simulator.
#
# The control server and the second node are those of the prototype
# (spikes/geraete-app/tailnet). The control server ends after two minutes.
#
# Usage: node-test.sh [iphone|ipad]   (default: iphone)
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
kind=${1:-iphone}
port=${A38_STUB_PORT:-8790}
daemon=$((port + 1))
bash "$ROOT/device-app/scripts/build.sh" node
(cd "$ROOT/device-app/teststub" && go build -o "$BUILD/teststub" .)
(cd "$ROOT/spikes/geraete-app/tailnet" && go test -c -tags ts_omit_logtail -o "$BUILD/control" . &&
  go build -tags ts_omit_logtail -o "$BUILD/relay" ./relay)
udid=$(simulator "$kind")
xcrun simctl bootstatus "$udid" -b >/dev/null

tmp=$(mktemp -d)
pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$tmp"' EXIT
wait_for() { # <file>
  for _ in $(seq 150); do
    if [ -s "$1" ]; then return; fi
    sleep 0.2
  done
  echo "device-app: the test tailnet did not start" >&2
  exit 1
}
"$BUILD/teststub" -addr "127.0.0.1:$port" &
pids+=($!)
A38_CONTROL_FILE="$tmp/control" "$BUILD/control" -test.run TestServeControl >/dev/null 2>&1 &
pids+=($!)
wait_for "$tmp/control"
"$BUILD/relay" -control "$(cat "$tmp/control")" -dir "$tmp/relay" -stub "127.0.0.1:$daemon" -url-file "$tmp/url" >/dev/null &
pids+=($!)
wait_for "$tmp/url"

export TEST_RUNNER_A38_STUB="http://127.0.0.1:$port" TEST_RUNNER_A38_NODE_PORT="$daemon"
export TEST_RUNNER_A38_NODE_CONTROL TEST_RUNNER_A38_NODE_URL
TEST_RUNNER_A38_NODE_CONTROL=$(cat "$tmp/control")
TEST_RUNNER_A38_NODE_URL=$(cat "$tmp/url")
xcode "test-node-$kind" test-without-building -derivedDataPath "$BUILD/node" -destination "id=$udid" ARCHS=arm64 \
  "A38_TAILSCALEKIT_DIR=$BUILD/tailscalekit" \
  -only-testing:DeviceAppUITests/NodeTests
