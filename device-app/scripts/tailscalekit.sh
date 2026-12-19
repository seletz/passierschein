#!/usr/bin/env bash
# Builds TailscaleKit.framework from a fixed commit of libtailscale, for the
# simulator into device-app/build/tailscalekit or for iOS devices into
# device-app/build/tailscalekit-device. No ready framework is downloaded. The
# build tag ts_omit_logtail removes the upload of logs to Tailscale; the
# script checks the result for the address.
#
# Nothing is signed: no identity, no Apple account, no keychain, no device.
# Xcode signs the framework for a device when it builds the app.
#
# The first run needs github.com and the Go module proxy.
#
# Usage: tailscalekit.sh [simulator|device]   (default: simulator)
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
commit=6e39932dde8ba75d13a79281cb0792d78e74e79f
src="$BUILD/libtailscale"
case ${1:-simulator} in
simulator)
  wrap=clangwrap-ios-sim-arm.sh lib=libtailscale_ios_sim.a scheme="TailscaleKit (Simulator)"
  destination="generic/platform=iOS Simulator" products=Release-iphonesimulator platform=IOSSIMULATOR out="$BUILD/tailscalekit"
  ;;
device)
  wrap=clangwrap-ios.sh lib=libtailscale_ios.a scheme="TailscaleKit (iOS)"
  destination="generic/platform=iOS" products=Release-iphoneos platform=IOS out="$BUILD/tailscalekit-device"
  ;;
*)
  echo "device-app: simulator or device, not $1" >&2
  exit 2
  ;;
esac
log="$(basename "$out").log"
if [ ! -d "$src/.git" ]; then
  mkdir -p "$src"
  git init -q "$src"
  git -C "$src" fetch -q --depth 1 https://github.com/tailscale/libtailscale.git "$commit"
  git -C "$src" checkout -q FETCH_HEAD
fi
[ "$(git -C "$src" rev-parse HEAD)" = "$commit" ] || { echo "device-app: $src is not at $commit" >&2; exit 1; }
# Go writes into the binary if the source has changes or unknown files.
[ -z "$(git -C "$src" status --porcelain)" ] || { echo "device-app: $src has changes" >&2; exit 1; }

cd "$src"
rm -rf "$lib" "swift/build" "$out"
CGO_ENABLED=1 GOOS=ios GOARCH=arm64 CC="$src/swift/script/$wrap" \
  go build -trimpath -ldflags "-w -buildid=" -tags ios,ts_omit_logtail -buildmode=c-archive -o "$lib"
(cd swift && xcodebuild build -quiet -scheme "$scheme" -derivedDataPath build -configuration Release \
  -destination "$destination" ARCHS=arm64 CODE_SIGNING_ALLOWED=NO >"$BUILD/$log" 2>&1) ||
  { tail -30 "$BUILD/$log" >&2; exit 1; }
mkdir -p "$out"
ditto "swift/build/Build/Products/$products/TailscaleKit.framework" "$out/TailscaleKit.framework"
# Not grep -q: it ends early, and pipefail then hides the hit.
if strings -a "$out/TailscaleKit.framework/TailscaleKit" | grep 'log\.tailscale\.com' >/dev/null; then
  echo "device-app: the framework has the address of the log server" >&2
  exit 1
fi
vtool -show-build "$out/TailscaleKit.framework/TailscaleKit" | grep -qE "platform $platform$" ||
  { echo "device-app: the framework is not for $platform" >&2; exit 1; }
if codesign -dvv "$out/TailscaleKit.framework" 2>&1 | grep -q '^Authority='; then
  echo "device-app: the framework has a signature" >&2
  exit 1
fi
du -sh "$out/TailscaleKit.framework"
shasum -a 256 "$out/TailscaleKit.framework/TailscaleKit"
