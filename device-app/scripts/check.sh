#!/usr/bin/env bash
# Checks that no value of the Apple account is in the repository and tests the
# Ad Hoc script with stand-ins. It compares the icon with its source. Then it
# compiles what the normal simulator build leaves out: the code of the Secure
# Enclave (condition A38_COMPILE_ENCLAVE) and the release configuration. It
# signs nothing.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
bash "$ROOT/device-app/scripts/repo-check.sh"
python3 "$ROOT/device-app/scripts/adhoc_test.py"
need_xcode
bash "$ROOT/device-app/scripts/check-sources.sh"
bash "$ROOT/device-app/scripts/icon.sh" check
xcode check-enclave build -configuration Release -derivedDataPath "$BUILD/check" \
  -destination "generic/platform=iOS Simulator" ARCHS=arm64 CODE_SIGN_IDENTITY=- A38_CONDITIONS=A38_COMPILE_ENCLAVE
app="$BUILD/check/Build/Products/Release-iphonesimulator/DeviceApp.app"
# Not grep -q: it ends early, and pipefail then hides the hit.
if strings -a "$app/DeviceApp" | grep "req-demo" >/dev/null; then
  echo "device-app: the release build has the test switches" >&2
  exit 1
fi
echo "device-app: Secure Enclave code compiles, the release build has no test switches"
