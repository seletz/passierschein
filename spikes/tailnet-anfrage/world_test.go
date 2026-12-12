package tailnetspike

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"tailscale.com/ipn"
	"tailscale.com/ipn/store/mem"
	"tailscale.com/net/netns"
	"tailscale.com/tailcfg"
	"tailscale.com/tsnet"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

// testWorld is one in-process tailnet: a test control server and a DERP
// and STUN server on 127.0.0.1. No real tailnet is involved.
type testWorld struct {
	name    string
	url     string
	control *testcontrol.Server
}

func startWorld(t *testing.T, name string, joinKey string) *testWorld {
	t.Helper()
	netns.SetEnabled(false)
	t.Cleanup(func() { netns.SetEnabled(true) })
	derpMap := integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1")
	c := &testcontrol.Server{
		DERPMap:        derpMap,
		DNSConfig:      &tailcfg.DNSConfig{Proxied: true},
		MagicDNSDomain: name + ".beispiel.ts.net",
		Logf:           logger.Discard,
		// Non-nil TagOwners: a node gets its requested tags at signup.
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
	return &testWorld{name: name, url: c.HTTPTestServer.URL, control: c}
}

type nodeOpts struct {
	tags    []string
	authKey string
	store   ipn.StateStore
	// persistent: not ephemeral; Close does not log the node out.
	persistent bool
	dir        string // state directory; default is a new temp dir
}

func (w *testWorld) node(t *testing.T, ctx context.Context, host string, o nodeOpts) *tsnet.Server {
	t.Helper()
	st := o.store
	if st == nil && !o.persistent {
		st = new(mem.Store)
	}
	dir := o.dir
	if dir == "" {
		dir = filepath.Join(t.TempDir(), w.name+"-"+host)
	}
	s := &tsnet.Server{
		Dir:           dir,
		ControlURL:    w.url,
		Hostname:      host,
		Store:         st,
		Ephemeral:     !o.persistent,
		AdvertiseTags: o.tags,
		AuthKey:       o.authKey,
		Logf:          logger.Discard,
	}
	t.Cleanup(func() { s.Close() })
	if _, err := s.Up(ctx); err != nil {
		t.Fatalf("%s/%s up: %v", w.name, host, err)
	}
	waitDERP(t, ctx, s)
	return s
}

func waitDERP(t *testing.T, ctx context.Context, s *tsnet.Server) {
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
			t.Fatalf("wait DERP: %v", ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func stableID(t *testing.T, ctx context.Context, s *tsnet.Server) tailcfg.StableNodeID {
	t.Helper()
	lc, err := s.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	st, err := lc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return st.Self.ID
}

func newMemStore() *mem.Store { return new(mem.Store) }
