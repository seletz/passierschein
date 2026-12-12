# Tailnet request spike

This folder contains throwaway code for issue #181.
It is not production code. Do not use it in the product.

The code never joins a real tailnet. Each test starts its own tailnets in
the test process: a `testcontrol` server and a DERP and STUN server on
`127.0.0.1` per world (`tailscale.com/tstest/integration`). All data is
invented (`welt-a`, `welt-b`, `vm-beispiel`, `beispielprojekt`). The backend
is a map with invented values.

The report is in `docs/explanation/spikes/70-anfrage-ueber-das-tailnet.md`.

## Files

| File | Content |
|---|---|
| `broker.go` | Spike daemon: one listener per world, identity from WhoIs, fake backend, approval stub, audit entries |
| `notice.go` | Option O2: one-way notice to pa over a Unix socket |
| `stream.go` | Option O3 over a byte relay: TLS 1.3 with pinned ed25519 keys |
| `envelope.go` | Option O3 over a store-and-poll relay: sealed and signed messages |
| `o1_test.go` | Two worlds, one daemon process, WhoIs checks; state after a join with a join key |
| `o2_test.go` | Notice with names only; pa absent or stuck |
| `o3_test.go` | Relay that reads, flips a bit, terminates TLS, forges a key, replays |
| `cmd/sizeprobe` | Links `tsnet` for the size and dependency measurement; never starts a node |
| `cmd/baseline` | Reference binary with `net/http`, `crypto/tls`, `encoding/json` |

## Run

```sh
go test -count=1 -v . 2>&1 | grep measured
CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o bin/probe-linux ./cmd/sizeprobe
GOOS=linux CGO_ENABLED=0 go list -deps ./cmd/sizeprobe | grep -iE "onepassword|purego|keychain"
govulncheck ./...
```
