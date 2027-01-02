#!/usr/bin/env bash
# Runs the UI tests of the app in the simulator against one stub per test
# and checks the logs of the stubs. Build first: scripts/build-app.sh.
#
# Usage: scripts/roundtrip.sh <simulator-udid> <first-port> [node]
# A38_TEST=<name> runs one test and does not check the count.
# With "node" only test A runs, and the app reaches the stub through its own
# node in an invented tailnet on 127.0.0.1.
set -euo pipefail
cd "$(dirname "$0")/.."
udid=$1
port=$2
node=${3:-}
tmp=$(mktemp -d)
pids=()
cleanup() {
  for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
  rm -rf "$tmp"
}
trap cleanup EXIT
wait_for() { # file
  for _ in $(seq 100); do
    if [ -s "$1" ]; then return; fi
    sleep 0.1
  done
  echo "no $1" >&2
  exit 1
}
stub() { # name port url requests
  "$tmp/stub" -addr "127.0.0.1:$2" -url "$3" -auto-confirm -payload-file "$tmp/payload-$1" \
    -requests "$4" >"$tmp/log-$1" &
  pids+=($!)
  wait_for "$tmp/payload-$1"
}

go build -o "$tmp/stub" ./cmd/stub
xcrun simctl bootstatus "$udid" -b >/dev/null
products=ios/build
only=()
if [ "$node" = node ]; then
  products=ios/build-node
  only=(-only-testing:A38DeviceUITests/RoundTripTests/testTemplateAButton)
  (cd tailnet && go test -c -tags ts_omit_logtail -o "$tmp/control" . && go build -tags ts_omit_logtail -o "$tmp/relay" ./relay)
  A38_CONTROL_FILE="$tmp/url-control" "$tmp/control" -test.run TestServeControl >/dev/null 2>&1 &
  pids+=($!)
  wait_for "$tmp/url-control"
  export TEST_RUNNER_A38_NODE_CONTROL
  TEST_RUNNER_A38_NODE_CONTROL=$(cat "$tmp/url-control")
  "$tmp/relay" -control "$TEST_RUNNER_A38_NODE_CONTROL" -dir "$tmp/relay-state" -stub "127.0.0.1:$port" -url-file "$tmp/url-node" &
  pids+=($!)
  wait_for "$tmp/url-node"
  stub A "$port" "$(cat "$tmp/url-node")" credentials
else
  stub A "$port" "http://127.0.0.1:$port" credentials
  stub B $((port + 1)) "http://127.0.0.1:$((port + 1))" command
  stub C $((port + 2)) "http://127.0.0.1:$((port + 2))" credentials,command
  stub AH $((port + 3)) "http://127.0.0.1:$((port + 3))" command
  export TEST_RUNNER_A38_ENROL_AH TEST_RUNNER_A38_ENROL_B TEST_RUNNER_A38_ENROL_C
  TEST_RUNNER_A38_ENROL_AH=$(cat "$tmp/payload-AH")
  TEST_RUNNER_A38_ENROL_B=$(cat "$tmp/payload-B")
  TEST_RUNNER_A38_ENROL_C=$(cat "$tmp/payload-C")
fi
if [ -n "${A38_TEST:-}" ]; then only=("-only-testing:A38DeviceUITests/RoundTripTests/$A38_TEST"); fi
export TEST_RUNNER_A38_ENROL_A
TEST_RUNNER_A38_ENROL_A=$(cat "$tmp/payload-A")

set +e
xcodebuild test-without-building -project ios/A38Device.xcodeproj -scheme A38Device -derivedDataPath "$products" \
  -destination "id=$udid" ${only[@]+"${only[@]}"} >"$tmp/xcode" 2>&1
code=$?
set -e
grep -E "error:|Test Case .*(passed|failed)|EXECUTE" "$tmp/xcode" || tail -20 "$tmp/xcode"
grep -hE '"event":"(decision|decision_refused|timeout)"' "$tmp"/log-* || true
if [ "$code" != 0 ]; then exit "$code"; fi

if [ -n "${A38_TEST:-}" ]; then exit 0; fi

# The stub, not the app, has the last word.
want=5
if [ "$node" = node ]; then want=1; fi
test "$(cat "$tmp"/log-* | grep -c '"event":"decision"')" = "$want"
if grep -q decision_refused "$tmp"/log-*; then exit 1; fi
echo "round trip OK"
