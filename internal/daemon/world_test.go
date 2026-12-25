package daemon

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/clock"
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

// fileWorld is a configuration file with the admitted VM nBeispiel1CNTRL in
// welt-a, and its server.
func fileWorld(t *testing.T, broker *fakeBroker, w World) (r *running, path string) {
	t.Helper()
	dir := shortDir(t)
	data := []byte("version: 1\nvaults:\n  - {name: beispiel.app.k8s-dev, environment: dev, account: privat}\n" +
		"backend:\n  onepassword:\n    accounts:\n      - name: privat\n" +
		"paths:\n  socket_dir: " + dir + "/run\n  audit_file: " + dir + "/audit.db\n" +
		"projects:\n  - name: beispielprojekt\n    paths: [/tmp/a38-test/beispielprojekt]\n    vaults: [beispiel.app.k8s-dev]\n" +
		"worlds:\n  - name: welt-a\n    projects: [beispielprojekt]\n    vms:\n" +
		"      - node_id: nBeispiel1CNTRL\n        name: vm-beispiel\n        project: beispielprojekt\n")
	path = filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return startServer(t, cfg, broker, func(s *Server) {
		s.worlds = []World{w}
		s.vms = newAdmission(cfg.Worlds, config.NewFile(path, data), clock.System{})
	}), path
}

// T56 (step 1): no admin command works over the node of a world. An
// admitted VM cannot admit a waiting VM, or change or remove one. The same
// command works on the admin socket, so the test sees a command that runs.
func TestWorldRejectsAdmin(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	r, file := fileWorld(t, broker, w)
	if r.srv.vms.wait("welt-a", PeerNode{NodeID: "nBeispiel2CNTRL", Tags: []string{"tag:agent"}}) != nil {
		t.Fatal("the second VM does not wait")
	}
	admit := protocol.VMChange{ID: "a6", Action: protocol.VMAdmit, World: "welt-a", NodeID: "nBeispiel2CNTRL", Name: "vm-neu", Project: "beispielprojekt"}
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	vms := r.srv.vms.list()
	for _, m := range []protocol.Message{
		&protocol.GrantsList{ID: "a1"}, &protocol.GrantRevoke{ID: "a2", GrantID: "g1"}, &protocol.Status{ID: "a3"}, &protocol.FaultClear{ID: "a4"},
		&protocol.VMsList{ID: "a5"}, &admit,
		&protocol.VMChange{ID: "a7", Action: protocol.VMUpdate, World: "welt-a", NodeID: "nBeispiel1CNTRL", Name: "anderer-name", Project: "beispielprojekt"},
		&protocol.VMChange{ID: "a8", Action: protocol.VMRemove, World: "welt-a", NodeID: "nBeispiel1CNTRL"},
		&protocol.VMChange{ID: "a9", Action: protocol.VMDiscard, World: "welt-a", NodeID: "nBeispiel2CNTRL"},
	} {
		for _, hello := range []bool{false, true} {
			nc, err := net.Dial("unix", path)
			if err != nil {
				t.Fatal(err)
			}
			_ = nc.SetDeadline(time.Now().Add(testTimeout))
			rd := bufio.NewReader(nc)
			if hello {
				writeMessage(t, nc, &protocol.Hello{Agent: "coding-agent"})
				if line, err := rd.ReadString('\n'); err != nil || !strings.Contains(line, "welcome") {
					t.Fatalf("hello: %q, %v", line, err)
				}
			}
			writeMessage(t, nc, m)
			if line, err := rd.ReadString('\n'); err != nil || !strings.Contains(line, string(protocol.CodeInvalidRequest)) {
				t.Errorf("%s (after hello: %v) = %q, %v; want invalid_request", m.MessageType(), hello, line, err)
			}
			_ = nc.Close()
		}
	}
	if n := broker.callCount(); n != 0 {
		t.Errorf("a handler was called %d times", n)
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("the configuration file changed: %v\n%s", err, after)
	}
	if got := r.srv.vms.list(); !reflect.DeepEqual(got, vms) {
		t.Errorf("the VMs changed: %+v", got)
	}

	admin, err := client.DialAdmin(testCtx(t), r.srv.AdminSocket())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if _, err := admin.VMChange(testCtx(t), &admit); err != nil {
		t.Errorf("the command does not work on the admin socket: %v", err)
	}
}

// An admitted VM has a limit of connections. The end of one connection
// makes room for the next one, and another VM has its own limit.
func TestVMConnectionLimit(t *testing.T) {
	cfg := worldConfig(t)
	cfg.Worlds[0].VMs = append(cfg.Worlds[0].VMs, config.VM{NodeID: "nBeispiel2CNTRL", Name: "vm-zwei", Project: "beispielprojekt"})
	a := newAdmission(cfg.Worlds, config.NewFile("", nil), clock.System{})
	key := vmKey{"welt-a", "nBeispiel1CNTRL"}
	var leave func()
	for i := range maxVMConns {
		_, l, err := a.enter(key, nil)
		if err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}
		leave = l
	}
	if _, _, err := a.enter(key, nil); !errors.Is(err, errVMBusy) {
		t.Errorf("error = %v, want errVMBusy", err)
	}
	if _, _, err := a.enter(vmKey{"welt-a", "nBeispiel2CNTRL"}, nil); err != nil {
		t.Errorf("another VM: %v", err)
	}
	if _, _, err := a.enter(vmKey{"welt-b", "nBeispiel1CNTRL"}, nil); !errors.Is(err, errNotAdmitted) {
		t.Errorf("error = %v, want errNotAdmitted", err)
	}
	leave()
	if _, _, err := a.enter(key, nil); err != nil {
		t.Errorf("after the end of a connection: %v", err)
	}
}

// A VM with too many connections gets an answer that says so. It does not
// wait for an admission.
func TestWorldTooManyConnections(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	r := startServer(t, worldConfig(t), newFakeBroker(), func(s *Server) { s.worlds = []World{w} })
	for range maxVMConns {
		if _, _, err := r.srv.vms.enter(vmKey{"welt-a", "nBeispiel1CNTRL"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	c, err := client.DialAgent(testCtx(t), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	_, err = c.Hello(testCtx(t), "beispiel", "coding-agent")
	wantCode(t, err, protocol.CodePeerRejected)
	if !strings.Contains(err.Error(), "too many connections") {
		t.Errorf("error = %v", err)
	}
	if v := r.srv.vms.list(); len(v[0].Waiting) != 0 {
		t.Errorf("the admitted VM waits: %+v", v)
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
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFake(now)
	a := newAdmission(worldConfig(t).Worlds, config.NewFile("", nil), clk)
	for i := range maxWaiting + 3 {
		node := PeerNode{NodeID: fmt.Sprintf("nBeispiel%dCNTRL", i), Name: "vm\x1b[2J-neu\n", Tags: []string{"tag:agent"}}
		for range 2 {
			if got, want := a.wait("welt-a", node) == nil, i < maxWaiting; got != want {
				t.Fatalf("wait(%d) = %v, want %v", i, got, want)
			}
		}
		clk.Advance(time.Minute)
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

// D84: the daemon does not keep a connection of a VM without hello.
func TestWorldHelloTimeout(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	startServer(t, worldConfig(t), newFakeBroker(), func(s *Server) {
		s.worlds = []World{w}
		s.helloTimeout = 200 * time.Millisecond
	})
	dial := func() net.Conn {
		t.Helper()
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		_ = c.SetDeadline(time.Now().Add(testTimeout))
		return c
	}
	// Single bytes do not extend the time.
	for _, text := range []string{"", "{"} {
		c := dial()
		if _, err := c.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadAll(c); err != nil {
			t.Errorf("after %q the daemon keeps the connection without hello: %v", text, err)
		}
	}
	// A session has no such limit.
	c := client.NewAgent(dial())
	t.Cleanup(func() { _ = c.Close() })
	if _, err := c.Hello(testCtx(t), "beispiel", "coding-agent"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if _, err := c.GrantStatus(testCtx(t)); err != nil {
		t.Errorf("the session ended after the time for hello: %v", err)
	}
}

// G60: a rejected node that connects again and again does not fill the log.
func TestWorldRejectedLog(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel9CNTRL", Tags: []string{"tag:agent"}}
	var buf bytes.Buffer
	r := startServer(t, worldConfig(t), newFakeBroker(), func(s *Server) {
		s.worlds = []World{w}
		s.log = slog.New(slog.NewTextHandler(&buf, nil))
	})
	for range 20 {
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(c)
		_ = c.Close()
	}
	r.stop(t)
	if n := strings.Count(buf.String(), "connection of a world rejected"); n != 1 {
		t.Errorf("20 attempts of one node wrote %d log lines, want 1", n)
	}
}

func TestLogLimit(t *testing.T) {
	l := newLogLimit(1)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	key := logKey{"welt-a", "nBeispiel1CNTRL", "no tag"}
	for i, tt := range []struct {
		key     logKey
		after   time.Duration
		write   bool
		skipped int
	}{
		{key, 0, true, 0},
		{key, time.Second, false, 0},
		{key, 59 * time.Second, false, 0},
		{logKey{"welt-b", "nBeispiel1CNTRL", "no tag"}, 59 * time.Second, true, 0},
		{logKey{"welt-a", "nBeispiel2CNTRL", "no tag"}, 59 * time.Second, true, 0},
		{logKey{"welt-a", "nBeispiel1CNTRL", "shared"}, 59 * time.Second, true, 0},
		{key, time.Minute, true, 2},
		{key, time.Minute + time.Second, false, 0},
	} {
		if write, skipped := l.note(tt.key, now.Add(tt.after)); write != tt.write || skipped != tt.skipped {
			t.Errorf("step %d: note() = %v, %d, want %v, %d", i, write, skipped, tt.write, tt.skipped)
		}
	}

	// Many nodes at the same time share one line, and the memory has a limit.
	l = newLogLimit(1)
	lines := 0
	for i := range 3 * maxLogKeys {
		if write, _ := l.note(logKey{"welt-a", fmt.Sprintf("nBeispiel%dCNTRL", i), "no tag"}, now); write {
			lines++
		}
	}
	if lines != maxLogKeys+1 || len(l.entries) > maxLogKeys+1 {
		t.Errorf("%d lines and %d entries, want %d", lines, len(l.entries), maxLogKeys+1)
	}
	if write, _ := l.note(logKey{"welt-a", "nNeuCNTRL", "no tag"}, now.Add(time.Hour)); !write || len(l.entries) != 1 {
		t.Errorf("old entries stay: %d", len(l.entries))
	}

	// With more lines in each interval, the next interval gives the count.
	l = newLogLimit(3)
	for i, want := range []bool{true, true, true, false, false} {
		if write, skipped := l.note(key, now); write != want || skipped != 0 {
			t.Errorf("line %d: note() = %v, %d, want %v, 0", i, write, skipped, want)
		}
	}
	if write, skipped := l.note(key, now.Add(time.Minute)); !write || skipped != 2 {
		t.Errorf("next interval: note() = %v, %d, want true, 2", write, skipped)
	}
}

// D25, D132: a session name conflicts only with a session of the same origin. A
// VM cannot stop a local session or another VM with a guessed name.
func TestWorldSessionNameOfOtherOrigin(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	r := startServer(t, worldConfig(t), newFakeBroker(), func(s *Server) { s.worlds = []World{w} })
	local, _ := r.agent(t, "beispiel-koordinator")
	vm := func() *client.Conn {
		t.Helper()
		c, err := client.DialAgent(testCtx(t), path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		if _, err := c.Hello(testCtx(t), "beispiel-koordinator", "coding-agent"); err != nil {
			t.Fatal(err)
		}
		return c
	}
	first := vm()
	for name, c := range map[string]*client.Conn{"local session": local, "VM": first} {
		if _, err := request(t, c, "datenbank-dev"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A new session of the VM does not touch the local one.
	_ = vm()
	if _, err := request(t, local, "datenbank-dev"); err != nil {
		t.Errorf("local session: %v", err)
	}
}

// D138: a VM that returns with the name of its old session replaces it. The
// old session ends with its grants before the new one starts, and an open
// request of it gives nothing.
func TestWorldSessionReplacesOwnOldSession(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	open := make(chan struct{}, 1)
	broker.creds = func(ctx context.Context, s session.Session, req *protocol.RequestCredentials) (*protocol.Credentials, *protocol.Error) {
		if req.References[0].Item == "wartet" {
			open <- struct{}{}
			<-ctx.Done()
		}
		return credentialsFor(req), nil
	}
	startServer(t, worldConfig(t), broker, func(s *Server) { s.worlds = []World{w} })
	vm := func(name string) (*client.Conn, session.ID) {
		t.Helper()
		c, err := client.DialAgent(testCtx(t), path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		welcome, err := c.Hello(testCtx(t), name, "coding-agent")
		if err != nil {
			t.Fatal(err)
		}
		return c, session.ID(welcome.SessionID)
	}
	unnamed, _ := vm("")
	other, _ := vm("beispiel-pruefer")
	old, oldID := vm("beispiel-koordinator")
	result := make(chan error, 1)
	go func() {
		_, err := request(t, old, "wartet")
		result <- err
	}()
	<-open

	next, nextID := vm("beispiel-koordinator")
	if n := broker.endedCount(oldID); n != 1 {
		t.Errorf("SessionEnded ran %d times for the old session before the new one started, want 1", n)
	}
	if err := <-result; err == nil {
		t.Error("the open request of the old session got a value")
	}
	select {
	case <-old.Done():
	case <-time.After(testTimeout):
		t.Error("the old connection stays")
	}
	_, _ = vm("")
	for name, c := range map[string]*client.Conn{"new session": next, "session without a name": unnamed, "session with another name": other} {
		if _, err := request(t, c, "datenbank-dev"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if n := broker.endedCount(nextID); n != 0 {
		t.Error("the new session ended")
	}
}

// G60: an admitted VM that connects again and again does not fill the log.
// Each session still ends in the broker, which writes the audit entries.
func TestWorldSessionLog(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	var buf bytes.Buffer
	r := startServer(t, worldConfig(t), broker, func(s *Server) {
		s.worlds = []World{w}
		s.log = slog.New(slog.NewTextHandler(&buf, nil))
	})
	const sessions = sessionLogLines + 15
	for range sessions {
		c, err := client.DialAgent(testCtx(t), path)
		if err != nil {
			t.Fatal(err)
		}
		welcome, err := c.Hello(testCtx(t), "", "coding-agent")
		if err != nil {
			t.Fatal(err)
		}
		_ = c.Close()
		broker.waitEnded(t, session.ID(welcome.SessionID))
	}
	// The local sessions have no limit.
	for range sessions {
		c, welcome := r.agent(t, "")
		_ = c.Close()
		broker.waitEnded(t, session.ID(welcome.SessionID))
	}
	r.stop(t)
	for _, text := range []string{"session started", "session ended"} {
		if n := strings.Count(buf.String(), text); n != sessionLogLines+sessions {
			t.Errorf("%d lines %q, want %d of the VM and %d local ones", n, text, sessionLogLines, sessions)
		}
	}
}

// T57 (step 5), D33, D91: the human removes a VM while its request waits for
// the approval. The request ends, and the VM gets no value, also if the
// approval comes at the same time.
func TestRemoveVMEndsWaitingRequest(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	w.node = PeerNode{NodeID: "nBeispiel1CNTRL", Tags: []string{"tag:agent"}}
	broker := newFakeBroker()
	started := make(chan struct{})
	broker.creds = func(ctx context.Context, _ session.Session, req *protocol.RequestCredentials) (*protocol.Credentials, *protocol.Error) {
		close(started)
		<-ctx.Done()
		return credentialsFor(req), nil
	}
	r, _ := fileWorld(t, broker, w)
	vm, err := client.DialAgent(testCtx(t), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = vm.Close() })
	welcome, err := vm.Hello(testCtx(t), "beispiel", "coding-agent")
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := request(t, vm, "datenbank-dev")
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(testTimeout):
		t.Fatal("the request did not reach the broker")
	}

	admin, err := client.DialAdmin(testCtx(t), r.srv.AdminSocket())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	changed, err := admin.VMChange(testCtx(t), &protocol.VMChange{Action: protocol.VMRemove, World: "welt-a", NodeID: "nBeispiel1CNTRL"})
	if err != nil || changed.EndedSessions != 1 {
		t.Fatalf("remove = %+v, %v; want 1 ended session", changed, err)
	}
	if n := broker.endedCount(session.ID(welcome.SessionID)); n != 1 {
		t.Errorf("SessionEnded ran %d times before the answer to the human, want 1", n)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Error("the removed VM got a value")
		}
	case <-time.After(testTimeout):
		t.Error("the request of the removed VM still waits")
	}
}

// nodeOf returns a waiting node of the test.
func nodeOf(i int) PeerNode {
	return PeerNode{NodeID: fmt.Sprintf("nBeispiel%dCNTRL", i), Name: "vm-neu", Tags: []string{"tag:agent"}}
}

// D139: an attempt does not wait forever. Old attempts do not block the
// admission of a new VM.
func TestWaitingVMExpires(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	a := newAdmission(worldConfig(t).Worlds, config.NewFile("", nil), clk)
	for i := range maxWaiting {
		if err := a.wait("welt-a", nodeOf(i)); err != nil {
			t.Fatal(err)
		}
	}
	clk.Advance(waitPeriod - time.Second)
	// A new attempt of a waiting VM does not extend its time.
	if err := a.wait("welt-a", nodeOf(0)); err != nil {
		t.Fatal(err)
	}
	if err := a.wait("welt-a", nodeOf(99)); !errors.Is(err, errWaitingFull) {
		t.Fatalf("before the end: error = %v, want errWaitingFull", err)
	}
	clk.Advance(time.Second)
	if n := len(a.list()[0].Waiting); n != 0 {
		t.Errorf("%d VMs wait after %s", n, waitPeriod)
	}
	admit := &protocol.VMChange{Action: protocol.VMAdmit, World: "welt-a", NodeID: "nBeispiel0CNTRL", Name: "vm", Project: "beispielprojekt"}
	if _, perr := a.change(admit); perr == nil || perr.Code != protocol.CodeNotFound {
		t.Errorf("admission of an expired attempt: %v, want not_found", perr)
	}
	if err := a.wait("welt-a", nodeOf(99)); err != nil {
		t.Errorf("after the end: %v", err)
	}
}

// D139: a discarded VM frees its place, stays visible as rejected and does
// not wait again before the end of the period.
func TestDiscardVM(t *testing.T) {
	start := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFake(start)
	// The discard needs no configuration file.
	a := newAdmission(worldConfig(t).Worlds, config.NewFile("", nil), clk)
	for i := range maxWaiting {
		if err := a.wait("welt-a", nodeOf(i)); err != nil {
			t.Fatal(err)
		}
	}
	discard := func(world string, i int) *protocol.Error {
		_, perr := a.change(&protocol.VMChange{Action: protocol.VMDiscard, World: world, NodeID: nodeOf(i).NodeID})
		return perr
	}
	for name, perr := range map[string]*protocol.Error{"other world": discard("welt-b", 3), "unknown VM": discard("welt-a", 99)} {
		if perr == nil || perr.Code != protocol.CodeNotFound {
			t.Errorf("%s: %v, want not_found", name, perr)
		}
	}
	if perr := discard("welt-a", 3); perr != nil {
		t.Fatal(perr)
	}
	w := a.list()[0]
	want := []protocol.RejectedVM{{NodeID: "nBeispiel3CNTRL", ClaimedName: "vm-neu", Tags: []string{"tag:agent"}, Until: start.Add(rejectPeriod)}}
	if len(w.Waiting) != maxWaiting-1 || !reflect.DeepEqual(w.Rejected, want) {
		t.Errorf("waiting %d, rejected %+v", len(w.Waiting), w.Rejected)
	}
	if err := a.wait("welt-a", nodeOf(3)); !errors.Is(err, errDiscarded) {
		t.Errorf("new attempt: error = %v, want errDiscarded", err)
	}
	if err := a.wait("welt-b", nodeOf(3)); err != nil {
		t.Errorf("the same node ID in another world: %v", err)
	}
	if err := a.wait("welt-a", nodeOf(99)); err != nil {
		t.Errorf("the place is not free: %v", err)
	}
	clk.Advance(rejectPeriod)
	if n := len(a.list()[0].Rejected); n != 0 {
		t.Errorf("%d rejected VMs after the period", n)
	}
	if err := a.wait("welt-a", nodeOf(3)); err != nil {
		t.Errorf("after the period: %v", err)
	}

	// The memory has a limit. The oldest rejection goes first.
	for i := range maxRejected + 2 {
		if err := a.wait("welt-b", nodeOf(100+i)); err != nil {
			t.Fatal(err)
		}
		if perr := discard("welt-b", 100+i); perr != nil {
			t.Fatal(perr)
		}
	}
	if r := a.list()[1].Rejected; len(r) != maxRejected || r[0].NodeID != "nBeispiel102CNTRL" {
		t.Errorf("%d rejected VMs, the first is %s", len(r), r[0].NodeID)
	}
}
