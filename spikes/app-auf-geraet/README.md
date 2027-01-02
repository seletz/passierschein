# App on a device spike

This folder contains throwaway code for issue #197.
It is not production code. Do not use it in the product.

The code never talks to a real push service, never uses a real device, a real
passkey, a developer account or a tailnet. The push service is a server of the
test on 127.0.0.1. The key of the device is a software key. All data is
invented.

The report is in `docs/explanation/spikes/81-app-fuer-die-freigabe-auf-dem-geraet.md`.

## Files

| File | Content |
|---|---|
| `binding.go` | Offer signed by the daemon, binding signed by the device, checks of the decision |
| `webpush.go` | Web Push (RFC 8291, RFC 8292) and APNs sender, allowlist of push hosts |
| `web.go`, `static/` | Embedded single-page app with manifest and service worker |
| `*_test.go` | Replay, changed hash, wrong request and more; bytes that leave the daemon |
| `browser_check.py`, `cmd/demo` | Runs the app in a headless Chromium; hands the push event to the service worker locally |
| `swift/softsign.swift` | Makes `testdata/cryptokit.json` with CryptoKit and a software key in memory |
| `swift/ApprovalKey.sketch.swift` | Sketch for the Secure Enclave, not built, not run |
| `knoten/` | Own Go module: a tsnet node as the app would use it (join, restart from state, state file, two tailnets), against the test control server of Tailscale on 127.0.0.1 |

## Run

```sh
go test -count=1 -v . 2>&1 | grep measured
go build -o /tmp/a38-spike-demo ./cmd/demo
go -C knoten test -count=1 -v . 2>&1 | grep measured
uvx --with playwright==1.66.0 python browser_check.py /tmp/a38-spike-demo /tmp/a38-spike-app.png
```
