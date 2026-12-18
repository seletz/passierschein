package daemon

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
)

// maxWaiting is the maximum number of waiting VMs of one world (D91). More
// attempts do not replace the first ones.
const maxWaiting = 16

// maxVMConns is the maximum number of connections of one VM. Each agent in
// the VM needs one.
const maxVMConns = 32

// waitPeriod is the time from the first attempt of a VM to the end of its
// place in the list. rejectPeriod is the time after a discard in which the
// attempts of the VM do not wait again (D139).
const (
	waitPeriod   = 24 * time.Hour
	rejectPeriod = 24 * time.Hour
)

// maxRejected is the maximum number of rejected VMs of one world that the
// daemon remembers. The oldest one goes first.
const maxRejected = 64

// Reasons why a VM cannot enter or wait.
var (
	errNotAdmitted = errors.New("the VM is not admitted in this world")
	errVMBusy      = errors.New("the VM has too many connections")
	errWaitingFull = errors.New("the VM is not admitted in this world, and too many VMs wait")
	errDiscarded   = errors.New("the human discarded the attempt of the VM; it does not wait again yet")
)

// vmKey names a VM: a node ID counts only together with its world (D83).
type vmKey struct{ world, nodeID string }

// vmConn is one connection of an admitted VM. done closes when the session
// ended.
type vmConn struct {
	conn net.Conn
	done chan struct{}
}

// admission holds the admitted and the waiting VMs of the worlds. Only a
// change over the admin socket changes the admitted VMs while the daemon
// runs; it writes the configuration file first (D91).
type admission struct {
	// file is the configuration file.
	file  *config.File
	clock clock.Clock
	// changes serializes the changes of the VMs.
	changes sync.Mutex

	mu     sync.Mutex
	worlds []config.World
	// waiting and rejected are the attempts by world, the oldest first. They
	// live only in memory. Call expireLocked before a use.
	waiting  map[string][]protocol.WaitingVM
	rejected map[string][]protocol.RejectedVM
	conns    map[vmKey][]*vmConn
}

func newAdmission(worlds []config.World, file *config.File, clk clock.Clock) *admission {
	return &admission{file: file, clock: clk, worlds: slices.Clone(worlds),
		waiting: map[string][]protocol.WaitingVM{}, rejected: map[string][]protocol.RejectedVM{}, conns: map[vmKey][]*vmConn{}}
}

// enter returns the assignment of a VM and registers its connection in one
// step, so that a removal at the same time finds the connection. leave must
// run at the end of the session. The error is errNotAdmitted or errVMBusy.
func (a *admission) enter(key vmKey, conn net.Conn) (vm config.VM, leave func(), err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	vm, ok := a.vmLocked(key)
	if !ok {
		return config.VM{}, nil, errNotAdmitted
	}
	if len(a.conns[key]) >= maxVMConns {
		return config.VM{}, nil, errVMBusy
	}
	c := &vmConn{conn: conn, done: make(chan struct{})}
	a.conns[key] = append(a.conns[key], c)
	return vm, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.conns[key] = slices.DeleteFunc(a.conns[key], func(o *vmConn) bool { return o == c })
		if len(a.conns[key]) == 0 {
			delete(a.conns, key)
		}
		close(c.done)
	}, nil
}

func (a *admission) vmLocked(key vmKey) (config.VM, bool) {
	for _, w := range a.worlds {
		if w.Name != key.world {
			continue
		}
		for _, vm := range w.VMs {
			if vm.NodeID == key.nodeID {
				return vm, true
			}
		}
	}
	return config.VM{}, false
}

// wait remembers the attempt of a VM that the human did not admit (D87).
// The error is errWaitingFull or errDiscarded.
func (a *admission) wait(world string, node PeerNode) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expireLocked()
	if slices.ContainsFunc(a.rejected[world], func(v protocol.RejectedVM) bool { return v.NodeID == node.NodeID }) {
		return errDiscarded
	}
	list := a.waiting[world]
	if slices.ContainsFunc(list, func(v protocol.WaitingVM) bool { return v.NodeID == node.NodeID }) {
		return nil
	}
	if len(list) >= maxWaiting {
		return errWaitingFull
	}
	a.waiting[world] = append(list, protocol.WaitingVM{NodeID: node.NodeID, ClaimedName: cleanName(node.Name),
		Tags: slices.Clone(node.Tags), FirstSeen: a.clock.Now().UTC().Truncate(time.Second)})
	return nil
}

// expireLocked forgets each attempt and each rejection after its time.
func (a *admission) expireLocked() {
	now := a.clock.Now()
	for world, list := range a.waiting {
		a.waiting[world] = slices.DeleteFunc(list, func(v protocol.WaitingVM) bool { return now.Sub(v.FirstSeen) >= waitPeriod })
	}
	for world, list := range a.rejected {
		a.rejected[world] = slices.DeleteFunc(list, func(v protocol.RejectedVM) bool { return !now.Before(v.Until) })
	}
}

// discard moves a waiting VM to the rejected ones (D139). It does not touch
// the configuration file: a restart of the daemon forgets the rejection.
func (a *admission) discard(key vmKey) *protocol.Error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expireLocked()
	list := a.waiting[key.world]
	i := slices.IndexFunc(list, func(v protocol.WaitingVM) bool { return v.NodeID == key.nodeID })
	if i < 0 {
		return protocol.Errorf(protocol.CodeNotFound, "no VM with this node ID waits in this world")
	}
	v := list[i]
	a.waiting[key.world] = slices.Delete(list, i, i+1)
	rejected := append(a.rejected[key.world], protocol.RejectedVM{NodeID: v.NodeID, ClaimedName: v.ClaimedName, Tags: v.Tags,
		Until: a.clock.Now().UTC().Truncate(time.Second).Add(rejectPeriod)})
	a.rejected[key.world] = slices.Delete(rejected, 0, max(len(rejected)-maxRejected, 0))
	return nil
}

// cleanName keeps the characters of a DNS name. The node sets its name
// itself, and the text goes to the terminal of the human.
func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '.', r == '_':
			return r
		}
		return -1
	}, name)
	return name[:min(len(name), 100)]
}

// list returns the VMs of each world.
func (a *admission) list() []protocol.WorldVMs {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expireLocked()
	out := []protocol.WorldVMs{}
	for _, w := range a.worlds {
		v := protocol.WorldVMs{World: w.Name, Projects: append([]string{}, w.Projects...),
			Waiting: append([]protocol.WaitingVM{}, a.waiting[w.Name]...), Rejected: append([]protocol.RejectedVM{}, a.rejected[w.Name]...),
			Admitted: []protocol.AdmittedVM{}}
		for _, vm := range w.VMs {
			v.Admitted = append(v.Admitted, protocol.AdmittedVM(vm))
		}
		out = append(out, v)
	}
	return out
}

// change writes one change into the configuration file, applies it and ends
// the sessions of the VM: their facts are no longer true. It returns the
// number of these sessions. If the file changed since the daemon read it,
// nothing changes. A discard changes only the memory.
func (a *admission) change(m *protocol.VMChange) (int, *protocol.Error) {
	a.changes.Lock()
	defer a.changes.Unlock()
	key := vmKey{m.World, m.NodeID}
	if m.Action == protocol.VMDiscard {
		return 0, a.discard(key)
	}
	if m.Action == protocol.VMAdmit && !a.canAdmit(key) {
		return 0, protocol.Errorf(protocol.CodeNotFound, "no VM with this node ID waits in this world; the VM must try to connect first")
	}
	vm := config.VM{NodeID: m.NodeID, Name: m.Name, Project: m.Project}
	cfg, err := a.file.Change(func(data []byte) (config.Edit, error) {
		switch m.Action {
		case protocol.VMAdmit:
			return config.AddVM(data, m.World, vm)
		case protocol.VMUpdate:
			return config.UpdateVM(data, m.World, vm)
		case protocol.VMRemove:
			return config.RemoveVM(data, m.World, m.NodeID)
		}
		return config.Edit{}, errors.New("the action is unknown")
	})
	if err != nil {
		return 0, changeError(err)
	}
	return a.apply(key, cfg.Worlds), nil
}

// canAdmit reports whether the VM waits. The human can also admit a VM after
// a discard.
func (a *admission) canAdmit(key vmKey) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expireLocked()
	return slices.ContainsFunc(a.waiting[key.world], func(v protocol.WaitingVM) bool { return v.NodeID == key.nodeID }) ||
		slices.ContainsFunc(a.rejected[key.world], func(v protocol.RejectedVM) bool { return v.NodeID == key.nodeID })
}

// apply takes the new VMs and ends the connections of the changed VM.
func (a *admission) apply(key vmKey, worlds []config.World) int {
	a.mu.Lock()
	// Only the VMs change. Each other key of the file needs a restart.
	for i := range a.worlds {
		for _, w := range worlds {
			if w.Name == a.worlds[i].Name {
				a.worlds[i].VMs = w.VMs
			}
		}
	}
	a.waiting[key.world] = slices.DeleteFunc(a.waiting[key.world], func(v protocol.WaitingVM) bool { return v.NodeID == key.nodeID })
	a.rejected[key.world] = slices.DeleteFunc(a.rejected[key.world], func(v protocol.RejectedVM) bool { return v.NodeID == key.nodeID })
	conns := slices.Clone(a.conns[key])
	a.mu.Unlock()

	for _, c := range conns {
		_ = c.conn.Close()
	}
	timeout := time.After(endTimeout)
	for _, c := range conns {
		select {
		case <-c.done:
		case <-timeout:
			return len(conns)
		}
	}
	return len(conns)
}

// changeError returns the protocol error of a failed change of the
// configuration file.
func changeError(err error) *protocol.Error {
	var edit *config.EditError
	switch {
	case errors.Is(err, config.ErrNoFile), errors.As(err, &edit):
		return protocol.Errorf(protocol.CodeInvalidRequest, "%s", oneLine(err))
	case errors.Is(err, config.ErrChanged):
		return protocol.Errorf(protocol.CodeConfigInvalid,
			"the configuration file changed since the daemon read it, so nothing is written; restart the daemon and try again")
	}
	return protocol.Errorf(protocol.CodeConfigInvalid, "cannot write the configuration file: %s", oneLine(err))
}

// oneLine returns the text of an error for a message of the protocol.
func oneLine(err error) string {
	text := strings.Join(strings.Fields(err.Error()), " ")
	return fmt.Sprintf("%.400s", text)
}
