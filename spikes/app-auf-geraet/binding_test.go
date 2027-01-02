package appspike

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"
)

const (
	refPW   = "beispiel.app.k8s-dev/datenbank-dev/password"
	refUser = "beispiel.app.k8s-dev/datenbank-dev/username"
)

var t0 = time.Unix(1797069600, 0)

func testView(id string) View {
	return View{RequestID: id,
		Facts:    Facts{World: "welt-a", VMName: "vm-beispiel", Project: "beispielprojekt", Env: "dev", Refs: []string{refPW, refUser}},
		Claims:   Claims{SessionName: "beispiel-agent", Reason: "Migration testen"},
		Deadline: t0.Add(2 * time.Minute).Unix()}
}

// softDevice stands for the native app: pinned daemon key, software key in
// the format of the Secure Enclave.
type softDevice struct {
	key    *ecdsa.PrivateKey
	fp     string
	daemon []byte
}

func newDevice(t *testing.T, b *Broker, confirm bool) *softDevice {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := k.PublicKey.Bytes()
	d := &softDevice{key: k, fp: Fingerprint(pub), daemon: b.PublicKey()}
	if confirm {
		b.ConfirmDevice(pub)
	}
	return d
}

// open checks the signature of the daemon before it shows anything.
func (d *softDevice) open(s Signed) (Offer, error) {
	var o Offer
	if err := Verify(d.daemon, OfferDomain, s); err != nil {
		return o, err
	}
	if err := json.Unmarshal(s.Payload, &o); err != nil {
		return o, err
	}
	if o.DeviceKey != d.fp {
		return o, ErrWrongRequest
	}
	return o, nil
}

func (d *softDevice) binding(t *testing.T, s Signed) Binding {
	t.Helper()
	o, err := d.open(s)
	if err != nil {
		t.Fatal(err)
	}
	return Binding{Version: 1, RequestID: o.View.RequestID, ViewHash: HashOffer(s.Payload), Decision: DecisionApprove,
		Scope: []string{refPW}, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, DeviceKey: d.fp}
}

func TestDecide(t *testing.T) {
	type env struct {
		b     *Broker
		d     *softDevice
		clock *time.Time
		bind  Binding
	}
	sign := func(t *testing.T, k *ecdsa.PrivateKey, domain string, v any) Signed {
		s, err := SignWith(k, domain, v)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	ok := func(t *testing.T, e env) (string, error) {
		return e.b.Decide("req-1", e.d.fp, sign(t, e.d.key, DecisionDomain, e.bind))
	}
	tests := []struct {
		name string
		run  func(*testing.T, env) (string, error)
		want string
		err  error
	}{
		{"valid approval", ok, DecisionApprove, nil},
		{"valid denial", func(t *testing.T, e env) (string, error) {
			e.bind.Decision, e.bind.Scope = DecisionDeny, nil
			return ok(t, e)
		}, DecisionDeny, nil},
		{"replay", func(t *testing.T, e env) (string, error) {
			s := sign(t, e.d.key, DecisionDomain, e.bind)
			if _, err := e.b.Decide("req-1", e.d.fp, s); err != nil {
				t.Fatal(err)
			}
			return e.b.Decide("req-1", e.d.fp, s)
		}, "", ErrNoOffer},
		{"replay with the second valid form of the signature (n-s)", func(t *testing.T, e env) (string, error) {
			s := sign(t, e.d.key, DecisionDomain, e.bind)
			if _, err := e.b.Decide("req-1", e.d.fp, s); err != nil {
				t.Fatal(err)
			}
			var rs struct{ R, S *big.Int }
			if _, err := asn1.Unmarshal(s.Signature, &rs); err != nil {
				t.Fatal(err)
			}
			rs.S = new(big.Int).Sub(elliptic.P256().Params().N, rs.S)
			s.Signature, _ = asn1.Marshal(rs)
			pub, _ := e.d.key.PublicKey.Bytes()
			if err := Verify(pub, DecisionDomain, s); err != nil {
				t.Fatalf("the second form does not verify: %v", err)
			}
			return e.b.Decide("req-1", e.d.fp, s)
		}, "", ErrNoOffer},
		{"second offer after a decision", func(t *testing.T, e env) (string, error) {
			s2, err := e.b.Offer("req-1", e.d.fp)
			if err != nil {
				t.Fatal(err)
			}
			*e.clock = e.clock.Add(2 * time.Second)
			if _, err := ok(t, e); err != nil {
				t.Fatal(err)
			}
			return e.b.Decide("req-1", e.d.fp, sign(t, e.d.key, DecisionDomain, e.d.binding(t, s2)))
		}, "", ErrDecided},
		{"changed view hash", func(t *testing.T, e env) (string, error) {
			e.bind.ViewHash = HashOffer([]byte("other facts"))
			return ok(t, e)
		}, "", ErrViewHash},
		{"decision for another request", func(t *testing.T, e env) (string, error) {
			return e.b.Decide("req-2", e.d.fp, sign(t, e.d.key, DecisionDomain, e.bind))
		}, "", ErrWrongRequest},
		{"binding renamed to another request", func(t *testing.T, e env) (string, error) {
			e.bind.RequestID = "req-2"
			return e.b.Decide("req-2", e.d.fp, sign(t, e.d.key, DecisionDomain, e.bind))
		}, "", ErrWrongRequest},
		{"denial changed to approval after signing", func(t *testing.T, e env) (string, error) {
			e.bind.Decision = DecisionDeny
			s := sign(t, e.d.key, DecisionDomain, e.bind)
			s.Payload = bytes.Replace(s.Payload, []byte(`"deny"`), []byte(`"approve"`), 1)
			return e.b.Decide("req-1", e.d.fp, s)
		}, "", ErrSignature},
		{"scope outside the request", func(t *testing.T, e env) (string, error) {
			e.bind.Scope = []string{refPW, "beispiel.app.k8s-dev/anderes-dev/password"}
			return ok(t, e)
		}, "", ErrScope},
		{"approval without a reference", func(t *testing.T, e env) (string, error) {
			e.bind.Scope = nil
			return ok(t, e)
		}, "", ErrScope},
		{"own expiry of the app", func(t *testing.T, e env) (string, error) {
			e.bind.ExpiresAt += 3600
			return ok(t, e)
		}, "", ErrExpired},
		{"after the deadline", func(t *testing.T, e env) (string, error) {
			*e.clock = t0.Add(121 * time.Second)
			return ok(t, e)
		}, "", ErrExpired},
		{"before 1.5 s", func(t *testing.T, e env) (string, error) {
			*e.clock = t0.Add(time.Second)
			return ok(t, e)
		}, "", ErrTooFast},
		{"unconfirmed device", func(t *testing.T, e env) (string, error) {
			x := newDevice(t, e.b, false)
			return e.b.Decide("req-1", x.fp, sign(t, x.key, DecisionDomain, e.bind))
		}, "", ErrUnknownDevice},
		{"second confirmed device uses the offer of the first", func(t *testing.T, e env) (string, error) {
			x := newDevice(t, e.b, true)
			e.bind.DeviceKey = x.fp
			return e.b.Decide("req-1", x.fp, sign(t, x.key, DecisionDomain, e.bind))
		}, "", ErrWrongRequest},
		{"signature of another key", func(t *testing.T, e env) (string, error) {
			x := newDevice(t, e.b, true)
			return e.b.Decide("req-1", e.d.fp, sign(t, x.key, DecisionDomain, e.bind))
		}, "", ErrSignature},
		{"signature of another domain", func(t *testing.T, e env) (string, error) {
			return e.b.Decide("req-1", e.d.fp, sign(t, e.d.key, OfferDomain, e.bind))
		}, "", ErrSignature},
		{"raw signature (64 bytes) instead of DER", func(t *testing.T, e env) (string, error) {
			s := sign(t, e.d.key, DecisionDomain, e.bind)
			var rs struct{ R, S *big.Int }
			_, _ = asn1.Unmarshal(s.Signature, &rs)
			s.Signature = append(rs.R.FillBytes(make([]byte, 32)), rs.S.FillBytes(make([]byte, 32))...)
			return e.b.Decide("req-1", e.d.fp, s)
		}, "", ErrSignature},
		{"unknown field", func(t *testing.T, e env) (string, error) {
			return e.b.Decide("req-1", e.d.fp, sign(t, e.d.key, DecisionDomain, map[string]any{"v": 1, "nonce": e.bind.Nonce, "extra": true}))
		}, "", ErrFormat},
		{"bad signature does not burn the offer", func(t *testing.T, e env) (string, error) {
			x := newDevice(t, e.b, true)
			if _, err := e.b.Decide("req-1", e.d.fp, sign(t, x.key, DecisionDomain, e.bind)); !errors.Is(err, ErrSignature) {
				t.Fatal(err)
			}
			return ok(t, e)
		}, DecisionApprove, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := t0
			b, err := NewBroker(func() time.Time { return clock })
			if err != nil {
				t.Fatal(err)
			}
			b.AddRequest(testView("req-1"))
			b.AddRequest(testView("req-2"))
			d := newDevice(t, b, true)
			s, err := b.Offer("req-1", d.fp)
			if err != nil {
				t.Fatal(err)
			}
			clock = clock.Add(2 * time.Second)
			got, err := tc.run(t, env{b, d, &clock, d.binding(t, s)})
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
			t.Logf("measured: %s -> %q, %v", tc.name, got, err)
		})
	}
}

func TestDeviceRefusesChangedOffer(t *testing.T) {
	b, _ := NewBroker(func() time.Time { return t0 })
	b.AddRequest(testView("req-1"))
	d, other := newDevice(t, b, true), newDevice(t, b, true)
	s, err := b.Offer("req-1", d.fp)
	if err != nil {
		t.Fatal(err)
	}
	changed := Signed{Payload: bytes.Replace(s.Payload, []byte("welt-a"), []byte("welt-b"), 1), Signature: s.Signature}
	if _, err := d.open(changed); !errors.Is(err, ErrSignature) {
		t.Fatalf("changed offer: %v", err)
	}
	if _, err := other.open(s); !errors.Is(err, ErrWrongRequest) {
		t.Fatalf("offer of another device: %v", err)
	}
	foreign, _ := NewBroker(func() time.Time { return t0 })
	foreign.AddRequest(testView("req-1"))
	foreign.ConfirmDevice(mustBytes(t, d.key))
	fs, err := foreign.Offer("req-1", d.fp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.open(fs); !errors.Is(err, ErrSignature) {
		t.Fatalf("offer of a foreign daemon: %v", err)
	}
	t.Logf("measured: offer %d bytes, signature %d bytes", len(s.Payload), len(s.Signature))
}

func mustBytes(t *testing.T, k *ecdsa.PrivateKey) []byte {
	t.Helper()
	p, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestCryptoKitSignature checks a signature that CryptoKit made with a
// software key (swift/softsign.swift).
func TestCryptoKitSignature(t *testing.T) {
	raw, err := os.ReadFile("testdata/cryptokit.json")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]string
	if err := json.Unmarshal(raw, &h); err != nil {
		t.Fatal(err)
	}
	unhex := func(name string) []byte {
		b, err := hex.DecodeString(h[name])
		if err != nil || len(b) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		return b
	}
	f := struct{ Public, Payload, Signature []byte }{unhex("public_x963_hex"), unhex("payload_hex"), unhex("signature_hex")}
	s := Signed{Payload: f.Payload, Signature: f.Signature}
	if err := Verify(f.Public, DecisionDomain, s); err != nil {
		t.Fatal(err)
	}
	var b Binding
	if err := json.Unmarshal(f.Payload, &b); err != nil {
		t.Fatal(err)
	}
	if b.DeviceKey != Fingerprint(f.Public) {
		t.Fatal("fingerprint differs between Swift and Go")
	}
	// Go and Swift write the same binding as different bytes. The daemon
	// therefore checks the bytes it received.
	again, _ := json.Marshal(b)
	if bytes.Equal(again, f.Payload) {
		t.Fatal("same bytes: the note in the report is wrong")
	}
	if err := Verify(f.Public, DecisionDomain, Signed{Payload: again, Signature: f.Signature}); !errors.Is(err, ErrSignature) {
		t.Fatalf("re-encoded payload: %v", err)
	}
	s.Payload = bytes.Replace(s.Payload, []byte("req-1"), []byte("req-2"), 1)
	if err := Verify(f.Public, DecisionDomain, s); !errors.Is(err, ErrSignature) {
		t.Fatalf("changed payload: %v", err)
	}
	bad := bytes.Clone(f.Public)
	bad[64] ^= 1
	if err := Verify(bad, DecisionDomain, s); !errors.Is(err, ErrUnknownDevice) {
		t.Fatalf("point off the curve: %v", err)
	}
	t.Logf("measured: public key %d bytes, signature %d bytes DER, payload of Swift: %s", len(f.Public), len(f.Signature), f.Payload)
}
