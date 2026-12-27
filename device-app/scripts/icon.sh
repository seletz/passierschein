#!/usr/bin/env bash
# Draws the app icon of the device app from the source of the icon on the Mac
# (app/Icon/render-icon.swift, D69), or checks that the pictures in the
# repository are those of the source.
#
# Usage: icon.sh [check]
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
case ${1:-write} in
write | check) mode=${1:-write} ;;
*) echo "device-app: check or no argument, not $1" >&2; exit 2 ;;
esac
source="$ROOT/app/Icon/render-icon.swift"
work="$BUILD/icon"
rm -rf "$work"
mkdir -p "$work"

# The drawing part ends at "MARK: - Output". The function "plate" goes out:
# device-app/Icon/main.swift has the one for iOS.
[ "$(grep -c '^// MARK: - Output$' "$source")" = 1 ] && [ "$(grep -c '^func plate(' "$source")" = 1 ] || {
  echo "device-app: $source has another structure; adapt device-app/scripts/icon.sh" >&2
  exit 1
}
awk '/^\/\/ MARK: - Output$/ { exit }
  /^func plate\(/ { skip = 1 }
  !skip { print }
  skip && /^}$/ { skip = 0 }' "$source" >"$work/drawing.swift"

xcrun --sdk macosx swiftc -O -o "$work/ios-icon" "$work/drawing.swift" "$ROOT/device-app/Icon/main.swift"
"$work/ios-icon" "$mode" "$ROOT/device-app/App/Assets.xcassets/AppIcon.appiconset"
echo "device-app: icon $mode, light, dark and tinted, from app/Icon/render-icon.swift"
