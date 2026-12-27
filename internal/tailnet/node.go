package tailnet

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn"
	"tailscale.com/tsnet"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/daemon"
	"github.com/seletz/passierschein/internal/protocol"
)

// statusTimeout limits the question for the state of a node.
const statusTimeout = 2 * time.Second

// Options describes one node of the daemon.
type Options struct {
	// World is the name of the world. It is empty for the node of the
	// approval.
	World string
	// Approval marks the node of the approval (D105). It is no world.
	Approval bool
	// Untagged runs the node of the approval without a tag, as a device of
	// the user (D141). The node of a world ignores it.
	Untagged bool
	// Dir is the directory of the state of the node, made by [Join].
	Dir string
	// Port is the port of the node in the tailnet.
	Port int
	// ControlURL is the address of the control server. Empty is the
	// server of Tailscale. Only a test sets it.
	ControlURL string
}

// untagged reports whether the node has no tag. The node of a world always
// has one (D81).
func (o Options) untagged() bool { return o.Approval && o.Untagged }

// owner names the owner of the node of the approval. It is empty for a world.
func (o Options) owner() string {
	switch {
	case !o.Approval:
		return ""
	case o.Untagged:
		return protocol.OwnerUser
	}
	return protocol.OwnerTag
}

// Node is the node of the daemon in one world. Call [Node.Listen] once. A
// Node is safe for use by more than one goroutine.
type Node struct {
	opts Options

	mu     sync.Mutex
	srv    *tsnet.Server
	err    error
	closed bool
}

// New returns a node. It does not start the node.
func New(opts Options) *Node { return &Node{opts: opts} }

// World returns the name of the world, or the name of the node of the
// approval.
func (n *Node) World() string {
	if n.opts.Approval {
		return ApprovalHostname
	}
	return n.opts.World
}

// title names the node in a message.
func (n *Node) title() string {
	if n.opts.Approval {
		return "node of the approval"
	}
	return "world"
}

// joinCommand is the command that joins the node.
func (n *Node) joinCommand() string {
	if n.opts.Approval {
		return "a38 device join"
	}
	return "a38 world join " + n.opts.World
}

// Listen starts the node from its state and returns the listener on the
// port of the world. Only nodes of the tailnet reach the listener; the
// operating system has no listener (D85). Listen does not wait for the
// tailnet: the listener accepts connections as soon as the node is online.
func (n *Node) Listen() (net.Listener, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return nil, net.ErrClosed
	}
	ln, err := n.listen()
	if err != nil {
		n.err = err
		return nil, fmt.Errorf("tailnet: %s %q: %w", n.title(), n.World(), err)
	}
	return ln, nil
}

func (n *Node) listen() (net.Listener, error) {
	if err := checkStart(); err != nil {
		return nil, err
	}
	found, err := hasState(n.opts.Dir)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, n.notJoined()
	}
	if err := checkDir(n.opts.Dir); err != nil {
		return nil, err
	}
	setKeepalive()
	srv := &tsnet.Server{
		Dir:           n.opts.Dir,
		Hostname:      hostname(n.opts.Approval),
		AdvertiseTags: advertised(n.opts.untagged()),
		ControlURL:    n.opts.ControlURL,
		Logf:          discard,
		UserLogf:      discard,
	}
	// Listen starts the node.
	ln, err := srv.Listen("tcp", ":"+strconv.Itoa(n.opts.Port))
	if err != nil {
		_ = srv.Close()
		return nil, err
	}
	n.srv = srv
	return ln, nil
}

// notJoined is the finding for a node without a state.
func (n *Node) notJoined() error {
	return fmt.Errorf("the %s is not joined; run \"%s\", then restart the daemon", n.title(), n.joinCommand())
}

// Status returns the state of the node. It never holds a key or a URL.
func (n *Node) Status(ctx context.Context) protocol.WorldStatus {
	st := protocol.WorldStatus{Name: n.World(), Port: n.opts.Port, State: protocol.WorldStarting, Owner: n.opts.owner()}
	fail := func(reason string) protocol.WorldStatus {
		st.State, st.Reason = protocol.WorldError, reason
		return st
	}
	n.mu.Lock()
	srv, startErr := n.srv, n.err
	n.mu.Unlock()
	if srv == nil {
		if found, err := hasState(n.opts.Dir); err == nil && !found {
			st.State, st.Reason = protocol.WorldNotJoined, "The "+n.title()+" is not joined. Run \""+n.joinCommand()+"\", then restart the daemon."
			return st
		}
		if startErr != nil {
			return fail("The node did not start: " + startErr.Error())
		}
		return st
	}
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	lc, err := srv.LocalClient()
	if err != nil {
		return fail("The node did not start: " + err.Error())
	}
	s, err := lc.StatusWithoutPeers(ctx)
	if err != nil {
		return fail("The node gives no state: " + err.Error())
	}
	info := describe(s)
	st.Address = info.Address
	switch s.BackendState {
	case ipn.Running.String():
		if n.opts.untagged() && len(info.Tags) != 0 {
			return fail("The node has " + strings.Join(info.Tags, ", ") + ", but it must run without a tag: a tailnet does not count a node with a tag as a device of the user. Remove the node in the admin console of the tailnet and the directory " + n.opts.Dir + ", then join the " + n.title() + " again with a key without a tag.")
		}
		if !n.opts.untagged() && !slices.Contains(info.Tags, config.HostTag) {
			return fail("The node does not have " + config.HostTag + ". Check the node in the admin console of the tailnet.")
		}
		st.State = protocol.WorldJoined
	case ipn.NeedsLogin.String():
		return fail("The tailnet does not accept the node any more. Remove the directory " + n.opts.Dir + ", then join the " + n.title() + " again.")
	case ipn.NeedsMachineAuth.String():
		return fail("The tailnet waits for the approval of the node. Approve the node in the admin console of the tailnet.")
	}
	return st
}

// WhoIs returns the node of the tailnet with the source address of a
// connection that the listener of this node accepted (D84).
func (n *Node) WhoIs(ctx context.Context, remoteAddr string) (daemon.PeerNode, error) {
	n.mu.Lock()
	srv := n.srv
	n.mu.Unlock()
	if srv == nil {
		return daemon.PeerNode{}, net.ErrClosed
	}
	lc, err := srv.LocalClient()
	if err != nil {
		return daemon.PeerNode{}, err
	}
	who, err := lc.WhoIs(ctx, remoteAddr)
	if err != nil {
		return daemon.PeerNode{}, err
	}
	return peerNode(who), nil
}

// peerNode reads the node from an answer of WhoIs. Without a node, the
// result has no ID, and the daemon rejects it.
func peerNode(who *apitype.WhoIsResponse) daemon.PeerNode {
	if who == nil || who.Node == nil {
		return daemon.PeerNode{}
	}
	return daemon.PeerNode{
		NodeID: string(who.Node.StableID),
		Name:   strings.TrimSuffix(who.Node.Name, "."),
		Tags:   slices.Clone(who.Node.Tags),
		// Sharer marks a node that another tailnet shares with this one.
		// ShareeNode marks a node of a tailnet with which a node of this
		// one is shared.
		Shared: who.Node.Sharer != 0 || (who.Node.Hostinfo.Valid() && who.Node.Hostinfo.ShareeNode()),
	}
}

// Close stops the node. It can be called more than once and for a node that
// did not start.
func (n *Node) Close() error {
	n.mu.Lock()
	srv := n.srv
	n.srv, n.closed = nil, true
	n.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Close()
}
