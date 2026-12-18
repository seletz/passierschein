package daemon

import (
	"bufio"
	"context"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// PeerNode describes the node that connects to a world, as the node of the
// daemon in this world knows it (WhoIs).
type PeerNode struct {
	// NodeID is the stable ID of the node. It is valid only in its world.
	NodeID string
	// Name is the name that the node gives itself. It is no fact.
	Name string
	// Tags lists the tags of the node. A device of a human has none.
	Tags []string
	// Shared reports whether another tailnet shares the node.
	Shared bool
}

// World is the node of the daemon in one world (D81). Package tailnet
// implements it.
type World interface {
	// World returns the name of the world.
	World() string
	// Listen starts the node and returns its listener. The server calls it
	// once.
	Listen() (net.Listener, error)
	// WhoIs returns the node with the source address of a connection that
	// the listener accepted.
	WhoIs(ctx context.Context, remoteAddr string) (PeerNode, error)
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

// whoisTimeout limits the question for the node of a connection.
const whoisTimeout = 5 * time.Second

// handleWorld handles one connection over the tailnet of a world. It checks
// the node before it reads a message (D84). The world is the node that
// accepted the connection, never a text of the agent (D83).
func (s *Server) handleWorld(ctx context.Context, w World, c net.Conn) {
	defer s.closeConn(ctx, c)
	node, reason := s.identify(ctx, w, c.RemoteAddr().String())
	key := vmKey{w.World(), node.NodeID}
	answer := "the daemon does not accept this node; the human must admit the VM first"
	var vm config.VM
	if reason == "" {
		var leave func()
		var err error
		switch vm, leave, err = s.vms.enter(key, c); {
		case err == nil:
			defer leave()
		case errors.Is(err, errVMBusy):
			reason = err.Error()
			answer = "the VM has too many connections; end other sessions in the VM"
		default:
			reason = "the VM is not admitted in this world; it waits for the admission"
			if !s.vms.wait(key.world, node, s.clock.Now()) {
				reason = "the VM is not admitted in this world, and too many VMs wait"
			}
		}
	}
	if reason != "" {
		if write, skipped := s.rejects.note(rejectKey{key.world, node.NodeID, reason}, s.clock.Now()); write {
			s.log.Warn("connection of a world rejected", "world", key.world, "reason", reason, "node_id", node.NodeID, "tags", node.Tags, "skipped", skipped)
		}
		out := &wire{r: bufio.NewReader(c), w: c, log: s.log}
		out.send("", &protocol.ErrorResponse{Error: *protocol.Errorf(protocol.CodePeerRejected, "%s", answer)})
		return
	}
	s.serveVM(ctx, c, session.Facts{Origin: session.OriginVM, Project: vm.Project, World: key.world,
		NodeID: vm.NodeID, VMName: vm.Name, Tags: slices.Clone(node.Tags)})
}

// identify asks the node of the world for the peer of a connection and
// checks that it is a VM of this world. It returns the reason of a
// rejection for the log. If the VM is admitted is the next question; the
// node ID counts only together with the world (D83).
func (s *Server) identify(ctx context.Context, w World, remoteAddr string) (PeerNode, string) {
	world, ok := s.cfg.World(w.World())
	if !ok {
		return PeerNode{}, "the world is not in the configuration"
	}
	ctx, cancel := context.WithTimeout(ctx, whoisTimeout)
	defer cancel()
	node, err := w.WhoIs(ctx, remoteAddr)
	switch {
	case err != nil || config.ValidNodeID(node.NodeID) != nil:
		return PeerNode{}, "the node is unknown in the tailnet"
	case len(node.Tags) == 0:
		return node, "the node has no tag"
	case !slices.Contains(node.Tags, world.VMTag):
		return node, "the node does not have the tag of the VMs"
	case slices.Contains(node.Tags, config.AssistantTag), slices.Contains(node.Tags, config.HostTag):
		// A VM is never also the assistant or a daemon (D82).
		return node, "the node has a tag that a VM must not have"
	case node.Shared:
		return node, "the node is shared from another tailnet"
	}
	return node, ""
}

// closeWorlds stops the node of each world and the node of the approval. It
// ends their listeners.
func (s *Server) closeWorlds() {
	var wg sync.WaitGroup
	nodes := slices.Clone(s.worlds)
	if s.deviceNode != nil {
		nodes = append(nodes, s.deviceNode)
	}
	for _, w := range nodes {
		wg.Go(func() {
			if err := w.Close(); err != nil {
				s.log.Warn("cannot stop a node", "node", w.World(), "error", err)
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
