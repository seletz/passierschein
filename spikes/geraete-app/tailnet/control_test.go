// Package tailnet starts an invented tailnet for the app in the simulator:
// the test control server and the test DERP server of Tailscale on
// 127.0.0.1. No real tailnet is involved. The setup is a copy of
// spikes/app-auf-geraet/knoten of report 81.
package tailnet

import (
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"tailscale.com/net/netns"
	"tailscale.com/tailcfg"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

// TestServeControl is not a test: scripts/roundtrip-node.sh runs it as a
// server. It writes its URL to A38_CONTROL_FILE and ends after two minutes.
func TestServeControl(t *testing.T) {
	file := os.Getenv("A38_CONTROL_FILE")
	if file == "" {
		t.Skip("A38_CONTROL_FILE is not set")
	}
	netns.SetEnabled(false)
	c := &testcontrol.Server{
		DERPMap:        integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1"),
		DNSConfig:      &tailcfg.DNSConfig{Proxied: true},
		MagicDNSDomain: "freigabe.beispiel.ts.net",
		Logf:           logger.Discard,
	}
	c.HTTPTestServer = httptest.NewUnstartedServer(c)
	c.HTTPTestServer.Start()
	defer c.HTTPTestServer.Close()
	if err := os.WriteFile(file, []byte(c.HTTPTestServer.URL), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Minute)
}
