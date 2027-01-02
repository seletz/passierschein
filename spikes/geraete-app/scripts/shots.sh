#!/usr/bin/env bash
# Takes the screenshots of the templates on one simulator in one appearance.
# The app shows static offers; it needs no stub.
#
# Usage: scripts/shots.sh <simulator-udid> <iphone|ipad> <light|dark> <out-dir> [name-prefix]
set -euo pipefail
cd "$(dirname "$0")/.."
udid=$1 kind=$2 mode=$3 out=$4 only=${5:-}
app=invalid.example.a38-geraete-app.spike208
mkdir -p "$out"
xcrun simctl bootstatus "$udid" -b >/dev/null
xcrun simctl install "$udid" ios/build/Build/Products/Debug-iphonesimulator/A38Device.app
xcrun simctl ui "$udid" appearance "$mode"
xcrun simctl status_bar "$udid" override --time 9:41 --batteryState charged --batteryLevel 100 --wifiBars 3 --cellularBars 4

shot() { # name arguments...
  local name=$1
  shift
  if [[ $name != "$only"* ]]; then return; fi
  xcrun simctl launch --terminate-running-process "$udid" "$app" "$@" >/dev/null
  sleep 2
  xcrun simctl io "$udid" screenshot "$out/$name.png" 2>/dev/null
}
for request in credentials command; do
  p="$kind-$mode-$request"
  if [ "$kind" = iphone ]; then
    shot "a-1-$p" -template A -demo "$request"
    shot "a-2-$p" -template A -demo "$request" -selected YES -end YES
    shot "a-3-$p" -template A -demo "$request" -selected YES -end YES -gesture hold
    shot "b-1-$p" -template B -demo "$request" -selected YES
    shot "b-2-$p" -template B -demo "$request" -selected YES -sheet YES
    shot "c-1-$p" -template C -demo "$request" -selected YES -step 0
    shot "c-2-$p" -template C -demo "$request" -selected YES -step 1
    shot "c-3-$p" -template C -demo "$request" -selected YES -step 2
  else
    shot "a-1-$p" -template A -demo "$request" -selected YES
    shot "a-3-$p" -template A -demo "$request" -selected YES -gesture hold
    shot "b-1-$p" -template B -demo "$request" -selected YES
    shot "c-2-$p" -template C -demo "$request" -selected YES -step 1
    shot "c-3-$p" -template C -demo "$request" -selected YES -step 2
  fi
done
