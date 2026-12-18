package daemon

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/protocol"
)

// fakeWorld is the node of a world with a listener of the test.
type fakeWorld struct {
	name   string
	ln     net.Listener
	err    error
	closed chan struct{}
}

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

// D84, D85: the daemon closes a connection from a world with peer_rejected
// before it reads a message, as long as it cannot identify the peer. No
// handler is called.
func TestWorldRejectsPeer(t *testing.T) {
	w, path := newFakeWorld(t, "welt-a")
	broker := newFakeBroker()
	startServer(t, testConfig(t, nil), broker, func(s *Server) { s.worlds = []World{w} })
	c, err := client.DialAgent(testCtx(t), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	_, err = c.Hello(testCtx(t), "beispiel", "coding-agent")
	wantCode(t, err, protocol.CodePeerRejected)
	select {
	case <-c.Done():
	case <-time.After(testTimeout):
		t.Error("the daemon did not close the connection")
	}
	if n := broker.callCount(); n != 0 {
		t.Errorf("the handler was called %d times", n)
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
