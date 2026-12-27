#!/usr/bin/env bash
# Fails if the repository has a value or a file of the Apple account:
#
# - the project file names a team, a profile or a real bundle ID;
# - git has a profile, a certificate, an .ipa or the local file;
# - a file of the device app, or a commit of this branch, has the team or the
#   bundle ID from Config/Local.xcconfig (only where this file exists).
#
# The last check looks only at the files of the device app: the team of the
# app on the Mac is public (docs/how-to/15). No message shows a value.
# It needs only git, so it runs without Xcode.
set -euo pipefail
cd "$(dirname "$0")/../.."
placeholder=invalid.example.passierschein.device
project=device-app/DeviceApp.xcodeproj/project.pbxproj
paths=(device-app mise.toml .github ':(glob)docs/**/*geraete-app*')
failed=0
fail() {
  echo "device-app: $*" >&2
  failed=1
}

# Each value of these settings, without quotation marks. Only empty values, the
# placeholder and A38_BUNDLE_ID itself are good.
settings='(DEVELOPMENT_TEAM|DevelopmentTeam|PROVISIONING_PROFILE(_SPECIFIER)?|PRODUCT_BUNDLE_IDENTIFIER|A38_BUNDLE_ID)'
while IFS=$'\t' read -r name value; do
  case $value in
  "" | "$placeholder" | '$(A38_BUNDLE_ID)' | '$(A38_BUNDLE_ID).unittests' | '$(A38_BUNDLE_ID).uitests') ;;
  *) fail "$project has a value for $name; put it into device-app/Config/Local.xcconfig" ;;
  esac
done < <(grep -oE "$settings(\[[^]]*\])?\"? = [^;]*;" "$project" |
  sed -E 's/^([A-Za-z_0-9]+)(\[[^]]*\])?"? = "?([^";]*)"?;$/\1'$'\t''\3/')

files=$(git ls-files -- 'device-app/*.mobileprovision' 'device-app/*.ipa' 'device-app/*.p12' 'device-app/*.cer' device-app/Config/Local.xcconfig)
[ -z "$files" ] || fail "git has files of the Apple account: $files"

local_file=device-app/Config/Local.xcconfig
if [ -f "$local_file" ]; then
  for name in A38_TEAM A38_BUNDLE_ID; do
    value=$(sed -nE "s/^$name[[:space:]]*=[[:space:]]*\"?([^\"]*[^\"[:space:]])\"?[[:space:]]*$/\1/p" "$local_file" | tail -n 1)
    if [ -z "$value" ] || [ "$value" = "$placeholder" ]; then continue; fi
    files=$({ git grep -IlF -e "$value" -- "${paths[@]}" || true; git grep --cached -IlF -e "$value" -- "${paths[@]}" || true; } | sort -u)
    [ -z "$files" ] || fail "the value of $name is in: $files"
    if git rev-parse -q --verify origin/develop >/dev/null &&
      git log -p --format=%B origin/develop..HEAD -- "${paths[@]}" | grep -F -e "$value" >/dev/null; then
      fail "the value of $name is in a commit of this branch; do not push it"
    fi
  done
fi
[ "$failed" = 0 ] || exit 1
echo "device-app: no value of the Apple account in the repository"
