// Package devicetest is a device in software for the tests of other
// packages: two P-256 keys in memory instead of a Secure Enclave, and no
// biometry. It speaks the protocol of package device.
package devicetest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"testing"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
)

// Device is a device in software.
type Device struct {
	t          testing.TB
	NodeID     string
	key, plain *ecdsa.PrivateKey
	// Key and PlainKey are the public keys.
	Key, PlainKey []byte
}

// New returns a device with new keys.
func New(t testing.TB, nodeID string) *Device {
	t.Helper()
	d := &Device{t: t, NodeID: nodeID}
	d.key, d.Key = newKey(t)
	d.plain, d.PlainKey = newKey(t)
	return d
}

func newKey(t testing.TB) (*ecdsa.PrivateKey, []byte) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return k, b
}

// Entry returns the device as an entry of the configuration.
func (d *Device) Entry(name string) config.Device {
	return config.Device{Name: name, NodeID: d.NodeID, Key: d.Key, PlainKey: d.PlainKey, ConfirmedWith: config.ConfirmedTouchID}
}

// Fingerprint returns the fingerprint of the device.
func (d *Device) Fingerprint() string { return device.DeviceFingerprint(d.Key, d.PlainKey) }

// Fetch signs a fetch with the challenge.
func (d *Device) Fetch(c device.Challenge) device.Signed {
	d.t.Helper()
	return d.sign(d.plain, device.DomainFetch, device.Fetch{Version: 1, Device: d.Fingerprint(), Challenge: c.Challenge})
}

// Offer decodes a signed request.
func (d *Device) Offer(s device.Signed) device.Offer {
	d.t.Helper()
	var o device.Offer
	if err := json.Unmarshal(s.Payload, &o); err != nil {
		d.t.Fatal(err)
	}
	return o
}

// Approve signs an approval for the entries and the lifetime.
func (d *Device) Approve(s device.Signed, lifetime int64, scope ...string) device.Signed {
	d.t.Helper()
	b := d.binding(s, device.Approve)
	b.Scope, b.Lifetime = scope, lifetime
	return d.sign(d.key, device.DomainApproval, b)
}

// Deny signs a rejection.
func (d *Device) Deny(s device.Signed) device.Signed {
	d.t.Helper()
	return d.sign(d.plain, device.DomainReject, d.binding(s, device.Deny))
}

func (d *Device) binding(s device.Signed, decision string) device.Binding {
	o := d.Offer(s)
	return device.Binding{Version: 1, RequestID: o.RequestID, ViewHash: device.ViewHash(s.Payload), Decision: decision,
		Scope: []string{}, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, Device: o.Device}
}

func (d *Device) sign(key *ecdsa.PrivateKey, domain string, v any) device.Signed {
	d.t.Helper()
	s, err := device.Sign(key, domain, v)
	if err != nil {
		d.t.Fatal(err)
	}
	return s
}
