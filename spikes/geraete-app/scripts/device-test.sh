#!/usr/bin/env bash
# FOR THE OWNER. Starts the stub for the test with a real device and starts
# the installed app, which enrols itself. Run it in a terminal: the stub asks
# for the fingerprint of the device.
#
# The stub listens on the local network without TLS. It has invented data
# only. Stop it with ctrl-c after the test.
#
# Usage: DEVICE=<udid> scripts/device-test.sh [button|hold]
set -euo pipefail
cd "$(dirname "$0")/.."
bundle=invalid.example.a38-geraete-app.spike208
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/stub" ./cmd/stub
(
  for _ in $(seq 100); do
    if [ -s "$tmp/payload" ]; then break; fi
    sleep 0.1
  done
  env=$(python3 -c 'import json,sys; print(json.dumps({"A38_RESET":"1","A38_AUTO":"1","A38_ENROL":open(sys.argv[1]).read()}))' "$tmp/payload")
  xcrun devicectl -q device process launch --device "$DEVICE" --terminate-existing \
    --environment-variables "$env" "$bundle" -template A -gesture "${1:-hold}"
) &
"$tmp/stub" -lan -addr 0.0.0.0:8765 -url "http://$(scutil --get LocalHostName).local:8765" \
  -payload-file "$tmp/payload" -delay 10s -requests credentials,command,credentials,command,credentials,command
