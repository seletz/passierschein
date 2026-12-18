#!/usr/bin/env bash
# Builds TailscaleKit.framework for the simulator from a fixed commit of
# libtailscale into device-app/build/tailscalekit. No ready framework is
# downloaded, nothing is signed. The build tag ts_omit_logtail removes the
# upload of logs to Tailscale; the script checks the result for the address.
#
# The first run needs github.com and the Go module proxy.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_xcode
commit=6e39932dde8ba75d13a79281cb0792d78e74e79f
src="$BUILD/libtailscale"
out="$BUILD/tailscalekit"
if [ ! -d "$src/.git" ]; then
  mkdir -p "$src"
  git init -q "$src"
  git -C "$src" fetch -q --depth 1 https://github.com/tailscale/libtailscale.git "$commit"
  git -C "$src" checkout -q FETCH_HEAD
fi
[ "$(git -C "$src" rev-parse HEAD)" = "$commit" ] || { echo "device-app: $src is not at $commit" >&2; exit 1; }
[ -z "$(git -C "$src" status --porcelain --untracked-files=no)" ] || { echo "device-app: $src has changes" >&2; exit 1; }

cd "$src"
rm -rf libtailscale_ios_sim.a swift/build "$out"
CGO_ENABLED=1 GOOS=ios GOARCH=arm64 CC="$src/swift/script/clangwrap-ios-sim-arm.sh" \
  go build -trimpath -ldflags "-w -buildid=" -tags ios,ts_omit_logtail -buildmode=c-archive -o libtailscale_ios_sim.a
(cd swift && xcodebuild build -quiet -scheme "TailscaleKit (Simulator)" -derivedDataPath build -configuration Release \
  -destination "generic/platform=iOS Simulator" ARCHS=arm64 CODE_SIGNING_ALLOWED=NO >"$BUILD/tailscalekit.log" 2>&1) ||
  { tail -30 "$BUILD/tailscalekit.log" >&2; exit 1; }
mkdir -p "$out"
ditto swift/build/Build/Products/Release-iphonesimulator/TailscaleKit.framework "$out/TailscaleKit.framework"
if strings -a "$out/TailscaleKit.framework/TailscaleKit" | grep -q 'log\.tailscale\.com'; then
  echo "device-app: the framework has the address of the log server" >&2
  exit 1
fi
shasum -a 256 "$out/TailscaleKit.framework/TailscaleKit"
