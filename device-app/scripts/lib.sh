# Common parts of the device-app scripts. Source it from bash.
#
# Only adhoc.py and build-device.sh sign, and only with the values of the
# owner. All other builds have no signing identity. They are for the simulator, except
# build-ios.sh and "tailscalekit.sh device". No script installs on a device or
# opens Xcode.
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

# check_icon <app>: fails if the app does not name its icon for iPhone and iPad,
# or if the light, the dark or the tinted picture is missing.
check_icon() {
  local app=$1 key name looks
  for key in CFBundleIcons CFBundleIcons~ipad; do
    name=$(plutil -extract "$key.CFBundlePrimaryIcon.CFBundleIconName" raw -o - "$app/Info.plist" 2>/dev/null || true)
    [ "$name" = AppIcon ] || { echo "device-app: Info.plist names no icon in $key" >&2; return 1; }
  done
  looks=$(assetutil --info "$app/Assets.car" | python3 -c '
import json, sys
print(len({(i["Idiom"], i.get("Appearance")) for i in json.load(sys.stdin) if i.get("AssetType") == "Icon Image" and i.get("Name") == "AppIcon"}))') || looks=0
  [ "$looks" = 6 ] || { echo "device-app: Assets.car has $looks of 6 pictures of the icon (iPhone and iPad; light, dark, tinted)" >&2; return 1; }
}

# check_ios_app <app> <node|direct>: fails if an app for iOS devices has not
# the keys of the Secure Enclave or no icon, or has a software key or the test
# switches.
check_ios_app() {
  local app=$1 binary text
  local binaries=("$app/DeviceApp")
  if [ "$2" = node ]; then binaries+=("$app/Frameworks/TailscaleKit.framework/TailscaleKit"); fi
  for binary in "${binaries[@]}"; do
    vtool -show-build "$binary" | grep -E "platform IOS$" >/dev/null || { echo "device-app: $binary is not for iOS" >&2; return 1; }
  done
  # The names of the types are in the binary.
  text=$(strings -a "$app/DeviceApp")
  grep "EnclaveKeys" <<<"$text" >/dev/null || { echo "device-app: the app has no keys of the Secure Enclave" >&2; return 1; }
  if grep -E "SoftwareKeys|req-demo" <<<"$text" >/dev/null; then
    echo "device-app: the app has a software key or the test switches" >&2
    return 1
  fi
  if [ "$2" = node ]; then
    grep "NodeTransport" <<<"$text" >/dev/null || { echo "device-app: the app has no own node" >&2; return 1; }
  fi
  check_icon "$app"
}
