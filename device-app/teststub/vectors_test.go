package main

import (
	"encoding/json"
	"flag"
	"os"
	"reflect"
	"testing"
	"time"

	stub "example.invalid/deviceapp/teststub/daemon"
)

var update = flag.Bool("update", false, "write new test vectors")

const vectorFile = "../UnitTests/vectors.json"

// vectors are messages that the daemon side made. The Swift tests of the app
// read them (WireTests). They hold public keys and an invented code only.
type vectors struct {
	DaemonPub         []byte  `json:"daemon_pub"`
	DaemonFingerprint string  `json:"daemon_fingerprint"`
	DevicePub         []byte  `json:"device_pub"`
	DevicePlainPub    []byte  `json:"device_plain_pub"`
	Device            string  `json:"device"`
	Code              string  `json:"code"`
	Proof             []byte  `json:"proof"`
	ReceiptSignature  []byte  `json:"receipt_signature"`
	Offers            []offer `json:"offers"`
}

type offer struct {
	Name     string      `json:"name"`
	Signed   stub.Signed `json:"signed"`
	ViewHash string      `json:"view_hash"`
}

// receipt builds the signed receipt again. The file has only its signature:
// the secret scan takes the public keys in the receipt for secrets.
func (v vectors) receipt(t *testing.T) stub.Signed {
	t.Helper()
	p, err := json.Marshal(stub.EnrolReceipt{Version: 1, DaemonKey: v.DaemonPub,
		Key: stub.Fingerprint(v.DevicePub), PlainKey: stub.Fingerprint(v.DevicePlainPub), DeviceKey: v.Device})
	if err != nil {
		t.Fatal(err)
	}
	return stub.Signed{Payload: p, Signature: v.ReceiptSignature}
}

// T83: the vectors of the Swift tests are valid for the daemon side.
func TestVectors(t *testing.T) {
	if *update {
		write(t)
	}
	p, err := os.ReadFile(vectorFile)
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(p, &v); err != nil {
		t.Fatal(err)
	}
	if got := stub.Fingerprint(v.DaemonPub); got != v.DaemonFingerprint {
		t.Errorf("fingerprint of the daemon = %s, want %s", got, v.DaemonFingerprint)
	}
	if got := stub.DeviceFingerprint(v.DevicePub, v.DevicePlainPub); got != v.Device {
		t.Errorf("fingerprint of the device = %s, want %s", got, v.Device)
	}
	proof, err := stub.EnrolProof(v.Code, v.DevicePub, v.DevicePlainPub)
	if err != nil || !reflect.DeepEqual(proof, v.Proof) {
		t.Errorf("proof of the code does not match (%v)", err)
	}
	if err := stub.Verify(v.DaemonPub, stub.EnrolDomain, v.receipt(t)); err != nil {
		t.Errorf("receipt: %v", err)
	}
	if len(v.Offers) != 3 {
		t.Fatalf("%d offers, want 3", len(v.Offers))
	}
	for _, o := range v.Offers {
		if err := stub.Verify(v.DaemonPub, stub.OfferDomain, o.Signed); err != nil {
			t.Errorf("%s: %v", o.Name, err)
		}
		if got := stub.HashOffer(o.Signed.Payload); got != o.ViewHash {
			t.Errorf("%s: hash = %s, want %s", o.Name, got, o.ViewHash)
		}
	}
}

func write(t *testing.T) {
	t.Helper()
	b, err := stub.NewBroker(func() time.Time { return time.Unix(1797069600, 0) })
	if err != nil {
		t.Fatal(err)
	}
	// The private keys of the device and of the daemon are not stored.
	key, plain := newDeviceKey(t), newDeviceKey(t)
	pub, plainPub := publicKey(t, key), publicKey(t, plain)
	payload, err := b.OpenEnrolment("http://127.0.0.1:8765")
	if err != nil {
		t.Fatal(err)
	}
	v := vectors{DaemonPub: b.PublicKey(), DaemonFingerprint: payload.Fingerprint, DevicePub: pub, DevicePlainPub: plainPub,
		Device: stub.DeviceFingerprint(pub, plainPub), Code: payload.Code}
	if v.Proof, err = stub.EnrolProof(v.Code, pub, plainPub); err != nil {
		t.Fatal(err)
	}
	receipt, err := b.Enrol(stub.EnrolRequest{Key: pub, PlainKey: plainPub, Proof: v.Proof})
	if err != nil {
		t.Fatal(err)
	}
	v.ReceiptSignature = receipt.Signature
	if err := b.ConfirmDevice(v.Device); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"credentials", "command", "deviation"} {
		r := stub.Samples()[name]
		if name == "command" {
			r = longCommand()
		}
		b.AddRequest(r, 2*time.Minute)
		c, err := b.Challenge(v.Device)
		if err != nil {
			t.Fatal(err)
		}
		fetch, err := stub.SignWith(plain, stub.FetchDomain, stub.Fetch{Version: 1, DeviceKey: v.Device, Challenge: c.Challenge})
		if err != nil {
			t.Fatal(err)
		}
		s, err := b.Pending(v.Device, fetch)
		if err != nil {
			t.Fatal(err)
		}
		v.Offers = append(v.Offers, offer{Name: name, Signed: s, ViewHash: stub.HashOffer(s.Payload)})
		deny(t, b, plain, r.ID, v.Device, s)
	}
	p, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vectorFile, append(p, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
