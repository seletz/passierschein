#!/usr/bin/env bash
# Checks that a build for a device has no code for a software key:
#
# - only App/SoftwareKeys.swift and the test switches name a software key, and
#   both files are completely inside "#if ... targetEnvironment(simulator)";
# - EnclaveKeys.swift asks for the current biometry and never permits the
#   passcode.
#
# device-app/scripts/check.sh compiles the code of the Secure Enclave.
set -euo pipefail
cd "$(dirname "$0")/.."
fail() {
  echo "device-app: $*" >&2
  exit 1
}

for file in App/SoftwareKeys.swift App/TestSwitches.swift; do
  head -n 1 "$file" | grep -qE '^#if (DEBUG && )?targetEnvironment\(simulator\)$' || fail "$file does not start with #if targetEnvironment(simulator)"
  tail -n 1 "$file" | grep -qx '#endif' || fail "$file does not end with #endif"
  # One condition over the whole file: no #else, no second #if.
  [ "$(grep -cE '^ *#(if|else|elseif|endif)' "$file")" = 2 ] || fail "$file has more than one condition"
done

# A software key of CryptoKit has the same name without "SecureEnclave.".
found=$(grep -nE 'P256\.Signing\.PrivateKey|SecKeyCreateRandomKey|SoftwareKeys' Core/*.swift App/*.swift |
  grep -v '^App/SoftwareKeys.swift:' | grep -v 'SecureEnclave\.P256\.Signing\.PrivateKey' || true)
[ -z "$found" ] || fail "software key outside App/SoftwareKeys.swift: $found"

grep -q 'biometryCurrentSet' App/EnclaveKeys.swift || fail "the approval key does not ask for the current biometry"
found=$(grep -nE 'devicePasscode|userPresence|biometryAny|deviceOwnerAuthentication\b' Core/*.swift App/*.swift || true)
[ -z "$found" ] || fail "a weaker condition for the key: $found"
echo "device-app sources: software keys only in the simulator branch, biometryCurrentSet without passcode"
