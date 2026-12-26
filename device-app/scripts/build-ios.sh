#!/usr/bin/env bash
# Builds the app for iOS devices without a signature, to find errors that a
# build for the simulator cannot show. The result cannot run on a device.
#
# No signing identity, no Apple account, no profile, no keychain, no device:
# CODE_SIGNING_ALLOWED=NO stops each step that signs. Never add
# -allowProvisioningUpdates here.
#
# Usage: build-ios.sh [node]   node: with the own node in the tailnet (after
#                              mise run device-app:tailscalekit:device)
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
fail() {
  echo "device-app: $*" >&2
  exit 1
}
bash "$ROOT/device-app/scripts/check-sources.sh"
kind=${1:-direct}
args=()
case $kind in
direct) ;;
node)
  kit="$BUILD/tailscalekit-device"
  [ -d "$kit/TailscaleKit.framework" ] || fail "no $kit/TailscaleKit.framework; run mise run device-app:tailscalekit:device"
  args=("A38_TAILSCALEKIT_DIR=$kit")
  ;;
*) fail "node or no argument, not $kind" ;;
esac
# Start from nothing, so that an old result never passes the checks.
rm -rf "$BUILD/ios-$kind"
xcode "build-ios-$kind" build -configuration Release -derivedDataPath "$BUILD/ios-$kind" \
  -destination "generic/platform=iOS" CODE_SIGNING_ALLOWED=NO ${args[@]+"${args[@]}"}

app="$BUILD/ios-$kind/Build/Products/Release-iphoneos/DeviceApp.app"
check_ios_app "$app" "$kind"
binaries=("$app/DeviceApp")
if [ "$kind" = node ]; then binaries+=("$app/Frameworks/TailscaleKit.framework/TailscaleKit"); fi
for binary in "${binaries[@]}"; do
  if codesign -dvv "$binary" 2>&1 | grep '^Authority=' >/dev/null; then fail "$binary has a signature"; fi
done
[ ! -e "$app/embedded.mobileprovision" ] || fail "the app has a profile"
echo "device-app: builds for iOS, not signed, Secure Enclave keys only"
du -sh "$app"
