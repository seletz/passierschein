package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
)

// acceptRetry is the pause after a failed accept, for example when the
// process has no free file descriptor.
const acceptRetry = 100 * time.Millisecond

// Limits of the drain before the server closes a connection. See
// [Server.closeConn].
const (
	drainLimit   = 1 << 20
	drainTimeout = 500 * time.Millisecond
)

// defaultHelloTimeout is the time that a VM has for hello. "a38 mcp" sends
// hello directly after it connects.
const defaultHelloTimeout = 10 * time.Second

// Options holds the parts of a [Server].
type Options struct {
	// Config is the loaded configuration. The server uses the socket
	// directory, the projects and the rules for the session name.
	Config *config.Config
	// Agent handles the requests of the agent socket.
	Agent AgentHandler
	// Admin handles the requests of the admin socket.
	Admin AdminHandler
	// Worlds lists the nodes of the daemon in the worlds (D81). It can be
	// empty.
	Worlds []World
	// DeviceNode is the node of the approval on a device (D105), and Devices
	// holds its state. Both are nil if the configuration has no section
	// device_approval. The node is no world: it takes no request of an
	// agent.
	DeviceNode World
	Devices    *device.Desk
	// ConfigPath is the configuration file, and ConfigData is its content
	// as read for Config. The daemon writes an admitted VM into the file
	// (D91). Without a path, it admits no VM.
	ConfigPath string
	ConfigData []byte
	// Logger receives the log of the socket layer. Nil discards the log.
	Logger *slog.Logger
	// Clock is the clock of the server. Nil is the system clock.
	Clock clock.Clock
}

// Server is the socket layer of the daemon: the agent socket, the admin
// socket and the session registry. Call [Server.Listen] once, then
// [Server.Serve] once.
type Server struct {
	cfg   *config.Config
	agent AgentHandler
	admin AdminHandler
	// worlds are the nodes of the daemon. The server closes them at its end.
	worlds []World
	// deviceNode is the node of the approval, or nil. The server closes it
	// at its end.
	deviceNode World
	devices    *device.Desk
	// vms holds the admitted and the waiting VMs.
	vms   *admission
	log   *slog.Logger
	clock clock.Clock
	reg   *registry
	// rejects limits the log lines for rejected nodes, also on the node of
	// the approval, sessions those for the sessions of a VM.
	rejects, sessions *logLimit
	// helloTimeout limits the time for hello of a VM. A test can change it.
	helloTimeout time.Duration
	// deviceTimeouts limits a connection of a device. A test can change it.
	deviceTimeouts deviceTimeouts
	// readPeer reads the peer data of a connection. A test can replace it.
	readPeer func(*net.UnixConn) (Peer, error)

	lock   *os.File
	agentL *net.UnixListener
	adminL *net.UnixListener

	mu     sync.Mutex
	conns  map[net.Conn]struct{}
	closed bool
	wg     sync.WaitGroup
}

// New returns a server. It does not create a socket.
func New(opts Options) (*Server, error) {
	if opts.Config == nil || opts.Agent == nil || opts.Admin == nil {
		return nil, errors.New("daemon: the configuration and both handlers are necessary")
	}
	if (opts.DeviceNode == nil) != (opts.Devices == nil) {
		return nil, errors.New("daemon: the node of the approval and its state are necessary together")
	}
	s := &Server{
		deviceNode:     opts.DeviceNode,
		devices:        opts.Devices,
		cfg:            opts.Config,
		agent:          opts.Agent,
		admin:          opts.Admin,
		worlds:         opts.Worlds,
		log:            opts.Logger,
		clock:          opts.Clock,
		reg:            newRegistry(),
		rejects:        newLogLimit(1),
		sessions:       newLogLimit(sessionLogLines),
		helloTimeout:   defaultHelloTimeout,
		deviceTimeouts: deviceTimeouts{read: deviceReadTimeout, idle: deviceIdleTimeout},
		readPeer:       readPeer,
		conns:          map[net.Conn]struct{}{},
	}
	if s.log == nil {
		s.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if s.clock == nil {
		s.clock = clock.System{}
	}
	s.vms = newAdmission(opts.Config.Worlds, opts.ConfigPath, opts.ConfigData, s.clock)
	return s, nil
}

// AgentSocket returns the path of the agent socket.
func (s *Server) AgentSocket() string { return s.cfg.AgentSocket() }

// AdminSocket returns the path of the admin socket.
func (s *Server) AdminSocket() string { return s.cfg.AdminSocket() }

// Listen creates the socket directory and both sockets (D43). It fails if
// a socket path is too long, if the directory has a mode other than 0700,
// or if another daemon uses the directory. It removes an old socket that
// no process serves.
func (s *Server) Listen() (err error) {
	if s.lock != nil {
		return errors.New("daemon: the server listens already")
	}
	dir := s.cfg.Paths.SocketDir
	paths := []string{s.AgentSocket(), s.AdminSocket()}
	for _, p := range paths {
		if err := checkSocketPath(p); err != nil {
			return err
		}
	}
	if err := prepareDir(dir); err != nil {
		return err
	}
	lock, err := lockDir(dir)
	if err != nil {
		return err
	}
	var listeners []*net.UnixListener
	defer func() {
		if err != nil {
			for i, l := range listeners {
				closeListener(l, paths[i])
			}
			_ = lock.Close()
		}
	}()
	for _, p := range paths {
		if err := removeStale(p); err != nil {
			return err
		}
		l, err := listen(p)
		if err != nil {
			return err
		}
		listeners = append(listeners, l)
	}
	s.lock, s.agentL, s.adminL = lock, listeners[0], listeners[1]
	return nil
}

// Serve accepts connections on both sockets and on the node of each world
// until ctx ends. Then it closes both sockets and removes them, closes each
// connection, ends each open request, stops the nodes and waits for the
// goroutines of the server. Call Listen before. A world that does not start
// does not stop the server.
func (s *Server) Serve(ctx context.Context) error {
	if s.agentL == nil {
		return errors.New("daemon: call Listen before Serve")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var accepts sync.WaitGroup
	accepts.Go(func() {
		s.acceptLoop(ctx, s.agentL, func(ctx context.Context, c net.Conn) { s.handleLocal(ctx, c, false) })
	})
	accepts.Go(func() {
		s.acceptLoop(ctx, s.adminL, func(ctx context.Context, c net.Conn) { s.handleLocal(ctx, c, true) })
	})
	for _, w := range s.worlds {
		accepts.Go(func() { s.serveWorld(ctx, w) })
	}
	if s.deviceNode != nil {
		accepts.Go(func() { s.serveDevices(ctx) })
	}

	<-ctx.Done()
	s.mu.Lock()
	s.closed = true
	closeListener(s.agentL, s.AgentSocket())
	closeListener(s.adminL, s.AdminSocket())
	for c := range s.conns {
		_ = c.Close()
	}
	s.mu.Unlock()
	s.closeWorlds()
	accepts.Wait()
	s.wg.Wait()
	if err := s.lock.Close(); err != nil {
		return fmt.Errorf("daemon: cannot unlock the socket directory: %w", err)
	}
	return nil
}

// acceptLoop accepts connections until the listener closes and calls handle
// for each connection in its own goroutine.
func (s *Server) acceptLoop(ctx context.Context, l net.Listener, handle func(context.Context, net.Conn)) {
	for {
		c, err := l.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return
			}
			s.log.Error("cannot accept a connection", "error", err)
			t := s.clock.NewTimer(acceptRetry)
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-t.C():
			}
			continue
		}
		if !s.track(c) {
			_ = c.Close()
			return
		}
		go func() {
			defer s.wg.Done()
			defer s.untrack(c)
			handle(ctx, c)
		}()
	}
}

// track registers an open connection. It returns false after the start of
// the shutdown.
func (s *Server) track(c net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.conns[c] = struct{}{}
	s.wg.Add(1)
	return true
}

// closeConn ends a connection so that the peer receives each response.
//
// If the server closes a socket while unread input is in its receive
// buffer, Linux sends a reset, and the peer can lose the last response, for
// example the error for an oversized message. closeConn therefore closes
// the write side first, then reads and discards the rest of the input up
// to drainLimit bytes or drainTimeout, and closes after that. The limits
// make sure that a peer cannot keep the connection open. At the shutdown of
// the server, closeConn closes at once.
func (s *Server) closeConn(ctx context.Context, c net.Conn) {
	defer func() { _ = c.Close() }()
	if ctx.Err() != nil {
		return
	}
	// A Unix socket and a connection of a tsnet node both have CloseWrite.
	half, ok := c.(interface{ CloseWrite() error })
	if !ok {
		return
	}
	if err := half.CloseWrite(); err != nil {
		return
	}
	if err := c.SetReadDeadline(s.clock.Now().Add(drainTimeout)); err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(c, drainLimit))
}

// untrack closes and removes a connection.
func (s *Server) untrack(c net.Conn) {
	_ = c.Close()
	s.mu.Lock()
	delete(s.conns, c)
	s.mu.Unlock()
}

// handleLocal reads the peer data and serves one connection of a Unix
// socket. It serves only a peer of the same user as the daemon.
func (s *Server) handleLocal(ctx context.Context, c net.Conn, admin bool) {
	defer s.closeConn(ctx, c)
	uc, ok := c.(*net.UnixConn)
	if !ok {
		s.log.Error("connection closed: it is not a connection of a Unix socket")
		return
	}
	peer, err := s.readPeer(uc)
	if err != nil {
		s.log.Warn("connection closed: cannot read the peer data", "error", err)
		return
	}
	if peer.UID != os.Getuid() {
		s.log.Warn("connection closed: the peer is a different user", "peer_uid", peer.UID, "peer_pid", peer.PID)
		return
	}
	if admin {
		s.serveAdmin(ctx, c)
		return
	}
	s.serveAgent(ctx, c, s.localFacts(peer))
}
