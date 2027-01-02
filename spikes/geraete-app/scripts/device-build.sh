#!/usr/bin/env bash
# FOR THE OWNER. Signs the app for one real device, installs it and starts it.
# It CHANGES the Apple account of the team: Xcode registers the device and
# creates an App ID and a development profile and, if there is none, an
# "Apple Development" certificate with a new key in the login keychain.
# A keychain dialog is possible.
#
# Usage: TEAM=<team-id> DEVICE=<udid> scripts/device-build.sh
set -euo pipefail
cd "$(dirname "$0")/.."
app=ios/build-device/Build/Products/Debug-iphoneos/A38Device.app
if xcrun devicectl device info lockState --device "$DEVICE" | grep -q "passcodeRequired: true"; then
  echo "The device is locked. Unlock it and start again." >&2
  exit 1
fi
xcodebuild build -quiet -project ios/A38Device.xcodeproj -scheme A38Device -derivedDataPath ios/build-device \
  -destination "id=$DEVICE" DEVELOPMENT_TEAM="$TEAM" -allowProvisioningUpdates
xcrun devicectl device install app --device "$DEVICE" "$app"
xcrun devicectl device process launch --device "$DEVICE" --terminate-existing \
  "$(plutil -extract CFBundleIdentifier raw "$app/Info.plist")"
