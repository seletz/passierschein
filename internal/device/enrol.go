package device

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/token"
)

const (
	// EnrolLifetime is the time that a window for an enrolment is open
	// (D108).
	EnrolLifetime = 5 * time.Minute
	// OpenTimeout limits the dialog that opens the window.
	OpenTimeout = approval.DefaultTimeout
	// codeBytes is the length of the code: 128 bits (D128).
	codeBytes = 16
)

// Errors of an enrolment for the human on the Mac.
var (
	// ErrNoEnrolUI: the UI of the daemon has no view for an enrolment.
	ErrNoEnrolUI = errors.New("the daemon has no view for the enrolment of a device")
	// ErrEnrolBusy: another enrolment runs.
	ErrEnrolBusy = errors.New("another enrolment runs")
	// ErrNoAddress: the node of the approval is not in its tailnet.
	ErrNoAddress = errors.New("the node of the approval has no address; check it with \"a38 device status\"")
	// ErrNotConfirmed: Touch ID on the Mac did not confirm the step.
	ErrNotConfirmed = errors.New("the human did not confirm the step on the Mac")
	// ErrEnrolExpired: no device enrolled before the window closed.
	ErrEnrolExpired = errors.New("the time for the enrolment ended")
	// ErrProof: the node did not prove the code. The window stays open.
	ErrProof = errors.New("the proof of the code is wrong")
	// ErrKeys: the keys of the device are not usable. The window is closed.
	ErrKeys = errors.New("a device sent keys that are not valid, equal or known; the enrolment is closed")
	// ErrUnknownDevice: no device of the list has the name.
	ErrUnknownDevice = errors.New("the device is not in the list")
)

// EnrolUI shows the enrolment to the human on the Mac (UC21). Each
// confirmation needs Touch ID (D108).
type EnrolUI interface {
	// Open asks for the auth key of the device and for Touch ID.
	Open(ctx context.Context) (Opening, error)
	// Show shows the text of the QR code until ctx ends. The text holds the
	// auth key and the code: an implementation writes it to no log.
	Show(ctx context.Context, qr token.Token) error
	// Confirm shows the fingerprint of the device, asks for a name and for
	// Touch ID.
	Confirm(ctx context.Context, c Candidate) (Naming, error)
}

// Opening is the answer of [EnrolUI.Open].
type Opening struct {
	// AuthKey is the auth key with which the node of the app joins the
	// tailnet (D121).
	AuthKey token.Token
	// Auth is the result of Touch ID.
	Auth approval.AuthResult
}

// Candidate is a device that proved the code. It is not confirmed.
type Candidate struct {
	// Fingerprint covers both keys of the device.
	Fingerprint string
	// ClaimedName is the name that the node gives itself.
	ClaimedName string
	// TakenNames are the names of the devices in the list.
	TakenNames []string
	// Left is the time until the enrolment ends.
	Left time.Duration
}

// Naming is the answer of [EnrolUI.Confirm].
type Naming struct {
	// Name is the name that the human gives to the device.
	Name string
	// Auth is the result of Touch ID.
	Auth approval.AuthResult
}

// qrContent is the text of the QR code. The fingerprint reaches the device
// without the network (D108).
type qrContent struct {
	Version     int    `json:"v"`
	URL         string `json:"url"`
	AuthKey     string `json:"auth_key,omitempty"`
	Code        string `json:"code"`
	Fingerprint string `json:"fingerprint"`
}

// Receipt is the signed answer to a valid enrolment (D128). The app compares
// DaemonKey with the fingerprint of the QR code, then checks the signature
// with the domain [DomainEnrol].
type Receipt struct {
	Version   int    `json:"v"`
	DaemonKey []byte `json:"daemon_key"`
	// Key and PlainKey are the fingerprints of the two keys.
	Key      string `json:"key"`
	PlainKey string `json:"plain_key"`
	// Device is the fingerprint of the device that both screens show.
	Device string `json:"device"`
}

// window is an open enrolment for exactly one message of one device.
type window struct {
	code    []byte
	expires time.Time
	// result gets the outcome of that message. It has a buffer of one.
	result chan registration
}

type registration struct {
	device    config.Device
	claimed   string
	pushToken string
	err       error
}

// checkNodes is the next step after an enrolment that failed while the QR code
// was visible (RI28).
const checkNodes = "if this was not you, look for an unknown node in the admin console of the tailnet and remove it"

var codeText = base32.StdEncoding.WithPadding(base32.NoPadding)

// EnrolProof returns the proof that a device knows the code of the QR code:
// HMAC-SHA-256 with the code over [DomainEnrol] and both keys (D128).
func EnrolProof(code string, key, plainKey []byte) ([]byte, error) {
	c, err := codeText.DecodeString(strings.ToUpper(code))
	if err != nil {
		return nil, errors.New("the code is not valid")
	}
	return enrolProof(c, key, plainKey), nil
}

func enrolProof(code, key, plainKey []byte) []byte {
	m := hmac.New(sha256.New, code)
	m.Write([]byte(DomainEnrol))
	m.Write(key)
	m.Write(plainKey)
	return m.Sum(nil)
}

// EnrolOpen reports whether a window for the enrolment is open.
func (d *Desk) EnrolOpen() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.window != nil && !clock.Passed(d.clock.Now(), d.window.expires)
}

// Enrol handles the message of a device that enrols. It is the only call
// for a node that is not in the list. The first message with the right proof
// uses up the window: a code is valid one time (D108, D128). A wrong proof
// changes nothing: each node of the tailnet can send one, and nobody guesses
// 128 bits in five minutes (G82).
func (d *Desk) Enrol(n Node, r EnrolRequest) (Signed, error) {
	d.mu.Lock()
	w := d.window
	if w == nil || clock.Passed(d.clock.Now(), w.expires) {
		d.mu.Unlock()
		return Signed{}, ErrEnrolClosed
	}
	if !hmac.Equal(enrolProof(w.code, r.Key, r.PlainKey), r.Proof) {
		d.mu.Unlock()
		return Signed{}, ErrProof
	}
	d.window = nil
	known := slices.ContainsFunc(d.devices, func(c config.Device) bool {
		return c.NodeID == n.ID || slices.ContainsFunc([][]byte{c.Key, c.PlainKey}, func(k []byte) bool {
			return bytes.Equal(k, r.Key) || bytes.Equal(k, r.PlainKey)
		})
	})
	d.mu.Unlock()

	s, err := d.register(n, r, known)
	w.result <- registration{err: err, claimed: n.Name, pushToken: r.PushToken,
		device: config.Device{NodeID: n.ID, Key: bytes.Clone(r.Key), PlainKey: bytes.Clone(r.PlainKey)}}
	return s, err
}

// register checks the keys of a device that proved the code, and returns the
// signed receipt.
func (d *Desk) register(n Node, r EnrolRequest, known bool) (Signed, error) {
	if known || bytes.Equal(r.Key, r.PlainKey) || config.ValidDeviceKey(r.Key) != nil || config.ValidDeviceKey(r.PlainKey) != nil {
		return Signed{}, ErrKeys
	}
	fp := DeviceFingerprint(r.Key, r.PlainKey)
	if err := d.record(audit.Event{Type: audit.EventDeviceRegistered, Device: &audit.Device{NodeID: n.ID, KeyFingerprint: fp}}); err != nil {
		return Signed{}, ErrUnavailable
	}
	return Sign(d.key, DomainEnrol, Receipt{Version: 1, DaemonKey: d.daemonKey,
		Key: Fingerprint(r.Key), PlainKey: Fingerprint(r.PlainKey), Device: fp})
}

// RunEnrolment enrols one device and returns it. It needs Touch ID on the
// Mac two times: to open the window and to confirm the fingerprint (D108).
// The device reaches no request before RunEnrolment returns. The end of ctx
// closes the window.
func (d *Desk) RunEnrolment(ctx context.Context) (config.Device, error) {
	if d.ui == nil {
		return config.Device{}, ErrNoEnrolUI
	}
	if !d.enrolling.TryLock() {
		return config.Device{}, ErrEnrolBusy
	}
	defer d.enrolling.Unlock()
	url := d.url(ctx)
	if url == "" {
		return config.Device{}, ErrNoAddress
	}
	opening, err := d.askOpen(ctx)
	if err != nil {
		return config.Device{}, err
	}
	if err := d.record(audit.Event{Type: audit.EventEnrolmentOpened, Device: &audit.Device{}}); err != nil {
		return config.Device{}, fmt.Errorf("the enrolment is not open: %w", err)
	}

	expires := d.clock.Now().Add(EnrolLifetime)
	ctx, cancel := withTimeout(ctx, d.clock, EnrolLifetime)
	defer cancel()
	dev, err := d.enrolDevice(ctx, url, opening.AuthKey, expires)
	if err != nil {
		return config.Device{}, fmt.Errorf("%w; %s", err, checkNodes)
	}
	return dev, nil
}

// enrolDevice shows the QR code, waits for a device and confirms it.
func (d *Desk) enrolDevice(ctx context.Context, url string, authKey token.Token, expires time.Time) (config.Device, error) {
	reg, err := d.waitDevice(ctx, url, authKey, expires)
	if err != nil {
		return config.Device{}, err
	}
	return d.confirm(ctx, reg, expires)
}

// askOpen asks the human to open the window.
func (d *Desk) askOpen(ctx context.Context) (Opening, error) {
	ctx, cancel := withTimeout(ctx, d.clock, OpenTimeout)
	defer cancel()
	o, err := d.ui.Open(ctx)
	if err != nil {
		return Opening{}, fmt.Errorf("%w: %w", ErrNotConfirmed, err)
	}
	if _, ok := d.confirmedWith(o.Auth); !ok {
		return Opening{}, ErrNotConfirmed
	}
	return o, nil
}

// waitDevice opens the window, shows the QR code and waits for the message
// of one device.
func (d *Desk) waitDevice(ctx context.Context, url string, authKey token.Token, expires time.Time) (registration, error) {
	code := make([]byte, codeBytes)
	if _, err := rand.Read(code); err != nil {
		return registration{}, err
	}
	qr, err := json.Marshal(qrContent{Version: 1, URL: url, AuthKey: authKey.Reveal(), Code: codeText.EncodeToString(code), Fingerprint: Fingerprint(d.daemonKey)})
	if err != nil {
		return registration{}, err
	}
	w := &window{code: code, expires: expires, result: make(chan registration, 1)}
	d.mu.Lock()
	d.window = w
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.window == w {
			d.window = nil
		}
	}()

	// The QR code goes away as soon as the code is used.
	showCtx, hide := context.WithCancel(ctx)
	shown := make(chan error, 1)
	var view sync.WaitGroup
	view.Go(func() { shown <- d.ui.Show(showCtx, token.New(string(qr))) })
	defer func() {
		hide()
		view.Wait()
	}()
	select {
	case reg := <-w.result:
		return reg, reg.err
	case err := <-shown:
		if ctx.Err() != nil {
			return registration{}, ErrEnrolExpired
		}
		if err == nil {
			err = errors.New("the human closed the view")
		}
		return registration{}, fmt.Errorf("the QR code is not visible any more: %w", err)
	case <-ctx.Done():
		return registration{}, ErrEnrolExpired
	}
}

// confirm asks the human to compare the fingerprint, then stores the
// device. Without the confirmation, the daemon forgets it.
func (d *Desk) confirm(ctx context.Context, reg registration, expires time.Time) (config.Device, error) {
	dev := reg.device
	fp := DeviceFingerprint(dev.Key, dev.PlainKey)
	var taken []string
	for _, c := range d.Devices() {
		taken = append(taken, c.Name)
	}
	naming, err := d.ui.Confirm(ctx, Candidate{Fingerprint: fp, ClaimedName: reg.claimed, TakenNames: taken, Left: expires.Sub(d.clock.Now())})
	if ctx.Err() != nil || clock.Passed(d.clock.Now(), expires) {
		return config.Device{}, ErrEnrolExpired
	}
	if err != nil {
		return config.Device{}, fmt.Errorf("%w: %w", ErrNotConfirmed, err)
	}
	with, ok := d.confirmedWith(naming.Auth)
	if !ok {
		return config.Device{}, ErrNotConfirmed
	}
	if err := config.ValidDeviceName(naming.Name); err != nil {
		return config.Device{}, fmt.Errorf("the device is not in the list: %w", err)
	}
	dev.Name, dev.ConfirmedWith = naming.Name, with
	facts := &audit.Device{Name: dev.Name, NodeID: dev.NodeID, KeyFingerprint: fp}
	if err := d.record(audit.Event{Type: audit.EventDeviceConfirmed, Device: facts, Result: audit.Result{Detail: "confirmed with " + string(with)}}); err != nil {
		return config.Device{}, fmt.Errorf("the device is not in the list: %w", err)
	}
	if err := d.store.AddDevice(dev); err != nil {
		_ = d.record(audit.Event{Type: audit.EventDeviceRemoved, Device: facts, Result: audit.Result{Detail: "the daemon could not store the device"}})
		return config.Device{}, fmt.Errorf("the device is not in the list: %w", err)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.devices = append(d.devices, dev)
	d.setPushToken(fp, reg.pushToken)
	return dev, nil
}

// confirmedWith checks the confirmation of the human. A faked UI confirms
// nothing, and with the fake backend any program can be the app: such a device
// is valid only with the fake backend (D109).
func (d *Desk) confirmedWith(a approval.AuthResult) (config.Confirmation, bool) {
	if !a.OK {
		return "", false
	}
	if d.faked {
		return config.ConfirmedNone, true
	}
	switch a.Policy {
	case "biometrics", "biometrics_or_companion", "owner":
		if d.fakeBackend {
			return config.ConfirmedNone, true
		}
		return config.ConfirmedTouchID, true
	}
	return "", false
}

// Removal is the result of [Desk.Remove].
type Removal struct {
	// EndedGrants is the number of grants that the device approved.
	EndedGrants int
	// StoreErr is set if the configuration still names the device. The
	// running daemon does not accept it, but a restart would.
	StoreErr error
}

// Remove removes a device (D120). The device is out at once, before the
// daemon writes the file and the audit log: after a loss, no failure keeps
// it in.
func (d *Desk) Remove(name string) (Removal, error) {
	d.mu.Lock()
	i := slices.IndexFunc(d.devices, func(c config.Device) bool { return c.Name == name })
	if i < 0 {
		d.mu.Unlock()
		return Removal{}, ErrUnknownDevice
	}
	dev := d.devices[i]
	d.devices = slices.Delete(slices.Clone(d.devices), i, i+1)
	fp := DeviceFingerprint(dev.Key, dev.PlainKey)
	d.setPushToken(fp, "")
	d.challenges = slices.DeleteFunc(d.challenges, func(c challenge) bool { return c.device == fp })
	if d.ticket != nil {
		d.ticket.offers = slices.DeleteFunc(d.ticket.offers, func(o openOffer) bool { return o.Device == fp })
	}
	d.mu.Unlock()

	var r Removal
	if d.endGrants != nil {
		r.EndedGrants = d.endGrants(fp)
	}
	r.StoreErr = d.store.RemoveDevice(name)
	err := d.record(audit.Event{Type: audit.EventDeviceRemoved, Device: &audit.Device{Name: name, NodeID: dev.NodeID, KeyFingerprint: fp}})
	if err != nil {
		d.log.Error("the removal of a device is not in the audit log", "device", name)
	}
	return r, nil
}

// Devices returns the confirmed devices.
func (d *Desk) Devices() []config.Device {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.devices)
}

// CheckStart refuses a start with a real backend and a device that the
// human did not confirm with Touch ID (D109).
func CheckStart(realBackend bool, devices []config.Device) error {
	if !realBackend {
		return nil
	}
	for _, d := range devices {
		if d.ConfirmedWith != config.ConfirmedTouchID {
			return fmt.Errorf("the device %q was enrolled with the fake backend or without Touch ID; it is valid only with the fake backend. Remove it from device_approval.devices", d.Name)
		}
	}
	return nil
}

// withTimeout returns a context that ends after the time of the clock.
func withTimeout(ctx context.Context, clk clock.Clock, limit time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	t := clk.NewTimer(limit)
	go func() {
		defer t.Stop()
		select {
		case <-t.C():
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}
