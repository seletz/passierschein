package daemon

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/token"
)

const deviceNodeID = "nGeraet1CNTRL"

// newDesk returns a desk without an audit log.
func newDesk(t *testing.T, ui device.EnrolUI, store device.Store, devices ...config.Device) *device.Desk {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if store == nil {
		store = config.NewFile("", nil)
	}
	d, err := device.New(device.Options{Key: key, UI: ui, Store: store, Devices: devices,
		URL:    func(context.Context) string { return "http://100.64.0.2:8439" },
		Record: func(audit.Event) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// startWithDevice starts a daemon with the node of the approval on a Unix
// listener and with one device in the list.
func startWithDevice(t *testing.T, node PeerNode, whois error, logs io.Writer) (*fakeBroker, *running, string) {
	t.Helper()
	w, path := newFakeWorld(t, "a38-freigabe")
	w.node, w.whois = node, whois
	broker := newFakeBroker()
	cfg := worldConfig(t)
	cfg.Worlds[0].VMTag = "tag:vm-beispiel"
	r := startServer(t, cfg, broker, func(s *Server) {
		s.deviceNode = w
		s.devices = newDesk(t, nil, nil, config.Device{Name: "geraet-beispiel", NodeID: deviceNodeID})
		s.log = slog.New(slog.NewTextHandler(logs, nil))
	})
	return broker, r, path
}

// deviceClient returns an HTTP client for the node of the approval.
func deviceClient(path string) *http.Client {
	return &http.Client{Timeout: testTimeout, Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", path)
		},
	}}
}

// post sends a message to the node of the approval.
func post(t *testing.T, c *http.Client, path, body string) (int, string) {
	t.Helper()
	res, err := c.Post("http://a38-freigabe"+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(b)
}

// T71 (steps 1 to 4), D101, D105: the daemon refuses each node that is not
// a device of the list before it reads the message. The answer is the same
// for each reason; the log names the reason.
func TestDeviceNodeRejectsPeer(t *testing.T) {
	for _, tt := range []struct {
		name   string
		node   PeerNode
		whois  error
		status int
		reason string
	}{
		{"device", PeerNode{NodeID: deviceNodeID}, nil, 503, "not available"},
		{"foreign node", PeerNode{NodeID: "nFremd1CNTRL"}, nil, 403, "not a device"},
		{"assistant", PeerNode{NodeID: deviceNodeID, Tags: []string{"tag:pa"}}, nil, 403, "tag"},
		{"VM", PeerNode{NodeID: deviceNodeID, Tags: []string{"tag:agent"}}, nil, 403, "tag"},
		{"daemon", PeerNode{NodeID: deviceNodeID, Tags: []string{"tag:a38-host"}}, nil, 403, "tag"},
		{"VM with the tag of a world", PeerNode{NodeID: deviceNodeID, Tags: []string{"tag:vm-beispiel"}}, nil, 403, "tag"},
		{"shared node", PeerNode{NodeID: deviceNodeID, Shared: true}, nil, 403, "shared"},
		{"WhoIs fails", PeerNode{NodeID: deviceNodeID}, errors.New("no match"), 403, "unknown"},
		{"no node ID", PeerNode{}, nil, 403, "unknown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			broker, r, path := startWithDevice(t, tt.node, tt.whois, &logs)
			status, body := post(t, deviceClient(path), "/v1/challenge", "")
			if status != tt.status {
				t.Errorf("answer = %d %s, want %d", status, body, tt.status)
			}
			if status == 403 && strings.TrimSpace(body) != `{"error":"rejected"}` {
				t.Errorf("answer = %s", body)
			}
			r.stop(t)
			if !strings.Contains(logs.String(), tt.reason) {
				t.Errorf("the log does not hold the reason %q: %s", tt.reason, logs.String())
			}
			if broker.callCount() != 0 {
				t.Error("a handler of the agent protocol was called")
			}
		})
	}
}

// T77 (steps 1 and 2), D44, D85: the node of the approval answers no
// message of the agent protocol and no admin command, also for a confirmed
// device.
func TestDeviceNodeHasNoOtherProtocol(t *testing.T) {
	broker, _, path := startWithDevice(t, PeerNode{NodeID: deviceNodeID}, nil, io.Discard)
	for _, m := range []protocol.Message{
		&protocol.Hello{Agent: "coding-agent"}, &protocol.Status{ID: "a1"}, &protocol.GrantsList{ID: "a2"},
		&protocol.GrantRevoke{ID: "a3", GrantID: "g1"}, &protocol.VMsList{ID: "a4"}, &protocol.FaultClear{ID: "a5"},
	} {
		line, err := protocol.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		// As a line of the socket protocol.
		nc, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		_ = nc.SetDeadline(time.Now().Add(testTimeout))
		writeMessage(t, nc, m)
		if got, err := bufio.NewReader(nc).ReadString('\n'); err != nil || !strings.HasPrefix(got, "HTTP/1.1 400") {
			t.Errorf("%s as a line = %q, %v", m.MessageType(), got, err)
		}
		_ = nc.Close()
		// As the body of a call.
		if status, body := post(t, deviceClient(path), "/", string(line)); status != http.StatusNotFound {
			t.Errorf("%s as a call = %d %s", m.MessageType(), status, body)
		}
	}
	if n := broker.callCount(); n != 0 {
		t.Errorf("a handler was called %d times", n)
	}
}

// D81, D105: the status names the node of the approval, a node that does
// not start does not stop the daemon, and the stop closes the node.
func TestDeviceNodeStatusAndStop(t *testing.T) {
	w := &fakeWorld{name: "a38-freigabe", err: errors.New("no state"), closed: make(chan struct{})}
	r := startServer(t, testConfig(t, nil), newFakeBroker(), func(s *Server) {
		s.deviceNode, s.devices = w, newDesk(t, nil, nil)
	})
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
	if st.DeviceNode == nil || st.DeviceNode.State != protocol.WorldError || len(st.Worlds) != 0 {
		t.Errorf("status = %+v", st)
	}
	r.stop(t)
	select {
	case <-w.closed:
	default:
		t.Error("the stop did not close the node")
	}
}

// waitingUI is a human who opens the window and then looks at the QR code.
type waitingUI struct {
	auth   approval.AuthResult
	shown  chan struct{}
	hidden chan struct{}
}

func (u *waitingUI) Open(context.Context) (device.Opening, error) {
	return device.Opening{Auth: u.auth}, nil
}

func (u *waitingUI) Show(ctx context.Context, _ token.Token) error {
	close(u.shown)
	<-ctx.Done()
	close(u.hidden)
	return nil
}

func (u *waitingUI) Confirm(context.Context, device.Candidate) (device.Naming, error) {
	return device.Naming{}, errors.New("no device")
}

func waitClosed(t *testing.T, what string, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(testTimeout):
		t.Fatalf("%s: nothing happened", what)
	}
}

// T75 (step 1), D108: the command of the admin socket alone opens no window.
// With Touch ID a window opens, and the end of the command closes it.
func TestDeviceEnrolOverAdminSocket(t *testing.T) {
	for _, auth := range []approval.AuthResult{{Policy: "skipped", OK: true}, {Policy: "biometrics", OK: true}} {
		ui := &waitingUI{auth: auth, shown: make(chan struct{}), hidden: make(chan struct{})}
		w, _ := newFakeWorld(t, "a38-freigabe")
		desk := newDesk(t, ui, nil)
		r := startServer(t, testConfig(t, nil), newFakeBroker(), func(s *Server) { s.deviceNode, s.devices = w, desk })
		c, err := client.DialAdmin(testCtx(t), r.srv.AdminSocket())
		if err != nil {
			t.Fatal(err)
		}
		if auth.Policy == "skipped" {
			_, err := c.DeviceEnrol(testCtx(t))
			wantCode(t, err, protocol.CodeInvalidRequest)
			if desk.EnrolOpen() {
				t.Error("a window is open without Touch ID")
			}
			_ = c.Close()
			continue
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = c.DeviceEnrol(testCtx(t))
		}()
		waitClosed(t, "QR code", ui.shown)
		if !desk.EnrolOpen() {
			t.Error("no window is open")
		}
		_ = c.Close()
		waitClosed(t, "end of the command", ui.hidden)
		waitClosed(t, "answer", done)
	}
}

// D120, D105: without the section each command for the devices says so. A
// removal that the file does not follow names it.
func TestDeviceCommands(t *testing.T) {
	r := startServer(t, testConfig(t, nil), newFakeBroker())
	c, err := client.DialAdmin(testCtx(t), r.srv.AdminSocket())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	_, e1 := c.DeviceEnrol(testCtx(t))
	_, e2 := c.DevicesList(testCtx(t))
	_, e3 := c.DeviceRemove(testCtx(t), "geraet-beispiel")
	for _, err := range []error{e1, e2, e3} {
		wantCode(t, err, protocol.CodeInvalidRequest)
	}

	_, r2, path := startWithDevice(t, PeerNode{NodeID: deviceNodeID}, nil, io.Discard)
	c2, err := client.DialAdmin(testCtx(t), r2.srv.AdminSocket())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c2.Close() })
	_, err = c2.DeviceRemove(testCtx(t), "fehlt")
	wantCode(t, err, protocol.CodeNotFound)
	res, err := c2.DeviceRemove(testCtx(t), "geraet-beispiel")
	if err != nil || !strings.Contains(res.Finding, "still names it") {
		t.Errorf("DeviceRemove() = %+v, %v", res, err)
	}
	if status, _ := post(t, deviceClient(path), "/v1/challenge", ""); status != http.StatusForbidden {
		t.Errorf("a removed device gets %d", status)
	}
}

// G60, D105: a node that is no device does not keep a connection, and its
// messages in a loop write one log line. The connections of one address have
// a limit; a closed connection gives its place back.
func TestDeviceNodeLimits(t *testing.T) {
	const loop = 3 * maxDeviceConns
	dial := func(t *testing.T, path string) net.Conn {
		t.Helper()
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		_ = c.SetDeadline(time.Now().Add(testTimeout))
		return c
	}
	const message = "POST /v1/challenge HTTP/1.1\r\nHost: a38-freigabe\r\nContent-Length: 0\r\n\r\n"
	t.Run("node that is no device", func(t *testing.T) {
		var logs bytes.Buffer
		_, r, path := startWithDevice(t, PeerNode{NodeID: "nFremd1CNTRL"}, nil, &logs)
		for range loop {
			c := dial(t, path)
			_, _ = io.WriteString(c, message)
			// ReadAll returns only if the daemon closes the connection.
			if b, err := io.ReadAll(c); err != nil || !strings.HasPrefix(string(b), "HTTP/1.1 403") {
				t.Fatalf("answer = %q, %v", b, err)
			}
		}
		r.stop(t)
		if n := strings.Count(logs.String(), "nFremd1CNTRL"); n != 1 {
			t.Errorf("%d messages wrote %d log lines, want 1", loop, n)
		}
	})
	t.Run("connections of one address", func(t *testing.T) {
		var logs bytes.Buffer
		_, r, path := startWithDevice(t, PeerNode{NodeID: deviceNodeID}, nil, &logs)
		answers := func(c net.Conn) bool {
			if _, err := io.WriteString(c, message); err != nil {
				return false
			}
			res, err := http.ReadResponse(bufio.NewReader(c), nil)
			if err != nil {
				return false
			}
			_, _ = io.Copy(io.Discard, res.Body)
			return res.StatusCode == http.StatusServiceUnavailable
		}
		var open []net.Conn
		for range maxDeviceConns {
			c := dial(t, path)
			if !answers(c) {
				t.Fatalf("connection %d has no answer", len(open)+1)
			}
			open = append(open, c)
		}
		for range 3 {
			if answers(dial(t, path)) {
				t.Error("a connection over the limit has an answer")
			}
		}
		_ = open[0].Close()
		deadline := time.Now().Add(testTimeout)
		for !answers(dial(t, path)) {
			if time.Now().After(deadline) {
				t.Fatal("a closed connection does not give its place back")
			}
			time.Sleep(5 * time.Millisecond)
		}
		r.stop(t)
		if n := strings.Count(logs.String(), "too many connections"); n != 1 {
			t.Errorf("%d log lines, want 1", n)
		}
	})
}

// D105: the daemon does not wait without a limit for the header, the body or
// the next message of a connection.
func TestDeviceNodeTimeouts(t *testing.T) {
	w, path := newFakeWorld(t, "a38-freigabe")
	w.node = PeerNode{NodeID: deviceNodeID}
	startServer(t, worldConfig(t), newFakeBroker(), func(s *Server) {
		if s.deviceTimeouts != (deviceTimeouts{read: deviceReadTimeout, idle: deviceIdleTimeout}) {
			t.Errorf("time limits of the daemon = %+v", s.deviceTimeouts)
		}
		s.deviceNode, s.deviceTimeouts = w, deviceTimeouts{read: 100 * time.Millisecond, idle: 100 * time.Millisecond}
		s.devices = newDesk(t, nil, nil, config.Device{Name: "geraet-beispiel", NodeID: deviceNodeID})
	})
	for name, text := range map[string]string{
		"nothing":           "",
		"part a header":     "POST /v1/pending HTTP/1.1\r\nHost:",
		"part of a body":    "POST /v1/pending HTTP/1.1\r\nHost: a\r\nContent-Length: 10\r\n\r\n{",
		"no second message": "POST /v1/challenge HTTP/1.1\r\nHost: a\r\nContent-Length: 0\r\n\r\n",
	} {
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		_ = c.SetDeadline(time.Now().Add(testTimeout))
		_, _ = io.WriteString(c, text)
		if _, err := io.ReadAll(c); err != nil {
			t.Errorf("%s: the daemon keeps the connection: %v", name, err)
		}
	}
}
