package tailnet_test

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
)

// joined joins a world and returns its node, not started.
func joined(t *testing.T, tn *tailnettest.Tailnet, port int) *tailnet.Node {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "worlds", "welt-a")
	if _, err := tailnet.Join(tailnettest.Context(t), joinOptions(tn, dir, joinKey)); err != nil {
		t.Fatal(err)
	}
	n := tailnet.New(tailnet.Options{World: "welt-a", Dir: dir, Port: port, ControlURL: tn.URL})
	t.Cleanup(func() { _ = n.Close() })
	return n
}

// waitState waits until the node has the state.
func waitState(t *testing.T, n *tailnet.Node, want string) protocol.WorldStatus {
	t.Helper()
	ctx := tailnettest.Context(t)
	for {
		st := n.Status(ctx)
		if st.State == want {
			return st
		}
		if ctx.Err() != nil {
			t.Fatalf("state = %+v, want %s", st, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// F27, D81, D86: the node starts from its state without a key. A node of
// the tailnet reaches its port. The operating system does not listen on
// the port.
func TestNodeListens(t *testing.T) {
	tn := tailnettest.Start(t, "")
	const port = 8438
	n := joined(t, tn, port)
	if st := n.Status(tailnettest.Context(t)); st.State != protocol.WorldStarting {
		t.Errorf("state before Listen = %+v", st)
	}
	ln, err := n.Listen()
	if err != nil {
		t.Fatal(err)
	}
	st := waitState(t, n, protocol.WorldJoined)
	if st.Name != "welt-a" || st.Port != port || st.Address == "" || st.Reason != "" {
		t.Errorf("status = %+v", st)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = io.WriteString(c, "beispiel")
			_ = c.Close()
		}
	}()
	vm := tn.Node(t, "vm-beispiel", "tag:agent")
	c := tailnettest.Dial(t, vm, st.Address, port)
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if got, err := io.ReadAll(c); err != nil || string(got) != "beispiel" {
		t.Errorf("read %q, %v", got, err)
	}

	// D85: only the tailnet reaches the port.
	// The test binds both addresses: macOS lets a listener on 127.0.0.1
	// start although another one uses all addresses, and the other way round.
	for _, host := range []string{"", "127.0.0.1"} {
		osl, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			t.Errorf("the operating system has the port %d in use on %q: %v", port, host, err)
			continue
		}
		_ = osl.Close()
	}
}

// D81: a world without a join starts no node, and its state says so.
func TestNodeNotJoined(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "worlds", "welt-a")
	n := tailnet.New(tailnet.Options{World: "welt-a", Dir: dir, Port: 8438})
	if _, err := n.Listen(); err == nil {
		t.Fatal("Listen() succeeded without a state")
	}
	st := n.Status(tailnettest.Context(t))
	if st.State != protocol.WorldNotJoined || !strings.Contains(st.Reason, "a38 world join welt-a") {
		t.Errorf("status = %+v", st)
	}
	if err := n.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

// D33, G55: a VM that vanishes sends no end of its connection. The node
// finds this out, so that the session and its grants end.
func TestNodeFindsVanishedPeer(t *testing.T) {
	tailnet.SetKeepalive(t, time.Second, 200*time.Millisecond)
	tn := tailnettest.Start(t, "")
	n := joined(t, tn, 8438)
	ln, err := n.Listen()
	if err != nil {
		t.Fatal(err)
	}
	st := waitState(t, n, protocol.WorldJoined)
	vm := tn.Node(t, "vm-beispiel", "tag:agent")
	tailnettest.Dial(t, vm, st.Address, 8438)
	c, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := vm.Close(); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_ = c.SetReadDeadline(start.Add(20 * time.Second))
	_, err = c.Read(make([]byte, 1))
	var timeout net.Error
	if err == nil || errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &timeout) && time.Since(start) > 19*time.Second) {
		t.Errorf("after %s the node still holds the connection of the vanished VM: %v", time.Since(start), err)
	}
}

// D138: the daemon can end the connection of a vanished VM at once. The end
// does not wait for the peer.
func TestNodeEndsConnectionOfVanishedPeer(t *testing.T) {
	tn := tailnettest.Start(t, "")
	n := joined(t, tn, 8438)
	ln, err := n.Listen()
	if err != nil {
		t.Fatal(err)
	}
	st := waitState(t, n, protocol.WorldJoined)
	vm := tn.Node(t, "vm-beispiel", "tag:agent")
	tailnettest.Dial(t, vm, st.Address, 8438)
	c, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	if err := vm.Close(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() {
		_, err := c.Read(make([]byte, 1))
		ended <- err
	}()
	time.Sleep(100 * time.Millisecond) // the read waits now
	_ = c.Close()
	select {
	case err := <-ended:
		if err == nil {
			t.Error("the read got data")
		}
	case <-time.After(2 * time.Second):
		t.Error("the read still waits after the close")
	}
}
