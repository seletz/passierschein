#!/usr/bin/env bash
# Throwaway measurements of issue 204. Run as root in a disposable VM with
# systemd, in a directory with bin/arm64 and bin/amd64. The token is an
# invented text. The programs run without a network.
set -uo pipefail
cd "$(dirname "$0")"
TOKEN=ops_beispiel_kein_token_fuer_den_spike
chmod 755 . bin bin/*
id a38 >/dev/null 2>&1 || useradd --system --create-home --shell /usr/sbin/nologin a38
id fremd >/dev/null 2>&1 || useradd --system --shell /usr/sbin/nologin fremd
P=$PWD/bin/arm64/tokenprobe

sdk() {
  echo "## SDK core"
  for arch in arm64 amd64; do unshare -n "bin/$arch/sdkstart"; echo "exit $?"; done
  echo "-- PR_SET_MDWE"; unshare -n bin/arm64/sdkstart -mdwe 2>&1 | grep -v '^$' | head -4
  echo "-- systemd MemoryDenyWriteExecute=yes"
  systemd-run --quiet --wait --pipe -p PrivateNetwork=yes -p MemoryDenyWriteExecute=yes "$PWD/bin/arm64/sdkstart" 2>&1 | head -4
  echo "-- systemd, hardened without MemoryDenyWriteExecute"
  systemd-run --quiet --wait --pipe -p PrivateNetwork=yes -p User=a38 -p NoNewPrivileges=yes -p ProtectSystem=strict \
    -p ProtectHome=yes -p PrivateTmp=yes -p LimitCORE=0 -p CapabilityBoundingSet= -p MemorySwapMax=0 \
    -p SystemCallFilter=@system-service -p ProtectProc=invisible "$PWD/bin/arm64/sdkstart" 2>&1 | head -5
}

# attack <label> <pid> <file>...: the same user, another user and root.
attack() {
  echo "-- $1"; shift
  for u in a38 fremd root; do runuser -u "$u" -- "$P" attack "$@" | sed "s/^attacker uid .*/attacker $u/"; done
}

token() {
  echo "## token"
  echo "ptrace_scope $(cat /proc/sys/kernel/yama/ptrace_scope 2>/dev/null || echo none), swap: $(swapon --show --noheadings | wc -l) devices"
  F=/home/a38/onepassword-token
  install -o a38 -g a38 -m 600 /dev/null $F; printf %s "$TOKEN" >$F
  systemd-run --quiet --unit=t-file -p User=a38 "$P" hold -file $F; sleep 1
  attack "file 0600, default process" "$(systemctl show -P MainPID t-file)" $F
  systemctl stop t-file; rm -f $F
  printf %s "$TOKEN" | systemd-run --quiet --pipe --unit=t-stdin -p User=a38 "$P" hold -nodump & sleep 2
  attack "stdin, not dumpable" "$(systemctl show -P MainPID t-stdin)" $F
  systemctl stop t-stdin; wait
  mkdir -p /etc/credstore.encrypted
  C=/etc/credstore.encrypted/a38-token
  echo "has-tpm2: $(systemd-creds has-tpm2 2>&1 | head -1)"
  printf %s "$TOKEN" | systemd-creds encrypt --with-key=host --name=a38-token - $C
  echo "credential file: $(stat -c '%U %a %s bytes' $C); host key: $(stat -c '%U %a' /var/lib/systemd/credential.secret)"
  systemd-run --quiet --unit=t-cred -p User=a38 -p LoadCredentialEncrypted=a38-token:$C "$P" hold -nodump -file /run/credentials/t-cred.service/a38-token; sleep 1
  echo "mount: $(findmnt -no FSTYPE,OPTIONS /run/credentials/t-cred.service)"
  attack "systemd credential" "$(systemctl show -P MainPID t-cred)" $C /run/credentials/t-cred.service/a38-token
  systemctl stop t-cred; ls /run/credentials/t-cred.service 2>&1 | head -1
  echo "-- copied disk: credential file and host key together"
  systemd-creds decrypt --name=a38-token $C - | grep -c "$TOKEN"
  mv /var/lib/systemd/credential.secret /root/credential.secret.away
  echo "-- credential file without the host key"
  systemd-creds decrypt --name=a38-token $C - 2>&1 | tail -1
  mv -f /root/credential.secret.away /var/lib/systemd/credential.secret
  rm -f $C
}

"$@"
