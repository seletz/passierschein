package daemon

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
)

const deviceNodeID = "nGeraet1CNTRL"

// startWithDevice starts a daemon with the node of the approval on a Unix
// listener and with one device in the list.
func startWithDevice(t *testing.T, node PeerNode, whois error, logs io.Writer) (*fakeBroker, *running, string) {
	t.Helper()
	w, path := newFakeWorld(t, "a38-freigabe")
	w.node, w.whois = node, whois
	broker := newFakeBroker()
	r := startServer(t, worldConfig(t), broker, func(s *Server) {
		s.deviceNode = w
		s.devices = device.New(device.Options{Devices: []config.Device{{Name: "geraet-beispiel", NodeID: deviceNodeID}}})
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
		s.deviceNode, s.devices = w, device.New(device.Options{})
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
