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
	// FakeBackend says that the daemon has no real backend. It then takes any
	// program as the approval app, so an answer with Touch ID proves nothing:
	// the device is valid only with the fake backend (D109).
	FakeBackend bool
	// URL returns the address of the node of the approval, or the empty
	// text if the node has none.
	URL func(ctx context.Context) string
	// Record writes an event to the audit log. The daemon does nothing that
	// it cannot write (D36).
	Record func(ev audit.Event) error
	// EndGrants ends each grant that the device with the fingerprint
	// approved, and returns their number (D120). It can be nil.
	EndGrants func(fingerprint string) int
	// Notifier sends the notices. Without it, no device gets one.
	Notifier Notifier
	// Waiting returns the number of the requests that wait for a decision,
	// with the open one. Nil means one (D135).
	Waiting func() int
	// Locked reports whether the screen of the Mac is locked. Nil, or false,
	// also means that the daemon does not know it (D112, G69).
	Locked func() bool
	// PushTokens is the file with the device tokens. Without it, they are
	// in memory only.
	PushTokens string
	// Clock is the time source. Nil means the system clock.
	Clock clock.Clock
	// Logger gets the log lines. Nil means no log.
	Logger *slog.Logger
}

// Desk holds the devices and the requests that wait for them. All methods
// are safe for concurrent use.
type Desk struct {
	key         *ecdsa.PrivateKey
	daemonKey   []byte // the public key in X9.63 form
	store       Store
	ui          EnrolUI
	faked       bool
	fakeBackend bool
	url         func(context.Context) string
	record      func(audit.Event) error
	endGrants   func(string) int
	clock       clock.Clock
	log         *slog.Logger

	notifier      Notifier
	waiting       func() int
	locked        func() bool
	pushTokenPath string

	// enrolling is locked while an enrolment runs.
	enrolling sync.Mutex

	mu      sync.Mutex
	devices []config.Device
	window  *window
	// ticket is the request that waits, or the last one.
	ticket     *Ticket
	challenges []challenge
	rejections map[string]rejection
	// pushTokens holds the device token of each fingerprint.
	pushTokens map[string]string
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
	d := &Desk{key: opts.Key, daemonKey: pub, store: opts.Store, ui: opts.UI, faked: opts.Faked, fakeBackend: opts.FakeBackend, url: opts.URL,
		record: opts.Record, endGrants: opts.EndGrants, clock: opts.Clock, log: opts.Logger, devices: slices.Clone(opts.Devices),
		rejections: map[string]rejection{},
		notifier:   opts.Notifier, waiting: opts.Waiting, locked: opts.Locked, pushTokenPath: opts.PushTokens}
	if d.clock == nil {
		d.clock = clock.System{}
	}
	if d.log == nil {
		d.log = slog.New(slog.DiscardHandler)
	}
	d.loadPushTokens()
	return d, nil
}

// Listed reports whether the node belongs to a confirmed device.
func (d *Desk) Listed(nodeID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.ContainsFunc(d.devices, func(c config.Device) bool { return c.NodeID == nodeID })
}
