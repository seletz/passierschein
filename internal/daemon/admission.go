package daemon

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
)

// maxWaiting is the maximum number of waiting VMs of one world (D91). More
// attempts do not replace the first ones.
const maxWaiting = 16

// maxVMConns is the maximum number of connections of one VM. Each agent in
// the VM needs one.
const maxVMConns = 32

// Reasons why a VM cannot enter.
var (
	errNotAdmitted = errors.New("the VM is not admitted in this world")
	errVMBusy      = errors.New("the VM has too many connections")
)

// endTimeout limits the time that a change waits for the end of the
// sessions of a VM.
const endTimeout = 5 * time.Second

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
	// path and data are the configuration file and its content, as the
	// daemon read it or wrote it last. An empty path allows no change.
	path string
	// changes serializes the changes of the file.
	changes sync.Mutex
	data    []byte // guarded by changes

	mu      sync.Mutex
	worlds  []config.World
	waiting map[string][]protocol.WaitingVM
	conns   map[vmKey][]*vmConn
}

func newAdmission(worlds []config.World, path string, data []byte) *admission {
	return &admission{path: path, data: data, worlds: slices.Clone(worlds),
		waiting: map[string][]protocol.WaitingVM{}, conns: map[vmKey][]*vmConn{}}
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

// wait remembers the attempt of a VM that the human did not admit (D87). It
// reports false if the world has too many waiting VMs.
func (a *admission) wait(world string, node PeerNode, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	list := a.waiting[world]
	if slices.ContainsFunc(list, func(v protocol.WaitingVM) bool { return v.NodeID == node.NodeID }) {
		return true
	}
	if len(list) >= maxWaiting {
		return false
	}
	a.waiting[world] = append(list, protocol.WaitingVM{NodeID: node.NodeID, ClaimedName: cleanName(node.Name),
		Tags: slices.Clone(node.Tags), FirstSeen: now.UTC().Truncate(time.Second)})
	return true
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
	out := []protocol.WorldVMs{}
	for _, w := range a.worlds {
		v := protocol.WorldVMs{World: w.Name, Projects: append([]string{}, w.Projects...),
			Waiting: append([]protocol.WaitingVM{}, a.waiting[w.Name]...), Admitted: []protocol.AdmittedVM{}}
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
// nothing changes.
func (a *admission) change(m *protocol.VMChange) (int, *protocol.Error) {
	a.changes.Lock()
	defer a.changes.Unlock()
	if a.path == "" {
		return 0, protocol.Errorf(protocol.CodeInvalidRequest, "the daemon has no configuration file")
	}
	key := vmKey{m.World, m.NodeID}
	if m.Action == protocol.VMAdmit && !a.isWaiting(key) {
		return 0, protocol.Errorf(protocol.CodeNotFound, "no VM with this node ID waits in this world; the VM must try to connect first")
	}
	vm := config.VM{NodeID: m.NodeID, Name: m.Name, Project: m.Project}
	var edit config.Edit
	var err error
	switch m.Action {
	case protocol.VMAdmit:
		edit, err = config.AddVM(a.data, m.World, vm)
	case protocol.VMUpdate:
		edit, err = config.UpdateVM(a.data, m.World, vm)
	case protocol.VMRemove:
		edit, err = config.RemoveVM(a.data, m.World, m.NodeID)
	default:
		err = errors.New("the action is unknown")
	}
	if err != nil {
		return 0, protocol.Errorf(protocol.CodeInvalidRequest, "%s", oneLine(err))
	}
	cfg, err := config.Parse(edit.Data)
	if err != nil {
		return 0, protocol.Errorf(protocol.CodeConfigInvalid, "%s", oneLine(err))
	}
	if err := config.Replace(a.path, a.data, edit.Data); err != nil {
		if errors.Is(err, config.ErrChanged) {
			return 0, protocol.Errorf(protocol.CodeConfigInvalid,
				"the configuration file changed since the daemon read it, so nothing is written; restart the daemon and try again")
		}
		return 0, protocol.Errorf(protocol.CodeConfigInvalid, "cannot write the configuration file: %s", oneLine(err))
	}
	a.data = edit.Data
	return a.apply(key, cfg.Worlds), nil
}

func (a *admission) isWaiting(key vmKey) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.ContainsFunc(a.waiting[key.world], func(v protocol.WaitingVM) bool { return v.NodeID == key.nodeID })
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

// oneLine returns the text of an error for a message of the protocol.
func oneLine(err error) string {
	text := strings.Join(strings.Fields(err.Error()), " ")
	return fmt.Sprintf("%.400s", text)
}
