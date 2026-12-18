package daemon

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// fakeWorld is the node of a world with a listener of the test.
type fakeWorld struct {
	name   string
	ln     net.Listener
	err    error
	closed chan struct{}
	node   PeerNode
	whois  error
}

func (w *fakeWorld) WhoIs(context.Context, string) (PeerNode, error) { return w.node, w.whois }

func (w *fakeWorld) World() string { return w.name }

func (w *fakeWorld) Listen() (net.Listener, error) { return w.ln, w.err }

func (w *fakeWorld) Status(context.Context) protocol.WorldStatus {
	if w.err != nil {
		return protocol.WorldStatus{Name: w.name, State: protocol.WorldError, Reason: "The node did not start.", Port: 8438}
	}
	return protocol.WorldStatus{Name: w.name, State: protocol.WorldJoined, Address: "100.64.0.1", Port: 8438}
}

func (w *fakeWorld) Close() error { close(w.closed); return nil }

// newFakeWorld returns a world with a Unix listener as its tailnet.
func newFakeWorld(t *testing.T, name string) (*fakeWorld, string) {
	t.Helper()
	path := filepath.Join(shortDir(t), "w.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return &fakeWorld{name: name, ln: ln, closed: make(chan struct{})}, path
}

// worldConfig is a configuration with two worlds. Only welt-a has an
// admitted VM.
func worldConfig(t *testing.T) *config.Config {
	cfg := testConfig(t, nil)
	vm := config.VM{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel", Project: "beispielprojekt"}
	cfg.Worlds = []config.World{
		{Name: "welt-a", Port: 8438, VMTag: "tag:agent", Environments: []config.Environment{config.EnvDev}, Projects: []string{"beispielprojekt"}, VMs: []config.VM{vm}},
		{Name: "welt-b", Port: 8438, VMTag: "tag:agent", Environments: []config.Environment{config.EnvDev}},
	}
	return cfg
}

// T54 (steps 1 to 4), T55 (step 2): the daemon rejects each node that is
// not an admitted VM of the world before it reads a message. No handler is
// called. The answer does not say which node IDs are admitted.
func TestWorldRejectsPeer(t *testing.T) {
	vm := PeerNode{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel", Tags: []string{"tag:agent"}}
	with := func(f func(*PeerNode)) PeerNode { n := vm; f(&n); return n }
	for _, tt := range []struct {
		name, world string
		node        PeerNode
		whois       error
		reason      string
	}{
		{name: "WhoIs fails", world: "welt-a", node: vm, whois: errors.New("no match"), reason: "unknown"},
		{name: "no node ID", world: "welt-a", node: with(func(n *PeerNode) { n.NodeID = "" }), reason: "unknown"},
		{name: "no tag", world: "welt-a", node: with(func(n *PeerNode) { n.Tags = nil }), reason: "no tag"},
		{name: "node of the assistant", world: "welt-a", node: with(func(n *PeerNode) { n.Tags = []string{"tag:pa"} }), reason: "tag"},
		{name: "assistant with the tag of a VM", world: "welt-a", node: with(func(n *PeerNode) { n.Tags = []string{"tag:agent", "tag:pa"} }), reason: "tag"},
		{name: "node of a daemon with the tag of a VM", world: "welt-a", node: with(func(n *PeerNode) { n.Tags = []string{"tag:agent", "tag:a38-host"} }), reason: "tag"},
		{name: "shared node", world: "welt-a", node: with(func(n *PeerNode) { n.Shared = true }), reason: "shared"},
		{name: "not admitted", world: "welt-a", node: with(func(n *PeerNode) { n.NodeID = "nBeispiel2CNTRL" }), reason: "not admitted"},
		{name: "admitted in another world", world: "welt-b", node: vm, reason: "not admitted"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w, path := newFakeWorld(t, tt.world)
			w.node, w.whois = tt.node, tt.whois
			broker := newFakeBroker()
			var buf bytes.Buffer
			r := startServer(t, worldConfig(t), broker, func(s *Server) {
				s.worlds = []World{w}
				s.log = slog.New(slog.NewTextHandler(&buf, nil))
			})
			c, err := client.DialAgent(testCtx(t), path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = c.Close() })
			_, err = c.Hello(testCtx(t), "beispiel", "coding-agent")
			wantCode(t, err, protocol.CodePeerRejected)
			if strings.Contains(err.Error(), "nBeispiel") {
				t.Errorf("the answer names a node ID: %v", err)
			}
			select {
			case <-c.Done():
			case <-time.After(testTimeout):
				t.Error("the daemon did not close the connection")
			}
			if n := broker.callCount(); n != 0 {
				t.Errorf("the handler was called %d times", n)
			}
			r.stop(t)
			if log := buf.String(); !strings.Contains(log, tt.reason) || !strings.Contains(log, "world="+tt.world) {
				t.Errorf("the log does not hold the reason %q and the world", tt.reason)
			}
		})
	}
}

// T54 (step 5), T55 (step 4), D83, D92: the facts of a session come from
// the world, WhoIs and the configuration. A text of the agent changes none.
func TestWorldSessionFacts(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	// The name of the node is a statement of the node, not a fact.
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Name: "anderer-name", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	startServer(t, worldConfig(t), broker, func(s *Server) { s.worlds = []World{w} })
	c, err := client.DialAgent(testCtx(t), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	welcome, err := c.Hello(testCtx(t), "welt-b", "welt-b")
	if err != nil {
		t.Fatal(err)
	}
	if welcome.Project != "beispielprojekt" {
		t.Errorf("project = %q", welcome.Project)
	}
	if _, err := c.GrantStatus(testCtx(t)); err != nil {
		t.Fatal(err)
	}
	got := broker.lastSession().Facts
	want := session.Facts{SessionID: session.ID(welcome.SessionID), Origin: session.OriginVM, Project: "beispielprojekt",
		World: "welt-a", NodeID: "nBeispiel1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("facts = %+v\nwant    %+v", got, want)
	}
}

// T56 (step 1): no admin command works over the node of a world.
func TestWorldRejectsAdmin(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	startServer(t, worldConfig(t), broker, func(s *Server) { s.worlds = []World{w} })
	for _, m := range []protocol.Message{
		&protocol.GrantsList{ID: "a1"}, &protocol.GrantRevoke{ID: "a2", GrantID: "g1"}, &protocol.Status{ID: "a3"}, &protocol.FaultClear{ID: "a4"},
		&protocol.VMsList{ID: "a5"}, &protocol.VMChange{ID: "a6", Action: protocol.VMAdmit, World: "welt-a", NodeID: "nBeispiel1CNTRL", Name: "vm", Project: "beispielprojekt"},
	} {
		for _, hello := range []bool{false, true} {
			nc, err := net.Dial("unix", path)
			if err != nil {
				t.Fatal(err)
			}
			_ = nc.SetDeadline(time.Now().Add(testTimeout))
			r := bufio.NewReader(nc)
			if hello {
				writeMessage(t, nc, &protocol.Hello{Agent: "coding-agent"})
				if line, err := r.ReadString('\n'); err != nil || !strings.Contains(line, "welcome") {
					t.Fatalf("hello: %q, %v", line, err)
				}
			}
			writeMessage(t, nc, m)
			if line, err := r.ReadString('\n'); err != nil || !strings.Contains(line, string(protocol.CodeInvalidRequest)) {
				t.Errorf("%s (after hello: %v) = %q, %v; want invalid_request", m.MessageType(), hello, line, err)
			}
			_ = nc.Close()
		}
	}
	if n := broker.callCount(); n != 0 {
		t.Errorf("a handler was called %d times", n)
	}
}

func writeMessage(t *testing.T, c net.Conn, m protocol.Message) {
	t.Helper()
	line, err := protocol.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(append(line, '\n')); err != nil {
		t.Fatal(err)
	}
}

// D81: the state of each world is in the status, a world that does not
// start does not stop the daemon, and the stop closes the nodes.
func TestWorldStatusAndStop(t *testing.T) {
	a, _ := newFakeWorld(t, "welt-a")
	b := &fakeWorld{name: "welt-b", err: errors.New("no state"), closed: make(chan struct{})}
	r := startServer(t, testConfig(t, nil), newFakeBroker(), func(s *Server) { s.worlds = []World{a, b} })
	r.wantWorks(t)
	c, err := client.DialAdmin(testCtx(t), r.srv.AdminSocket())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	st, err := c.Status(testCtx(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Worlds) != 2 || st.Worlds[0].State != protocol.WorldJoined || st.Worlds[1].State != protocol.WorldError {
		t.Errorf("worlds = %+v", st.Worlds)
	}
	r.stop(t)
	for _, w := range []*fakeWorld{a, b} {
		select {
		case <-w.closed:
		default:
			t.Errorf("the stop did not close the node of %s", w.name)
		}
	}
}

// D91 (point 5), D87: the waiting VMs have a limit, a repeated attempt
// counts one time, and the claimed name has no control character.
func TestWaitingVMs(t *testing.T) {
	a := newAdmission(worldConfig(t).Worlds, "", nil)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	for i := range maxWaiting + 3 {
		node := PeerNode{NodeID: fmt.Sprintf("nBeispiel%dCNTRL", i), Name: "vm\x1b[2J-neu\n", Tags: []string{"tag:agent"}}
		for range 2 {
			if got, want := a.wait("welt-a", node, now.Add(time.Duration(i)*time.Minute)), i < maxWaiting; got != want {
				t.Fatalf("wait(%d) = %v, want %v", i, got, want)
			}
		}
	}
	got := a.list()
	if len(got) != 2 || len(got[0].Waiting) != maxWaiting || len(got[1].Waiting) != 0 {
		t.Fatalf("list = %+v", got)
	}
	if v := got[0].Waiting[0]; v.NodeID != "nBeispiel0CNTRL" || v.ClaimedName != "vm2J-neu" || !v.FirstSeen.Equal(now) {
		t.Errorf("first waiting VM = %+v", v)
	}
	if _, perr := a.change(&protocol.VMChange{Action: protocol.VMAdmit, World: "welt-a", NodeID: "nBeispiel0CNTRL", Name: "vm", Project: "beispielprojekt"}); perr == nil {
		t.Error("a daemon without a configuration file admitted a VM")
	}
}
