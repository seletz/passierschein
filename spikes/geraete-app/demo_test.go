package geraeteapp

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "write the demo offers of the app")

// TestDemoOffers keeps the static offers of the screenshots equal to the
// samples of the stub.
func TestDemoOffers(t *testing.T) {
	for name, r := range Samples() {
		want, err := json.MarshalIndent(Offer{Version: 1, DeviceKey: "demo", RequestID: r.ID, Facts: r.Facts, Claims: r.Claims,
			IssuedAt: t0.Unix(), ExpiresAt: t0.Add(ttl).Unix(), Nonce: "demo"}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, '\n')
		file := "ios/App/demo-" + name + ".json"
		if *update {
			if err := os.WriteFile(file, want, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs from the sample (%v): run go test -run TestDemoOffers -update", file, err)
		}
	}
}
