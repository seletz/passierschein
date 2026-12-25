#!/usr/bin/env bash
# Runs the tests of the device app in its own simulators: the unit tests on
# the iPhone, the UI tests against the test stub on iPhone and iPad. One
# after the other. No Face ID, no keychain, no network outside 127.0.0.1.
#
# Usage: test.sh [unit|iphone|ipad]...   (default: all)
# A38_ONLY=<class>[/<test>] runs only this class or test of the UI tests.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
port=${A38_STUB_PORT:-8790}
parts=("$@")
if [ "$#" = 0 ]; then parts=(unit iphone ipad); fi

bash "$ROOT/device-app/scripts/build.sh"
(cd "$ROOT/device-app/teststub" && go vet ./... && go test -count=1 ./... && go build -o "$BUILD/teststub" .)
"$BUILD/teststub" -addr "127.0.0.1:$port" &
stub=$!
trap 'kill "$stub" 2>/dev/null || true' EXIT
curl -fs --retry 20 --retry-delay 1 --retry-connrefused -o /dev/null "http://127.0.0.1:$port/ready"

run() { # <iphone|ipad> <test target>
  local udid again test log="test-$1-${2%%/*}" only=()
  udid=$(simulator "$1")
  xcrun simctl bootstatus "$udid" -b >/dev/null
  echo "== $2 on $1"
  if tests "$log" -only-testing:"$2"; then return; fi
  # On a slow runner the control of the simulator can time out. Only such
  # tests run one more time; a failed assertion is final.
  again=$(simulator_faults "$BUILD/$log.log") || return 1
  for test in $again; do
    echo "== again, because the simulator control failed: $test"
    only+=(-only-testing:"$test")
  done
  tests "$log-again" "${only[@]}"
}
tests() { # <log name> <-only-testing:...>...
  local name=$1
  shift
  TEST_RUNNER_A38_STUB="http://127.0.0.1:$port" xcode "$name" test-without-building \
    -derivedDataPath "$BUILD/direct" -destination "id=$udid" "$@" ARCHS=arm64
}
for part in "${parts[@]}"; do
  case $part in
  unit) run iphone DeviceAppTests ;;
  *) run "$part" "DeviceAppUITests${A38_ONLY:+/$A38_ONLY}" ;;
  esac
done
