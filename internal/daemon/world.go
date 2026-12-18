package daemon

import (
	"bufio"
	"context"
	"net"
	"sync"

	"github.com/seletz/passierschein/internal/protocol"
)

// World is the node of the daemon in one world (D81). Package tailnet
// implements it.
type World interface {
	// World returns the name of the world.
	World() string
	// Listen starts the node and returns its listener. The server calls it
	// once.
	Listen() (net.Listener, error)
	// Status returns the state of the node.
	Status(ctx context.Context) protocol.WorldStatus
	// Close stops the node.
	Close() error
}

// serveWorld starts the node of a world and accepts its connections until
// ctx ends. The listener of a world has no handler for an admin command
// (D85).
func (s *Server) serveWorld(ctx context.Context, w World) {
	l, err := w.Listen()
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("the node of a world does not run; the other worlds and the local sockets continue", "world", w.World(), "error", err)
		}
		return
	}
	// The accept loop ends with the listener, also if the node does not
	// close it.
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	s.log.Info("the node of a world starts", "world", w.World())
	s.acceptLoop(ctx, l, func(ctx context.Context, c net.Conn) { s.handleWorld(ctx, w, c) })
}

// handleWorld handles one connection over the tailnet of a world.
//
// The daemon cannot identify the peer yet, so it rejects each connection
// before it reads a message (D84).
func (s *Server) handleWorld(ctx context.Context, w World, c net.Conn) {
	defer s.closeConn(ctx, c)
	s.log.Warn("connection of a world rejected", "world", w.World(), "reason", "the peer is not identified")
	out := &wire{r: bufio.NewReader(c), w: c, log: s.log}
	out.send("", &protocol.ErrorResponse{Error: *protocol.Errorf(protocol.CodePeerRejected,
		"the daemon does not accept this node; the human must admit the VM first")})
}

// closeWorlds stops the node of each world. It ends their listeners.
func (s *Server) closeWorlds() {
	var wg sync.WaitGroup
	for _, w := range s.worlds {
		wg.Go(func() {
			if err := w.Close(); err != nil {
				s.log.Warn("cannot stop the node of a world", "world", w.World(), "error", err)
			}
		})
	}
	wg.Wait()
}

// worldStatus returns the state of each world in the order of the
// configuration. It asks all nodes at the same time.
func (s *Server) worldStatus(ctx context.Context) []protocol.WorldStatus {
	if len(s.worlds) == 0 {
		return nil
	}
	out := make([]protocol.WorldStatus, len(s.worlds))
	var wg sync.WaitGroup
	for i, w := range s.worlds {
		wg.Go(func() { out[i] = w.Status(ctx) })
	}
	wg.Wait()
	return out
}
