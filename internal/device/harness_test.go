package device

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/token"
)

// testTimeout limits each wait of a test.
const testTimeout = 10 * time.Second

// authKey is an invented auth key.
const authKey = "a38-test-auth-key-geraet-0001"

var touchID = approval.AuthResult{Policy: "biometrics", OK: true}

// memStore is the list of the devices in memory.
type memStore struct {
	mu      sync.Mutex
	devices []config.Device
	err     error
}

func (m *memStore) AddDevice(d config.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err == nil {
		m.devices = append(m.devices, d)
	}
	return m.err
}

func (m *memStore) RemoveDevice(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err == nil {
		m.devices = slices.DeleteFunc(m.devices, func(d config.Device) bool { return d.Name == name })
	}
	return m.err
}

// enrolUI is the human on the Mac. A call of it stands for Touch ID.
type enrolUI struct {
	open    approval.AuthResult
	confirm approval.AuthResult
	name    string
	qr      chan qrContent
	// asked gets each candidate. answer, if set, holds the confirmation
	// back until the test sends.
	asked  chan Candidate
	answer chan struct{}
}

func (u *enrolUI) Open(context.Context) (Opening, error) {
	return Opening{AuthKey: token.New(authKey), Auth: u.open}, nil
}

func (u *enrolUI) Show(ctx context.Context, qr token.Token) error {
	var c qrContent
	if err := json.Unmarshal([]byte(qr.Reveal()), &c); err != nil {
		return err
	}
	u.qr <- c
	<-ctx.Done()
	return nil
}

func (u *enrolUI) Confirm(ctx context.Context, c Candidate) (Naming, error) {
	u.asked <- c
	if u.answer != nil {
		select {
		case <-u.answer:
		case <-ctx.Done():
			return Naming{}, ctx.Err()
		}
	}
	return Naming{Name: u.name, Auth: u.confirm}, nil
}

// harness is one desk with all fakes.
type harness struct {
	t     *testing.T
	desk  *Desk
	clk   *clock.Fake
	store *memStore
	ui    *enrolUI

	mu       sync.Mutex
	events   []audit.Event
	auditErr error
}

func newHarness(t *testing.T, change ...func(*Options)) *harness {
	t.Helper()
	key, _ := newKey(t)
	h := &harness{t: t, clk: clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)), store: &memStore{},
		ui: &enrolUI{open: touchID, confirm: touchID, name: "geraet-beispiel", qr: make(chan qrContent, 1), asked: make(chan Candidate, 1)}}
	o := Options{Key: key, Store: h.store, UI: h.ui, Clock: h.clk, Record: h.record,
		URL: func(context.Context) string { return "http://100.64.0.2:8439" }}
	for _, c := range change {
		c(&o)
	}
	var err error
	if h.desk, err = New(o); err != nil {
		t.Fatal(err)
	}
	return h
}

func (h *harness) record(ev audit.Event) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.auditErr != nil {
		return h.auditErr
	}
	h.events = append(h.events, ev)
	return nil
}

func (h *harness) types() []audit.EventType {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []audit.EventType
	for _, ev := range h.events {
		out = append(out, ev.Type)
	}
	return out
}

type enrolResult struct {
	dev config.Device
	err error
}

// enrol starts an enrolment.
func (h *harness) enrol() <-chan enrolResult {
	ch := make(chan enrolResult, 1)
	go func() {
		d, err := h.desk.RunEnrolment(context.Background())
		ch <- enrolResult{d, err}
	}()
	return ch
}

// recv waits for a value.
func recv[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testTimeout):
		t.Fatal("no value arrived in time")
		panic("unreachable")
	}
}

// softDevice is a device in software: two P-256 keys.
type softDevice struct {
	node       Node
	key, plain *ecdsa.PrivateKey
	pub, ppub  []byte
}

func newDevice(t *testing.T, node string) *softDevice {
	t.Helper()
	d := &softDevice{node: Node{ID: node, Name: "iphone.beispiel.ts.net"}}
	d.key, d.pub = newKey(t)
	d.plain, d.ppub = newKey(t)
	return d
}

// request returns the message of the device for the code.
func (s *softDevice) request(t *testing.T, code string) EnrolRequest {
	t.Helper()
	p, err := EnrolProof(code, s.pub, s.ppub)
	if err != nil {
		t.Fatal(err)
	}
	return EnrolRequest{Key: s.pub, PlainKey: s.ppub, Proof: p}
}

// entry returns the device as the list of the configuration has it.
func (s *softDevice) entry(name string) config.Device {
	return config.Device{Name: name, NodeID: s.node.ID, Key: s.pub, PlainKey: s.ppub, ConfirmedWith: config.ConfirmedTouchID}
}

var errTest = errors.New("test")

func contains(t *testing.T, v any, text string) bool {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Contains(string(b), text)
}
