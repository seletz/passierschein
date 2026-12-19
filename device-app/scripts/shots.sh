#!/usr/bin/env bash
# Takes a picture of each state of the app with invented data. The app shows
# fixed states (test switch -demo) and connects to nothing. Build first.
#
# Usage: shots.sh <iphone|ipad> <light|dark> <folder> [text size]
#   text size: a value of "xcrun simctl ui <udid> content_size", for example
#   accessibility-extra-extra-extra-large; default large
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
kind=$1 mode=$2 out=$3 size=${4:-large}
mkdir -p "$out"
udid=$(simulator "$kind")
xcrun simctl bootstatus "$udid" -b >/dev/null
xcrun simctl install "$udid" "$BUILD/direct/Build/Products/Debug-iphonesimulator/DeviceApp.app"
xcrun simctl ui "$udid" appearance "$mode"
xcrun simctl ui "$udid" content_size "$size"
xcrun simctl status_bar "$udid" override --time 9:41 --batteryState charged --batteryLevel 100 --wifiBars 3 --cellularBars 4
trap 'xcrun simctl ui "$udid" content_size large; xcrun simctl ui "$udid" appearance light' EXIT

shot() { # <name> <launch arguments...>
  local name=$1
  shift
  xcrun simctl launch --terminate-running-process "$udid" "$APP_ID" "$@" >/dev/null
  sleep 1.5
  xcrun simctl io "$udid" screenshot "$out/$kind-$mode-$name.png" 2>/dev/null
}
shot 01-credentials -demo credentials
shot 02-credentials-selected -demo credentials -selected YES -end YES
shot 03-command -demo command
shot 04-command-selected -demo command -selected YES -end YES
shot 05-once -demo once -selected YES -end YES
shot 06-many -demo many -end YES
shot 07-refused -demo refused
shot 08-deviation -demo deviation
shot 09-once-top -demo once
for state in enrol compare idle approved denied expired decided gone unknown unreachable no-connection bad-offer unavailable incompatible removed not-accepted; do
  shot "10-$state" -demo "$state"
done
echo "$out: $(find "$out" -name "$kind-$mode-*.png" | wc -l | tr -d ' ') pictures"
