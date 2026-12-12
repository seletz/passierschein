// Package tailnetspike is throwaway code for issue #181. It is not
// production code. It models a daemon that has one tsnet node per tailnet
// ("world"), identifies a VM by WhoIs on the node that accepted the
// connection, and uses only a fake backend with invented data.
package tailnetspike

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/tailcfg"
)

// WhoIser is the part of the tsnet local client that the daemon uses.
// *local.Client from tsnet.Server.LocalClient satisfies it.
type WhoIser interface {
	WhoIs(ctx context.Context, remoteAddr string) (*apitype.WhoIsResponse, error)
}

// World is one tailnet with its own daemon node. The daemon configuration,
// not the agent, maps a world to a project and an environment.
type World struct {
	Name     string // invented, for example welt-a
	Project  string
	Env      string // dev, test or prod
	VMTag    string // tag that a VM node must have
	Enrolled map[tailcfg.StableNodeID]string
	WhoIs    WhoIser
}

// Identity holds the checked facts about the peer of one connection.
type Identity struct {
	World   string   `json:"world"`
	Project string   `json:"project"`
	Env     string   `json:"env"`
	NodeID  string   `json:"node_id"`
	VMName  string   `json:"vm_name"` // from the enrolment list, not from the node
	Tags    []string `json:"tags"`
	Addr    string   `json:"tailnet_addr"`
	Way     string   `json:"way"` // tailnet or relay
}

// Request is one line of the spike agent protocol.
type Request struct {
	Type        string   `json:"type"` // request_credentials; anything else is refused
	Refs        []string `json:"refs"`
	SessionName string   `json:"session_name"`
	Task        string   `json:"task"`
	Reason      string   `json:"reason"`
	// ClaimedWorld is an agent statement. The daemon never uses it for a
	// decision; it only logs it next to the checked world.
	ClaimedWorld string `json:"world,omitempty"`
}

// Response is the answer of the daemon.
type Response struct {
	Code   string            `json:"code"`
	Values map[string]string `json:"values,omitempty"`
}

// ApprovalRequest is what the approval app gets. It has names only.
type ApprovalRequest struct {
	Facts       Identity `json:"facts"`
	Refs        []string `json:"refs"`
	SessionName string   `json:"session_name"`
	Task        string   `json:"task"`
	Reason      string   `json:"reason"`
	ClaimWorld  string   `json:"claimed_world,omitempty"`
}

// Notice is the one-way hint to pa in option O2. It has names only.
type Notice struct {
	RequestID string   `json:"request_id"`
	World     string   `json:"world"`
	VMName    string   `json:"vm_name"`
	Project   string   `json:"project"`
	Env       string   `json:"env"`
	RefCount  int      `json:"ref_count"`
	Vaults    []string `json:"vaults"`
}

// AuditEntry is a simplified audit event with the fields that the tailnet
// way adds.
type AuditEntry struct {
	Seq         int      `json:"seq"`
	Event       string   `json:"event"`
	RequestID   string   `json:"request_id,omitempty"`
	World       string   `json:"world,omitempty"`
	NodeID      string   `json:"node_id,omitempty"`
	VMName      string   `json:"vm_name,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Addr        string   `json:"tailnet_addr,omitempty"`
	Way         string   `json:"way,omitempty"`
	NoticeVia   []string `json:"notice_via,omitempty"`
	ClaimWorld  string   `json:"claimed_world,omitempty"`
	SessionName string   `json:"session_name,omitempty"`
	Refs        []string `json:"refs,omitempty"`
	Result      string   `json:"result"`
}

// Daemon is the spike daemon. Backend is a fake: reference to invented value.
type Daemon struct {
	Backend map[string]string
	// Allowed lists the references per project and environment.
	Allowed map[string][]string
	// Approve stands in for the approval app with Touch ID. It returns the
	// decision; nothing else can approve.
	Approve func(ApprovalRequest) bool
	// Notify is option O2: a one-way notice. It has no return value, so no
	// decision can come back on this way.
	Notify func(Notice)

	mu    sync.Mutex
	seq   int
	audit []AuditEntry
}

// Audit returns a copy of the audit entries.
func (d *Daemon) Audit() []AuditEntry {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.audit)
}

func (d *Daemon) write(e AuditEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seq++
	e.Seq = d.seq
	d.audit = append(d.audit, e)
}

// Errors of the identity check.
var (
	ErrNotTagged   = errors.New("peer node has no tags")
	ErrWrongTag    = errors.New("peer node does not have the vm tag")
	ErrShared      = errors.New("peer node is shared from another tailnet")
	ErrNotEnrolled = errors.New("peer node is not enrolled in this world")
)

// Identify asks WhoIs on the node of world w and checks the peer.
func Identify(ctx context.Context, w *World, remoteAddr string) (Identity, error) {
	who, err := w.WhoIs.WhoIs(ctx, remoteAddr)
	if err != nil {
		return Identity{}, fmt.Errorf("whois: %w", err)
	}
	n := who.Node
	if !n.IsTagged() {
		return Identity{}, ErrNotTagged
	}
	if !slices.Contains(n.Tags, w.VMTag) {
		return Identity{}, ErrWrongTag
	}
	if n.Sharer != 0 {
		return Identity{}, ErrShared
	}
	name, ok := w.Enrolled[n.StableID]
	if !ok {
		return Identity{}, ErrNotEnrolled
	}
	return Identity{
		World:   w.Name,
		Project: w.Project,
		Env:     w.Env,
		NodeID:  string(n.StableID),
		VMName:  name,
		Tags:    slices.Clone(n.Tags),
		Addr:    remoteAddr,
		Way:     "tailnet",
	}, nil
}

// ServeWorld accepts connections on the tsnet listener of one world. The
// listener serves the agent protocol only. There is no admin handler.
func (d *Daemon) ServeWorld(ctx context.Context, w *World, ln net.Listener) error {
	for {
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			id, err := Identify(ctx, w, c.RemoteAddr().String())
			if err != nil {
				d.write(AuditEntry{Event: "rejected_peer", World: w.Name, Addr: c.RemoteAddr().String(), Way: "tailnet", Result: err.Error()})
				_ = json.NewEncoder(c).Encode(Response{Code: "peer_rejected"})
				return
			}
			d.ServeConn(c, id)
		}()
	}
}

// ServeConn runs the agent protocol on one connection with a known identity.
func (d *Daemon) ServeConn(c net.Conn, id Identity) {
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 0, 4096), 64*1024)
	enc := json.NewEncoder(c)
	for sc.Scan() {
		var req Request
		dec := json.NewDecoder(bytesReader(sc.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			_ = enc.Encode(Response{Code: "invalid_request"})
			continue
		}
		_ = enc.Encode(d.handle(id, req))
	}
}

func (d *Daemon) handle(id Identity, req Request) Response {
	d.mu.Lock()
	rid := fmt.Sprintf("req-%d", d.seq+1)
	d.mu.Unlock()
	base := AuditEntry{
		RequestID: rid, World: id.World, NodeID: id.NodeID, VMName: id.VMName,
		Tags: id.Tags, Addr: id.Addr, Way: id.Way, ClaimWorld: req.ClaimedWorld,
		SessionName: req.SessionName, Refs: req.Refs,
	}
	if req.Type != "request_credentials" {
		e := base
		e.Event, e.Result = "rejected", "unknown_type"
		d.write(e)
		return Response{Code: "invalid_request"}
	}
	e := base
	e.Event, e.Result = "request", "ok"
	d.write(e)

	allowed := d.Allowed[id.Project+"/"+id.Env]
	for _, r := range req.Refs {
		if !slices.Contains(allowed, r) {
			e := base
			e.Event, e.Result = "rejected", "not_allowed"
			d.write(e)
			return Response{Code: "not_allowed"}
		}
	}
	if id.Env != "dev" {
		e := base
		e.Event, e.Result = "rejected", "exec_required"
		d.write(e)
		return Response{Code: "exec_required"}
	}

	via := []string{"app"}
	if d.Notify != nil {
		vaults := []string{}
		for _, r := range req.Refs {
			vaults = append(vaults, vaultOf(r))
		}
		d.Notify(Notice{RequestID: rid, World: id.World, VMName: id.VMName, Project: id.Project, Env: id.Env, RefCount: len(req.Refs), Vaults: vaults})
		via = append(via, "pa-hinweis")
	}
	ok := d.Approve != nil && d.Approve(ApprovalRequest{Facts: id, Refs: req.Refs, SessionName: req.SessionName, Task: req.Task, Reason: req.Reason, ClaimWorld: req.ClaimedWorld})
	e = base
	e.Event, e.NoticeVia = "decision", via
	if !ok {
		e.Result = "denied"
		d.write(e)
		return Response{Code: "denied"}
	}
	e.Result = "approved"
	d.write(e)

	vals := map[string]string{}
	for _, r := range req.Refs {
		vals[r] = d.Backend[r]
	}
	e = base
	e.Event, e.Result = "delivery", "ok"
	d.write(e)
	return Response{Code: "ok", Values: vals}
}

func vaultOf(ref string) string {
	// op://vault/item/field
	s := ref
	if len(s) > 5 && s[:5] == "op://" {
		s = s[5:]
	}
	for i := range len(s) {
		if s[i] == '/' {
			return s[:i]
		}
	}
	return s
}
