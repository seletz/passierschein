#!/usr/bin/env bash
# Builds TailscaleKit.framework without a signature from a fixed commit of
# libtailscale. The build tag ts_omit_logtail removes the upload of logs to
# Tailscale (report 81).
#
# Usage: scripts/build-tailscalekit.sh <simulator|device> <work-dir>
set -euo pipefail
commit=6e39932dde8ba75d13a79281cb0792d78e74e79f
case $1 in
simulator) wrap=clangwrap-ios-sim-arm.sh lib=libtailscale_ios_sim.a scheme="TailscaleKit (Simulator)" dest="generic/platform=iOS Simulator" ;;
device) wrap=clangwrap-ios.sh lib=libtailscale_ios.a scheme="TailscaleKit (iOS)" dest="generic/platform=iOS" ;;
*) echo "usage: $0 <simulator|device> <work-dir>" >&2; exit 2 ;;
esac
mkdir -p "$2"
src=$(cd "$2" && pwd)/libtailscale
if [ ! -d "$src" ]; then
  git init -q "$src"
  git -C "$src" fetch -q --depth 1 https://github.com/tailscale/libtailscale.git "$commit"
  git -C "$src" checkout -q FETCH_HEAD
fi
test "$(git -C "$src" rev-parse HEAD)" = "$commit"
cd "$src"
rm -f "$lib"
CGO_ENABLED=1 GOOS=ios GOARCH=arm64 CC="$src/swift/script/$wrap" \
  go build -ldflags -w -tags ios,ts_omit_logtail -buildmode=c-archive -o "$lib"
cd swift
xcodebuild build -quiet -scheme "$scheme" -derivedDataPath build -configuration Release \
  -destination "$dest" ARCHS=arm64 CODE_SIGNING_ALLOWED=NO
find "$PWD/build/Build/Products" -maxdepth 2 -name TailscaleKit.framework
