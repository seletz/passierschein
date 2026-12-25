package device

import (
	"slices"
	"sync"

	"github.com/seletz/passierschein/internal/config"
)

// Options holds the parts of a [Desk].
type Options struct {
	// Devices lists the confirmed devices of the configuration.
	Devices []config.Device
}

// Desk holds the devices and the requests that wait for them. All methods
// are safe for concurrent use.
type Desk struct {
	mu      sync.Mutex
	devices []config.Device
}

// New returns a desk.
func New(opts Options) *Desk {
	return &Desk{devices: slices.Clone(opts.Devices)}
}

// Listed reports whether the node belongs to a confirmed device.
func (d *Desk) Listed(nodeID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.ContainsFunc(d.devices, func(c config.Device) bool { return c.NodeID == nodeID })
}

// EnrolOpen reports whether a window for the enrolment is open.
func (d *Desk) EnrolOpen() bool { return false }

// Enrol handles the enrolment of a device. It is the only call for a node
// that is not in the list.
func (d *Desk) Enrol(Node, EnrolRequest) (Signed, error) { return Signed{}, ErrEnrolClosed }

// Challenge returns a fresh random value for a fetch.
func (d *Desk) Challenge(nodeID string) (Challenge, error) { return Challenge{}, ErrUnavailable }

// Pending returns the waiting request, signed for the device of the node.
func (d *Desk) Pending(nodeID string, s Signed) (Signed, error) { return Signed{}, ErrUnavailable }

// Decide checks a signed decision for the request.
func (d *Desk) Decide(nodeID, requestID string, s Signed) (Result, error) {
	return Result{}, ErrUnavailable
}
