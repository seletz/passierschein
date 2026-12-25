package daemon

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/session"
)

// endTimeout limits the time that the daemon waits for the end of a session
// after it ended the connection.
const endTimeout = 5 * time.Second

// sessionName is a session name with its origin. The world and the node ID
// are empty for a local session.
type sessionName struct{ world, nodeID, name string }

// connected is one connected session.
type connected struct {
	name sessionName
	// end ends the connection of the session. It is nil for a local one.
	end func()
	// done closes after the end of the session.
	done chan struct{}
	// replaced reports that a new session of the same VM took the name.
	replaced bool
}

// registry holds the connected sessions of the agent socket and of the
// worlds. It finds a session name conflict (D25): two connected local
// sessions with the same name. A VM can thus not stop a local session or
// another VM with a guessed name (D132); a new session of a VM replaces the
// old session of this VM with the same name (D138). A session without a
// name never conflicts.
type registry struct {
	mu       sync.Mutex
	sessions map[session.ID]*connected
	names    map[sessionName]int
}

// newRegistry returns an empty registry.
func newRegistry() *registry {
	return &registry{sessions: map[session.ID]*connected{}, names: map[sessionName]int{}}
}

// add registers a session with its name. end ends its connection. It
// returns the sessions that the new one replaces; from now on their
// requests give nothing. The caller ends them.
func (r *registry) add(id session.ID, name sessionName, end func()) (old []*connected) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if name.name != "" && name.nodeID != "" {
		for _, c := range r.sessions {
			if c.name == name && !c.replaced {
				c.replaced = true
				r.names[name]--
				old = append(old, c)
			}
		}
	}
	r.sessions[id] = &connected{name: name, end: end, done: make(chan struct{})}
	if name.name != "" {
		r.names[name]++
	}
	return old
}

// remove removes a session after its end. It does nothing for an unknown ID.
func (r *registry) remove(id session.ID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.sessions[id]
	if !ok {
		return
	}
	delete(r.sessions, id)
	close(c.done)
	if c.name.name == "" || c.replaced {
		return
	}
	if r.names[c.name]--; r.names[c.name] <= 0 {
		delete(r.names, c.name)
	}
}

// conflict reports whether the session must not get an answer: another
// local session has the same name, or a new session replaced it.
func (r *registry) conflict(id session.ID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.sessions[id]
	return ok && (c.replaced || c.name.name != "" && r.names[c.name] > 1)
}

// endAll ends the sessions and waits for their end, at most endTimeout.
func endAll(old []*connected) {
	for _, c := range old {
		c.end()
	}
	timeout := time.After(endTimeout)
	for _, c := range old {
		select {
		case <-c.done:
		case <-timeout:
			return
		}
	}
}

// count returns the number of connected sessions.
func (r *registry) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sessions)
}

// newSessionID returns a random session ID: "s-" and 128 random bits in
// hexadecimal. The agent cannot guess or select it.
func newSessionID() (session.ID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return session.ID("s-" + hex.EncodeToString(b[:])), nil
}
