# Linux daemon spike

This folder contains throwaway code for issue #204.
It is not production code. Do not use it in the product.

The code never uses a real token, a vault, a tailnet or a device. The token
is an invented text. A fake server in the same process plays 1Password.

| File | Content |
|---|---|
| `daemon.go`, `daemon_test.go` | Model: locked start, token over stdin, unlock by a device, enrolment and loss of a device without a Mac |
| `cmd/sdkstart` | Real core of the 1Password SDK against the fake server (copy from `spikes/sdk-sitzung`) |
| `cmd/tokenprobe` | Holds an invented token; an attacker process searches memory, environment and files |
| `vm/measure.sh` | Runs both programs in a disposable VM with systemd (root) |
| `vm/a38.sh` | Runs the real `a38` in the same VM, also as two daemons with the fake backend |

```sh
go test -count=1 -v .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o "$OUT/bin/arm64/" ./cmd/...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/bin/amd64/" ./cmd/...
```

Copy `vm/*.sh` next to `bin/` into the VM and run `measure.sh sdk` and
`measure.sh token` as root. `a38.sh` also needs `bin/arm64/a38` (the linux
build of `./cmd/a38`) and `bin/arm64/a38-port`. For `a38-port`, change the build
constraints of `sdk_*.go`, `serve_onepassword_*.go` and `selftest_*.go` in a
copy of the repository, so that the darwin files also build on linux.

The report is in `docs/explanation/spikes/82-daemon-auf-linux.md`.
