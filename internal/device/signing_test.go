package device

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
)

func newKey(t *testing.T) (*ecdsa.PrivateKey, []byte) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return k, pub
}

// D107, D123: a signature is valid only for its key, its domain and its
// exact bytes.
func TestVerify(t *testing.T) {
	k, pub := newKey(t)
	_, other := newKey(t)
	s, err := Sign(k, DomainReject, map[string]string{"decision": "deny"})
	if err != nil {
		t.Fatal(err)
	}
	changed := Signed{Payload: bytes.Replace(s.Payload, []byte("deny"), []byte("approve"), 1), Signature: s.Signature}
	for _, tt := range []struct {
		name   string
		key    []byte
		domain string
		s      Signed
		ok     bool
	}{
		{"valid", pub, DomainReject, s, true},
		{"other key", other, DomainReject, s, false},
		{"other domain", pub, DomainApproval, s, false},
		{"changed bytes", pub, DomainReject, changed, false},
		{"no signature", pub, DomainReject, Signed{Payload: s.Payload}, false},
		{"no key", nil, DomainReject, s, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := Verify(tt.key, tt.domain, tt.s); (err == nil) != tt.ok {
				t.Errorf("Verify() = %v, want ok %v", err, tt.ok)
			}
		})
	}
}

// D123: the fingerprint of a device changes with each of its two keys.
func TestDeviceFingerprint(t *testing.T) {
	_, a := newKey(t)
	_, b := newKey(t)
	_, c := newKey(t)
	fp := DeviceFingerprint(a, b)
	if len(fp) != 32 || fp == DeviceFingerprint(a, c) || fp == DeviceFingerprint(c, b) || fp == DeviceFingerprint(b, a) {
		t.Errorf("fingerprint = %q", fp)
	}
}
