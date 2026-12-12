# Approval on a device spike

This folder contains throwaway code for issue #184.
It is not production code. Do not use it in the product.

The code never creates a real passkey, never opens a browser, never joins a
tailnet and never shows a Touch ID prompt. A software authenticator in the
tests stands for the browser and the device. A function stands for Touch ID
at the Mac and for WhoIs. All data is invented (`welt-a`, `vm-beispiel`,
`geraet-beispiel`, `beispielprojekt`). The backend is a map with invented
values.

The report is in `docs/explanation/spikes/80-freigabe-auf-einem-geraet.md`.

## Files

| File | Content |
|---|---|
| `daemon.go` | Spike daemon: requests, view hash, binding and challenge, assertion check, fake backend, audit entries |
| `enrol.go` | Enrolment: window after Touch ID at the Mac, code, registration, confirmation of the fingerprint at the Mac |
| `http.go` | Device page and API on its own listener |
| `static/freigabe.js` | Page script; no test runs it |
| `softauth_test.go` | Software authenticator: ES256, attestation none, flags UP, UV, BE, BS, counter |
| `approval_test.go` | Valid approval and denial; replay, changed view hash, larger scope, wrong origin, wrong RP ID, no UV, other request, expiry, delay, counter |
| `enrol_test.go` | Enrolment window, code, origin, UV, synced passkey, confirmation |
| `http_test.go` | Page and API over HTTP |
| `cmd/sizeprobe` | Links the spike daemon for the size measurement |
| `cmd/baseline` | Reference binary with `net/http`, `crypto/ecdsa`, `encoding/json`, `html/template` |

## Run

```sh
go test -count=1 -v . 2>&1 | grep measured
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/probe ./cmd/sizeprobe
govulncheck ./...
```
