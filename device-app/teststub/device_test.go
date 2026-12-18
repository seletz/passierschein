package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"testing"

	stub "example.invalid/geraeteapp"
)

func newDeviceKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func publicKey(t *testing.T, k *ecdsa.PrivateKey) []byte {
	t.Helper()
	p, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// deny ends a request, so that the next one becomes the oldest. The clock of
// the vectors stands still, so the minimum delay must be off.
func deny(t *testing.T, b *stub.Broker, plain *ecdsa.PrivateKey, id, device string, s stub.Signed) {
	t.Helper()
	b.MinDelay = 0
	var o stub.Offer
	if err := json.Unmarshal(s.Payload, &o); err != nil {
		t.Fatal(err)
	}
	d, err := stub.SignWith(plain, stub.RejectDomain, stub.Binding{Version: 1, RequestID: id, ViewHash: stub.HashOffer(s.Payload),
		Decision: stub.DecisionReject, Scope: []string{}, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, DeviceKey: device})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Decide(id, device, d); err != nil {
		t.Fatal(err)
	}
}
