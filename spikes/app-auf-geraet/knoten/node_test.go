// Package knoten measures a tsnet node as an app on a device would use it:
// join once, then start again from the stored state for each approval.
//
// TailscaleKit wraps the same tsnet.Server. The control server, the DERP
// server and all nodes run in the test process on 127.0.0.1. No real tailnet
// is involved. The numbers are a lower limit: there is no network delay and
// the CPU is that of a Mac.
package knoten

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"tailscale.com/net/netns"
	"tailscale.com/tailcfg"
	"tailscale.com/tsnet"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

// startTailnet starts an in-process tailnet and returns its control URL.
func startTailnet(t *testing.T) string {
	t.Helper()
	netns.SetEnabled(false)
	t.Cleanup(func() { netns.SetEnabled(true) })
	c := &testcontrol.Server{
		DERPMap:        integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1"),
		DNSConfig:      &tailcfg.DNSConfig{Proxied: true},
		MagicDNSDomain: "freigabe.beispiel.ts.net",
		Logf:           logger.Discard,
	}
	c.HTTPTestServer = httptest.NewUnstartedServer(c)
	c.HTTPTestServer.Start()
	t.Cleanup(c.HTTPTestServer.Close)
	return c.HTTPTestServer.URL
}

func newNode(control, host, dir string) *tsnet.Server {
	return &tsnet.Server{
		Dir: dir, ControlURL: control, Hostname: host,
		Logf: logger.Discard, UserLogf: logger.Discard,
	}
}

// startDaemon starts the approval node of the daemon and returns its URL.
func startDaemon(t *testing.T, ctx context.Context, control string) string {
	t.Helper()
	d := newNode(control, "a38-freigabe", t.TempDir())
	st, err := d.Up(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	ln, err := d.Listen("tcp", ":80")
	if err != nil {
		t.Fatal(err)
	}
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "offer")
	}))
	return "http://" + st.TailscaleIPs[0].String() + "/"
}

// fetch gets the offer through the node n.
func fetch(ctx context.Context, n *tsnet.Server, url string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	c := n.HTTPClient()
	defer c.CloseIdleConnections()
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, err = io.Copy(io.Discard, res.Body)
	return err
}

func summary(d []time.Duration) (median, max time.Duration) {
	s := slices.Sorted(slices.Values(d))
	return s[len(s)/2].Round(time.Millisecond), s[len(s)-1].Round(time.Millisecond)
}

// TestRestartFromState measures the time from a cold node to the first answer
// of the daemon, and the time that Close needs.
func TestRestartFromState(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Second)
	defer cancel()
	control := startTailnet(t)
	url := startDaemon(t, ctx, control)
	dir := t.TempDir()

	var ip string
	var up, first, closed []time.Duration
	const runs = 21 // run 0 joins, the others start from the state
	for i := range runs {
		n := newNode(control, "geraet-beispiel", dir)
		begin := time.Now()
		st, err := n.Up(ctx)
		if err != nil {
			t.Fatalf("run %d up: %v", i, err)
		}
		tUp := time.Since(begin)
		if err := fetch(ctx, n, url); err != nil {
			t.Fatalf("run %d fetch: %v", i, err)
		}
		tFirst := time.Since(begin)
		begin = time.Now()
		if err := n.Close(); err != nil {
			t.Fatalf("run %d close: %v", i, err)
		}
		tClose := time.Since(begin)
		if i == 0 {
			ip = st.TailscaleIPs[0].String()
			t.Logf("measured: join: up %v, first answer %v, close %v", tUp.Round(time.Millisecond), tFirst.Round(time.Millisecond), tClose.Round(time.Millisecond))
			continue
		}
		if got := st.TailscaleIPs[0].String(); got != ip {
			t.Fatalf("run %d: new identity: %s, want %s", i, got, ip)
		}
		up, first, closed = append(up, tUp), append(first, tFirst), append(closed, tClose)
	}
	for _, m := range []struct {
		name string
		d    []time.Duration
	}{{"up", up}, {"first answer", first}, {"close", closed}} {
		median, max := summary(m.d)
		t.Logf("measured: %d restarts from state: %s: median %v, max %v", len(m.d), m.name, median, max)
	}
}

// TestStateIsPlainText shows where the node key is. It prints names and
// modes only, never a key.
func TestStateIsPlainText(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	dir := t.TempDir()
	n := newNode(startTailnet(t), "geraet-beispiel", dir)
	if _, err := n.Up(ctx); err != nil {
		t.Fatal(err)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "tailscaled.state")
	fi, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]string
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	var plain bool
	for name, v := range state {
		b, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			t.Fatal(err)
		}
		// The prefix of a private key in the text encoding of Tailscale.
		has := strings.Contains(string(b), "privkey:")
		plain = plain || has
		kind, _, _ := strings.Cut(name, "-")
		t.Logf("measured: entry %s…: private key in clear text: %v", kind, has)
	}
	t.Logf("measured: %s: mode %v", filepath.Base(file), fi.Mode())
	if !plain {
		t.Fatal("no private key in clear text; the report is wrong")
	}
}

// TestTwoTailnetsInOneProcess runs two nodes in two tailnets at the same time.
func TestTwoTailnetsInOneProcess(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	for _, name := range []string{"eins", "zwei"} {
		control := startTailnet(t)
		url := startDaemon(t, ctx, control)
		n := newNode(control, "geraet-"+name, t.TempDir())
		defer n.Close()
		if _, err := n.Up(ctx); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := fetch(ctx, n, url); err != nil {
				t.Errorf("tailnet %s: %v", name, err)
			}
		}()
	}
	t.Log("measured: two nodes of one process reach one daemon each")
}

// delayProxy forwards TCP to the control server and holds each direction back
// by d. The TCP handshake costs one round trip more.
func delayProxy(t *testing.T, control string, d time.Duration) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	type chunk struct {
		due  time.Time
		data []byte
	}
	pipe := func(dst, src net.Conn) {
		ch := make(chan chunk, 1024)
		go func() {
			defer dst.Close()
			for c := range ch {
				time.Sleep(time.Until(c.due))
				if _, err := dst.Write(c.data); err != nil {
					src.Close()
				}
			}
		}()
		defer close(ch)
		for {
			buf := make([]byte, 32<<10)
			n, err := src.Read(buf)
			if n > 0 {
				ch <- chunk{time.Now().Add(d), buf[:n]}
			}
			if err != nil {
				return
			}
		}
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				time.Sleep(2 * d)
				up, err := net.Dial("tcp", strings.TrimPrefix(control, "http://"))
				if err != nil {
					c.Close()
					return
				}
				go pipe(up, c)
				pipe(c, up)
			}()
		}
	}()
	return "http://" + ln.Addr().String()
}

// TestRestartWithControlDelay shows how the restart depends on the round trip
// time to the control server. The way to DERP and to the daemon has no delay.
func TestRestartWithControlDelay(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Second)
	defer cancel()
	control := startTailnet(t)
	url := startDaemon(t, ctx, control)
	for _, rtt := range []time.Duration{0, 50 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond} {
		via := delayProxy(t, control, rtt/2)
		dir := t.TempDir()
		var first []time.Duration
		for i := range 8 { // run 0 joins
			n := newNode(via, "geraet-beispiel", dir)
			begin := time.Now()
			if _, err := n.Up(ctx); err != nil {
				t.Fatal(err)
			}
			if err := fetch(ctx, n, url); err != nil {
				t.Fatal(err)
			}
			if i > 0 {
				first = append(first, time.Since(begin))
			}
			n.Close()
		}
		median, max := summary(first)
		t.Logf("measured: round trip to control %v: first answer: median %v, max %v", rtt, median, max)
	}
}
