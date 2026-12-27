#!/usr/bin/env bash
# Builds the device app and its tests for the simulator, without a signing
# identity. With "node" the app gets its own node in the tailnet
# (TailscaleKit; mise run device-app:tailscalekit builds it first).
#
# Usage: build.sh [node]
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
bash "$ROOT/device-app/scripts/check-sources.sh"
kind=${1:-direct}
args=()
if [ "$kind" = node ]; then
  kit="$BUILD/tailscalekit"
  if [ ! -d "$kit/TailscaleKit.framework" ]; then
    echo "device-app: no $kit/TailscaleKit.framework; run mise run device-app:tailscalekit" >&2
    exit 1
  fi
  args=("A38_TAILSCALEKIT_DIR=$kit")
fi
xcode "build-$kind" build-for-testing -derivedDataPath "$BUILD/$kind" \
  -destination "generic/platform=iOS Simulator" ARCHS=arm64 CODE_SIGN_IDENTITY=- ${args[@]+"${args[@]}"}
app="$BUILD/$kind/Build/Products/Debug-iphonesimulator/DeviceApp.app"
check_icon "$app"
du -sh "$app"
