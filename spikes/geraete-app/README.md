# Device app prototype

This folder contains throwaway code for issue #208.
It is not production code. Do not use it in the product.

All data is invented. The stub listens on the loopback interface; only
`scripts/device-test.sh` (for the owner) opens it to the local network. The
simulator build has software keys and no call of LocalAuthentication or of
the keychain. No developer account, no signing identity, no real tailnet.

The report is in `docs/explanation/spikes/83-prototyp-der-geraete-app.md`.

## Files

| File | Content |
|---|---|
| `signing.go`, `broker.go` | Signed request, checks of the decision (copy of `spikes/app-auf-geraet`, extended) |
| `enrol.go`, `http.go` | Enrolment with a one-time code, the three calls of the app |
| `cmd/stub` | The daemon stub; one JSON line per event with the durations |
| `ios/App` | SwiftUI app for iPhone and iPad, three templates, three gestures |
| `ios/UITests` | Round trip against the stub; touches that must not approve |
| `tailnet/` | Own Go module: node `a38-freigabe` (`relay`) and an invented tailnet for the test |
| `scripts/` | Build, round trip, screenshots, TailscaleKit; `device-*.sh` only for the owner |

## Run

```sh
go test -count=1 ./...
xcrun simctl create a38-spike-208-iphone "iPhone 18 Pro"   # prints the UDID
scripts/build-app.sh
scripts/roundtrip.sh <udid> 8765
scripts/shots.sh <udid> iphone light /tmp/shots
```

With the own node of the app, in a tailnet on 127.0.0.1:

```sh
scripts/build-tailscalekit.sh simulator /tmp/tailscalekit   # prints the path
scripts/build-app.sh <folder of TailscaleKit.framework>
scripts/roundtrip.sh <udid> 8765 node
```

Launch arguments of the app: `-template A|B|C`, `-gesture hold` (template A),
`-demo credentials|command` (static offer), `-selected YES`, `-end YES`,
`-sheet YES`, `-step 0|1|2`.
