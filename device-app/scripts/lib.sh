# Common parts of the device-app scripts. Source it from bash.
#
# No build here has a signing identity. All are for the simulator, except
# build-ios.sh and "tailscalekit.sh device", which sign nothing. No
# script installs on a device, uses an Apple account or opens Xcode.
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
APP_ID=invalid.example.passierschein.device
BUILD="$ROOT/device-app/build"

need_xcode() {
  if [ "$(uname -s)" != Darwin ] || ! xcrun --sdk iphonesimulator --show-sdk-path >/dev/null 2>&1; then
    echo "device-app: macOS with Xcode and the iOS simulator is necessary" >&2
    exit 1
  fi
}

# xcode <log name> <xcodebuild arguments...>: runs xcodebuild and prints only
# the errors, the results of the tests, what the tests measure and the last
# line. The log has it all.
xcode() {
  local log="$BUILD/$1.log" code=0
  shift
  mkdir -p "$BUILD"
  xcodebuild -project "$ROOT/device-app/DeviceApp.xcodeproj" -scheme DeviceApp "$@" >"$log" 2>&1 || code=$?
  grep -E "^/.*(error|warning): |: error: |^(✘|✔) (Test|Suite) |^Test Case .*(passed|failed)|Test run with|^(AUDIT|MEASURE) |^\*\* " "$log" | cut -c1-400 | sort -u || true
  if [ "$code" != 0 ]; then echo "device-app: xcodebuild failed, log: $log" >&2; fi
  return "$code"
}

# simulator_faults <log>: prints <target>/<class>/<test> of each failed UI test
# if every error in the log is a fault of the simulator control. It fails if
# one error is something else, for example an assertion or a crash, so a
# finding about the app is never a reason to run a test again.
simulator_faults() {
  local errors other
  errors=$(grep -E "error: " "$1" || true)
  [ -n "$errors" ] || return 1
  other=$(grep -vE "error: -\[[A-Za-z]+\.[A-Za-z]+ [A-Za-z]+\] : (Failed to terminate |Failed to get matching snapshots?: Timed out while evaluating UI query)" <<<"$errors" || true)
  [ -z "$other" ] || return 1
  # A test without an error line, for example after a crash.
  [ "$(grep -cE "^Test Case .* failed \(" "$1")" = "$(sed -nE 's/.*error: -\[([^]]+)\].*/\1/p' <<<"$errors" | sort -u | grep -c .)" ] || return 1
  sed -nE 's/.*error: -\[([A-Za-z]+)\.([A-Za-z]+) ([A-Za-z]+)\].*/\1\/\2\/\3/p' <<<"$errors" | sort -u
}

# simulator <iphone|ipad>: prints the UDID of the own simulator of these
# tasks and makes it if it does not exist.
simulator() {
  local name="a38-device-app-$1" type udid
  case $1 in
  iphone) type=${A38_IPHONE:-iPhone 18 Pro} ;;
  ipad) type=${A38_IPAD:-iPad Pro 11-inch (M5)} ;;
  *) echo "device-app: iphone or ipad, not $1" >&2; return 2 ;;
  esac
  udid=$(xcrun simctl list devices available | sed -nE "s/^ *$name \(([0-9A-F-]{36})\).*/\1/p" | head -n 1)
  if [ -z "$udid" ]; then udid=$(xcrun simctl create "$name" "$type"); fi
  echo "$udid"
}
