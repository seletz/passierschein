#!/usr/bin/env bash
# Throwaway runs of the real a38 in the VM of issue 204: the linux build of
# the branch (a38), a build of a copy with the 1Password files switched on
# for linux (a38-port), and two daemons with the fake backend. No token and
# no network: the token file holds an invented text.
set -uo pipefail
cd "$(dirname "$0")"
B=$PWD/bin/arm64
W=/home/a38/lauf
rm -rf $W; install -d -o a38 -g a38 -m 700 $W

# config <name> <vault>
config() {
  install -d -o a38 -g a38 -m 700 "$W/$1" "$W/$1/run" "$W/$1/beispielprojekt"
  cat >"$W/$1/config.yaml" <<YAML
version: 1
vaults:
  - {name: $2, environment: dev, account: beispiel}
projects:
  - name: beispielprojekt
    paths: [$W/projekt]
    vaults: [$2]
paths:
  socket_dir: $W/$1/run
  audit_file: $W/$1/audit.db
bundle: {window: 100ms}
backend:
  onepassword:
    accounts:
      - {name: beispiel, token_source: file, token_file: $W/token}
YAML
  cat >"$W/$1/fake.yaml" <<YAML
vaults:
  - name: $2
    items:
      - name: datenbank-dev
        fields:
          - {name: password, value: erfunden-$1}
YAML
  chown -R a38:a38 "$W/$1"; chmod 600 "$W/$1/config.yaml"
}
as() { runuser -u a38 -- env HOME=/home/a38 "$@"; }

# ask <daemon> <vault>: one request through a38 mcp; prints the answer
ask() {
  { cat <<JSON
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"request_credentials","arguments":{"references":["op://$2/datenbank-dev/password"],"task":"spike","reason":"spike"}}}
JSON
    sleep 3; } | (cd $W/projekt && as "$B/a38" mcp --config "$W/$1/config.yaml" --session-name spike 2>&1) | grep '"id":2' | cut -c1-420
}

install -d -o a38 -g a38 -m 700 $W/projekt
config mac beispiel.app.k8s-dev
config vm anderes.beispiel.k8s-dev
install -o a38 -g a38 -m 600 /dev/null $W/token; echo ops_beispiel_kein_token >$W/token

echo "## linux build of the branch"
as "$B/a38" serve --config $W/vm/config.yaml --backend 1password --ui app; echo "exit $?"
as "$B/a38" service install 2>&1 | head -2
as "$B/a38" tui --config $W/vm/config.yaml 2>&1 | head -2
as "$B/a38" selftest sdk-core 2>&1 | head -2
echo "## build with the 1Password files switched on"
as unshare -rn "$B/a38-port" selftest sdk-core 2>&1 | head -3
as timeout 12 unshare -rn "$B/a38-port" serve --config $W/vm/config.yaml --backend 1password --ui app 2>&1 | cut -c1-330
echo "## two daemons"
for d in mac vm; do
  as "$B/a38" serve --config $W/$d/config.yaml --backend fake --fake-file $W/$d/fake.yaml --ui auto-approve >"/tmp/$d.log" 2>&1 &
done
sleep 2
echo "-- daemon mac, its vault";        ask mac beispiel.app.k8s-dev
echo "-- daemon mac, vault of vm";      ask mac anderes.beispiel.k8s-dev
echo "-- daemon vm, its vault";         ask vm anderes.beispiel.k8s-dev
echo "-- daemon vm, vault of mac";      ask vm beispiel.app.k8s-dev
pkill -f "serve --config $W/mac" ; sleep 1
echo "-- daemon mac is off";            ask mac beispiel.app.k8s-dev
echo "-- daemon vm still serves";       ask vm anderes.beispiel.k8s-dev
pkill -f "serve --config $W/vm"; sleep 1
for d in mac vm; do echo "-- audit of $d"; as "$B/a38" audit list --config $W/$d/config.yaml 2>&1 | cut -c1-170; as "$B/a38" audit verify --config $W/$d/config.yaml 2>&1 | tail -1; done
