#!/usr/bin/env bash
# Builds and signs the app with its own node for one iPhone or iPad of the
# owner. Only the owner runs this task: it uses the Apple account of Xcode and
# the signing key in the keychain, so macOS can ask for access. It installs
# nothing.
#
# There is no default for the team, the bundle ID and the device: without
# them the script ends before it starts xcodebuild. Never write them into the
# project or a commit.
#
# With --provisioning Xcode can change the Apple account: it registers the
# device and makes an app ID, a profile and, if necessary, a certificate.
#
# Usage: build-device.sh <team ID> <bundle ID> <device ID> [--provisioning]
set -euo pipefail
source "$(dirname "$0")/lib.sh"
usage() {
  echo "device-app: $*" >&2
  echo "Usage: mise run device-app:build:device -- <team ID> <bundle ID> <device ID> [--provisioning]" >&2
  echo "Nothing is built or signed." >&2
  exit 2
}
[ "$#" = 3 ] || { [ "$#" = 4 ] && [ "$4" = --provisioning ]; } || usage "the team ID, the bundle ID and the device ID are necessary"
team=$1 bundle=$2 device=$3
[[ $team =~ ^[A-Z0-9]{10}$ ]] || usage "a team ID has 10 capital letters and digits"
[[ $bundle =~ ^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$ ]] || usage "the bundle ID is not valid"
[ "$bundle" != "$APP_ID" ] || usage "$APP_ID is only a placeholder"
[[ $device =~ ^[A-Za-z0-9-]{20,}$ ]] || usage "the device ID is not valid"
need_xcode
kit="$BUILD/tailscalekit-device"
[ -d "$kit/TailscaleKit.framework" ] || usage "no $kit/TailscaleKit.framework; run mise run device-app:tailscalekit:device"
bash "$ROOT/device-app/scripts/check-sources.sh"
args=()
if [ "$#" = 4 ]; then args=(-allowProvisioningUpdates); fi
# Start from nothing, so that an old result never passes the checks.
rm -rf "$BUILD/device"
xcode build-device build -configuration Release -derivedDataPath "$BUILD/device" -destination "id=$device" \
  DEVELOPMENT_TEAM="$team" A38_BUNDLE_ID="$bundle" A38_TAILSCALEKIT_DIR="$kit" ${args[@]+"${args[@]}"}
app="$BUILD/device/Build/Products/Release-iphoneos/DeviceApp.app"
check_ios_app "$app" node
codesign --verify --deep --strict "$app" || { echo "device-app: the signature is not valid" >&2; exit 1; }
[ -e "$app/embedded.mobileprovision" ] || { echo "device-app: the app has no profile" >&2; exit 1; }
echo "device-app: signed, not installed: $app"
