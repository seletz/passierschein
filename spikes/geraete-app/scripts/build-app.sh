#!/usr/bin/env bash
# Builds the app and its UI test for the simulator.
#
# Usage: scripts/build-app.sh [folder of TailscaleKit.framework]
# With the folder the app gets its own node (build folder ios/build-node).
set -euo pipefail
cd "$(dirname "$0")/.."
out=ios/build
args=()
if [ "$#" -gt 0 ]; then
  out=ios/build-node
  args=(-xcconfig ios/node.xcconfig "A38_TAILSCALEKIT_DIR=$1")
fi
xcodebuild build-for-testing -quiet -project ios/A38Device.xcodeproj -scheme A38Device \
  -derivedDataPath "$out" -destination "generic/platform=iOS Simulator" ARCHS=arm64 ${args[@]+"${args[@]}"}
du -sh "$out/Build/Products/Debug-iphonesimulator/A38Device.app"
