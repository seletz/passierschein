package daemon

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
)

// Limits of the connections on the node of the approval.
const (
	deviceReadTimeout = 10 * time.Second
	deviceIdleTimeout = time.Minute
	deviceHeaderBytes = 8 << 10
	// maxDeviceConns is the maximum number of connections from one address.
	// An app needs one or two.
	maxDeviceConns = 16
)

// deviceTimeouts are the time limits of a connection of a device.
type deviceTimeouts struct{ read, idle time.Duration }

// serveDevices starts the node of the approval and serves the protocol of
// the device until ctx ends (D105). The listener has no handler for an
// admin command and none for the agent protocol.
func (s *Server) serveDevices(ctx context.Context) {
	l, err := s.deviceNode.Listen()
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("the node of the approval does not run; the approval on the Mac continues", "error", err)
		}
		return
	}
	srv := &http.Server{
		Handler: device.Handler(s.devices, s.identifyDevice, func(n device.Node, reason error) {
			s.noteDevice(n.ID, nil, reason.Error())
		}),
		ReadHeaderTimeout: s.deviceTimeouts.read,
		ReadTimeout:       s.deviceTimeouts.read,
		WriteTimeout:      s.deviceTimeouts.read,
		IdleTimeout:       s.deviceTimeouts.idle,
		MaxHeaderBytes:    deviceHeaderBytes,
		// The log of package net/http can hold bytes of the peer.
		ErrorLog: slog.NewLogLogger(slog.DiscardHandler, slog.LevelError),
	}
	limited := &limitListener{Listener: l, conns: map[string]int{}, refused: func() {
		s.noteDevice("", nil, "too many connections from one address")
	}}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	s.log.Info("the node of the approval starts", "node", s.deviceNode.World())
	if err := srv.Serve(limited); err != nil && ctx.Err() == nil {
		s.log.Error("the node of the approval stopped", "error", err)
	}
}

// identifyDevice asks the node of the approval for the peer of a request
// (D105). It refuses each node that can never be a device: an unknown or a
// shared node, the personal assistant (D101), a daemon and a VM. If the
// node is in the list is the next question.
func (s *Server) identifyDevice(r *http.Request) (device.Node, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), whoisTimeout)
	defer cancel()
	node, err := s.deviceNode.WhoIs(ctx, r.RemoteAddr)
	reason := ""
	switch {
	case err != nil || config.ValidNodeID(node.NodeID) != nil:
		reason, node.NodeID = "the node is unknown in the tailnet", ""
	case node.Shared:
		reason = "the node is shared from another tailnet"
	case slices.ContainsFunc(node.Tags, s.neverDevice):
		reason = "the node has a tag that a device must not have"
	}
	if reason != "" {
		s.noteDevice(node.NodeID, node.Tags, reason)
		return device.Node{}, false
	}
	return device.Node{ID: node.NodeID, Name: cleanName(node.Name)}, true
}

// noteDevice writes a refused message to the log. A node that sends them in
// a loop gets one line in each minute, as on the node of a world.
func (s *Server) noteDevice(nodeID string, tags []string, reason string) {
	if write, skipped := s.rejects.note(logKey{s.deviceNode.World(), nodeID, reason}, s.clock.Now()); write {
		s.log.Warn("message on the node of the approval refused", "node_id", nodeID, "tags", tags, "reason", reason, "skipped", skipped)
	}
}

// limitListener closes a new connection if its address has too many already.
// The address names the node: the network of a tailnet checks it.
type limitListener struct {
	net.Listener
	refused func()

	mu    sync.Mutex
	conns map[string]int
}

// Accept returns the next connection within the limit.
func (l *limitListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		addr := c.RemoteAddr().String()
		if host, _, err := net.SplitHostPort(addr); err == nil {
			addr = host
		}
		if l.enter(addr) {
			return &limitedConn{Conn: c, leave: sync.OnceFunc(func() { l.leave(addr) })}, nil
		}
		_ = c.Close()
		l.refused()
	}
}

func (l *limitListener) enter(addr string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.conns[addr] >= maxDeviceConns {
		return false
	}
	l.conns[addr]++
	return true
}

func (l *limitListener) leave(addr string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.conns[addr]--; l.conns[addr] <= 0 {
		delete(l.conns, addr)
	}
}

// limitedConn gives its place back when it closes.
type limitedConn struct {
	net.Conn
	leave func()
}

// Close closes the connection.
func (c *limitedConn) Close() error {
	defer c.leave()
	return c.Conn.Close()
}

// neverDevice reports whether a node with the tag is no device.
func (s *Server) neverDevice(tag string) bool {
	return tag == config.AssistantTag || tag == config.HostTag || tag == config.DefaultVMTag ||
		slices.ContainsFunc(s.cfg.Worlds, func(w config.World) bool { return w.VMTag == tag })
}

// deviceStatus returns the state of the node of the approval, or nil
// without one.
func (s *Server) deviceStatus(ctx context.Context) *protocol.WorldStatus {
	if s.deviceNode == nil {
		return nil
	}
	st := s.deviceNode.Status(ctx)
	return &st
}

// noDevices is the answer to a command for the devices without the section
// device_approval.
func noDevices(id string) protocol.Message {
	return &protocol.ErrorResponse{ID: id, Error: *protocol.Errorf(protocol.CodeInvalidRequest,
		"the approval on a device is off: the configuration has no section device_approval")}
}

// deviceEnrol runs an enrolment. The message alone opens nothing (D108).
func (s *Server) deviceEnrol(ctx context.Context, id string) protocol.Message {
	if s.devices == nil {
		return noDevices(id)
	}
	d, err := s.devices.RunEnrolment(ctx)
	if err != nil {
		s.log.Warn("enrolment of a device failed", "reason", oneLine(err))
		return &protocol.ErrorResponse{ID: id, Error: *protocol.Errorf(protocol.CodeInvalidRequest, "%s", oneLine(err))}
	}
	e := deviceEntry(d)
	facts := []any{"device", e.Name, "node_id", e.NodeID, "fingerprint", e.Fingerprint, "confirmed_with", e.ConfirmedWith}
	if d.ConfirmedWith == config.ConfirmedNone {
		// Also after Touch ID in the approval app (D109).
		facts = append(facts, "note", "test only: the daemon uses the fake backend")
	}
	s.log.Info("a device is enrolled", facts...)
	return &protocol.DeviceEnrolled{ID: id, Device: e}
}

// devicesList returns the confirmed devices.
func (s *Server) devicesList(id string) protocol.Message {
	if s.devices == nil {
		return noDevices(id)
	}
	out := &protocol.Devices{ID: id, Devices: []protocol.DeviceEntry{}}
	for _, d := range s.devices.Devices() {
		out.Devices = append(out.Devices, deviceEntry(d))
	}
	return out
}

// deviceRemove removes a device (D120).
func (s *Server) deviceRemove(id, name string) protocol.Message {
	if s.devices == nil {
		return noDevices(id)
	}
	r, err := s.devices.Remove(name)
	if err != nil {
		return &protocol.ErrorResponse{ID: id, Error: *protocol.Errorf(protocol.CodeNotFound, "%s", oneLine(err))}
	}
	res := &protocol.DeviceRemoved{ID: id, EndedGrants: r.EndedGrants}
	if r.StoreErr != nil {
		res.Finding = "the daemon does not accept the device any more, but the configuration file still names it; remove the entry from device_approval.devices before the next start: " + changeError(r.StoreErr).Message
	}
	s.log.Info("a device is removed", "device", name, "ended_grants", r.EndedGrants, "file_changed", r.StoreErr == nil)
	return res
}

func deviceEntry(d config.Device) protocol.DeviceEntry {
	return protocol.DeviceEntry{Name: d.Name, NodeID: d.NodeID, Fingerprint: device.DeviceFingerprint(d.Key, d.PlainKey), ConfirmedWith: string(d.ConfirmedWith)}
}
