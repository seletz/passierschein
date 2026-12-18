package device

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"log/slog"
	"slices"
	"sync"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
)

// Store keeps the list of the devices. [config.File] implements it (G68).
type Store interface {
	AddDevice(d config.Device) error
	RemoveDevice(name string) error
}

// Options holds the parts of a [Desk].
type Options struct {
	// Key is the key with which the daemon signs.
	Key *ecdsa.PrivateKey
	// Devices lists the confirmed devices of the configuration.
	Devices []config.Device
	// Store keeps the list of the devices.
	Store Store
	// UI shows the enrolment on the Mac. Without it, no device enrols.
	UI EnrolUI
	// Faked says that UI confirms without Touch ID. Set it only with the
	// fake backend (D109).
	Faked bool
	// URL returns the address of the node of the approval, or the empty
	// text if the node has none.
	URL func(ctx context.Context) string
	// Record writes an event to the audit log. The daemon does nothing that
	// it cannot write (D36).
	Record func(ev audit.Event) error
	// EndGrants ends each grant that the device with the fingerprint
	// approved, and returns their number (D120). It can be nil.
	EndGrants func(fingerprint string) int
	// Clock is the time source. Nil means the system clock.
	Clock clock.Clock
	// Logger gets the log lines. Nil means no log.
	Logger *slog.Logger
}

// Desk holds the devices and the requests that wait for them. All methods
// are safe for concurrent use.
type Desk struct {
	key       *ecdsa.PrivateKey
	daemonKey []byte // the public key in X9.63 form
	store     Store
	ui        EnrolUI
	faked     bool
	url       func(context.Context) string
	record    func(audit.Event) error
	endGrants func(string) int
	clock     clock.Clock
	log       *slog.Logger

	// enrolling is locked while an enrolment runs.
	enrolling sync.Mutex

	mu      sync.Mutex
	devices []config.Device
	window  *window
}

// New returns a desk.
func New(opts Options) (*Desk, error) {
	if opts.Key == nil || opts.Store == nil || opts.URL == nil || opts.Record == nil {
		return nil, errors.New("device: the key, the store, the address and the audit log are necessary")
	}
	pub, err := opts.Key.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	d := &Desk{key: opts.Key, daemonKey: pub, store: opts.Store, ui: opts.UI, faked: opts.Faked, url: opts.URL,
		record: opts.Record, endGrants: opts.EndGrants, clock: opts.Clock, log: opts.Logger, devices: slices.Clone(opts.Devices)}
	if d.clock == nil {
		d.clock = clock.System{}
	}
	if d.log == nil {
		d.log = slog.New(slog.DiscardHandler)
	}
	return d, nil
}

// Listed reports whether the node belongs to a confirmed device.
func (d *Desk) Listed(nodeID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.ContainsFunc(d.devices, func(c config.Device) bool { return c.NodeID == nodeID })
}

// Challenge returns a fresh random value for a fetch.
func (d *Desk) Challenge(nodeID string) (Challenge, error) { return Challenge{}, ErrUnavailable }

// Pending returns the waiting request, signed for the device of the node.
func (d *Desk) Pending(nodeID string, s Signed) (Signed, error) { return Signed{}, ErrUnavailable }

// Decide checks a signed decision for the request.
func (d *Desk) Decide(nodeID, requestID string, s Signed) (Result, error) {
	return Result{}, ErrUnavailable
}
