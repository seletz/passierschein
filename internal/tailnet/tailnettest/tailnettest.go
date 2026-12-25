// Package tailnettest starts tailnets in the test process. Each tailnet has
// a test control server and a DERP and STUN server on 127.0.0.1. No real
// tailnet and no real auth key is involved. Only tests import this package.
package tailnettest

import (
	"context"
	"net"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"tailscale.com/ipn/store/mem"
	"tailscale.com/net/netns"
	"tailscale.com/tailcfg"
	"tailscale.com/tsnet"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

// Timeout limits one test with a tailnet.
const Timeout = 90 * time.Second

// Tailnet is one tailnet in the test process.
type Tailnet struct {
	// URL is the address of the test control server.
	URL string
	// Control is the test control server.
	Control *testcontrol.Server
}

// Start starts a tailnet. With a joinKey, the test control server accepts
// only a node with this auth key.
func Start(t testing.TB, joinKey string) *Tailnet {
	t.Helper()
	// The nodes talk over 127.0.0.1, so they must not bind their sockets to
	// the interface of the default route.
	netns.SetEnabled(false)
	t.Cleanup(func() { netns.SetEnabled(true) })
	c := &testcontrol.Server{
		DERPMap:        integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1"),
		DNSConfig:      &tailcfg.DNSConfig{Proxied: true},
		MagicDNSDomain: "beispiel.ts.net",
		Logf:           logger.Discard,
		// With TagOwners, a node gets the tags that it asks for.
		TagOwners: map[string][]string{
			"tag:a38-host": {},
			"tag:agent":    {},
			"tag:pa":       {},
		},
		RequireAuthKey: joinKey,
	}
	c.HTTPTestServer = httptest.NewUnstartedServer(c)
	c.HTTPTestServer.Start()
	t.Cleanup(c.HTTPTestServer.Close)
	return &Tailnet{URL: c.HTTPTestServer.URL, Control: c}
}

// Context returns a context with [Timeout].
func Context(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	t.Cleanup(cancel)
	return ctx
}

// Node joins a node with the tags to the tailnet, for example the node of a
// VM, and waits until it can send data. The test cleanup closes it.
func (n *Tailnet) Node(t testing.TB, host string, tags ...string) *tsnet.Server {
	t.Helper()
	ctx := Context(t)
	s := &tsnet.Server{
		Dir:           t.TempDir(),
		ControlURL:    n.URL,
		Hostname:      host,
		Store:         new(mem.Store),
		Ephemeral:     true,
		AdvertiseTags: tags,
		AuthKey:       n.Control.RequireAuthKey,
		Logf:          logger.Discard,
		UserLogf:      logger.Discard,
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := s.Up(ctx); err != nil {
		t.Fatalf("node %s: %v", host, err)
	}
	waitRelay(t, ctx, s)
	return s
}

// waitRelay waits until the node has its DERP server.
func waitRelay(t testing.TB, ctx context.Context, s *tsnet.Server) {
	t.Helper()
	lc, err := s.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	for {
		st, err := lc.Status(ctx)
		if err == nil && st.Self != nil && st.Self.Relay != "" {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the node has no DERP server: %v", ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// Dial connects from a node to a port of an address in the tailnet. It
// tries again until the peers know each other.
func Dial(t testing.TB, from *tsnet.Server, ip string, port int) net.Conn {
	t.Helper()
	ctx := Context(t)
	for {
		dctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		c, err := from.Dial(dctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(port)))
		cancel()
		if err == nil {
			t.Cleanup(func() { _ = c.Close() })
			return c
		}
		if ctx.Err() != nil {
			t.Fatalf("cannot connect to %s: %v", ip, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
