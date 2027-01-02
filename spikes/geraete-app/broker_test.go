package geraeteapp

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var t0 = time.Unix(1797069600, 0)

const ttl = 2 * time.Minute

// softDevice stands for the app: pinned daemon key, software key in the
// format of the Secure Enclave.
type softDevice struct {
	key    *ecdsa.PrivateKey
	plain  *ecdsa.PrivateKey
	pub    []byte
	fp     string
	daemon []byte
}

func newDevice(t *testing.T) *softDevice {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	r, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &softDevice{key: k, plain: r, pub: pub, fp: Fingerprint(pub)}
}

func (d *softDevice) plainPub() []byte {
	p, _ := d.plain.PublicKey.Bytes()
	return p
}

// enrol runs the steps of the app against b. It returns the error of the
// daemon or of the check in the app.
func (d *softDevice) enrol(b *Broker, p EnrolPayload) error {
	proof, err := EnrolProof(p.Code, d.pub, d.plainPub())
	if err != nil {
		return err
	}
	s, err := b.Enrol(EnrolRequest{Name: "geraet-beispiel", Key: d.pub, PlainKey: d.plainPub(), Proof: proof})
	if err != nil {
		return err
	}
	var r EnrolReceipt
	if err := json.Unmarshal(s.Payload, &r); err != nil {
		return err
	}
	if Fingerprint(r.DaemonKey) != p.Fingerprint {
		return errors.New("the daemon has another key than the QR code")
	}
	if err := Verify(r.DaemonKey, EnrolDomain, s); err != nil {
		return err
	}
	if r.DeviceKey != d.fp || r.PlainKey != Fingerprint(d.plainPub()) {
		return errors.New("the daemon stored another key")
	}
	d.daemon = r.DaemonKey
	return nil
}

// enrolled returns a device that the owner confirmed at the Mac.
func enrolled(t *testing.T, b *Broker) *softDevice {
	t.Helper()
	d := newDevice(t)
	p, err := b.OpenEnrolment("http://127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.enrol(b, p); err != nil {
		t.Fatal(err)
	}
	if err := b.ConfirmDevice(d.fp); err != nil {
		t.Fatal(err)
	}
	return d
}

// fetch asks for the pending request with the plain key.
func (d *softDevice) fetch(b *Broker) (Signed, error) {
	s, err := SignWith(d.plain, FetchDomain, Fetch{DeviceKey: d.fp, Time: b.now().Unix()})
	if err != nil {
		return Signed{}, err
	}
	return b.Pending(d.fp, s)
}

// open checks the signature of the daemon before it returns anything.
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
	return Binding{Version: 1, RequestID: o.RequestID, ViewHash: HashOffer(s.Payload), Decision: DecisionApprove,
		Scope: []string{"c1"}, Lifetime: 900, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, DeviceKey: d.fp}
}

func sign(t *testing.T, d *softDevice, domain string, v any) Signed {
	t.Helper()
	s, err := SignWith(d.key, domain, v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEnrol(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, *Broker, *time.Time, EnrolPayload) error
		want error
	}{
		{"valid", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			return newDevice(t).enrol(b, p)
		}, nil},
		{"code used twice", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			if err := newDevice(t).enrol(b, p); err != nil {
				t.Fatal(err)
			}
			return newDevice(t).enrol(b, p)
		}, ErrNoWindow},
		{"code after five minutes", func(t *testing.T, b *Broker, c *time.Time, p EnrolPayload) error {
			*c = c.Add(enrolTTL)
			return newDevice(t).enrol(b, p)
		}, ErrNoWindow},
		{"wrong code", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			p.Code = strings.Repeat("A", len(p.Code))
			return newDevice(t).enrol(b, p)
		}, ErrProof},
		{"a peer in the middle puts its own key", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			victim, thief := newDevice(t), newDevice(t)
			proof, err := EnrolProof(p.Code, victim.pub, victim.plainPub())
			if err != nil {
				t.Fatal(err)
			}
			_, err = b.Enrol(EnrolRequest{Key: thief.pub, PlainKey: victim.plainPub(), Proof: proof})
			return err
		}, ErrProof},
		{"five wrong codes close the window", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			bad := p
			bad.Code = strings.Repeat("A", len(p.Code))
			for range enrolAttempts {
				if err := newDevice(t).enrol(b, bad); !errors.Is(err, ErrProof) {
					t.Fatal(err)
				}
			}
			return newDevice(t).enrol(b, p)
		}, ErrNoWindow},
		{"key that is not on the curve", func(t *testing.T, b *Broker, _ *time.Time, p EnrolPayload) error {
			d := newDevice(t)
			d.pub = bytes.Clone(d.pub)
			d.pub[64] ^= 1
			return d.enrol(b, p)
		}, ErrDeviceKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := t0
			b, err := NewBroker(func() time.Time { return clock })
			if err != nil {
				t.Fatal(err)
			}
			p, err := b.OpenEnrolment("http://127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.run(t, b, &clock, p); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDeviceRefusesForeignDaemon(t *testing.T) {
	now := func() time.Time { return t0 }
	b, _ := NewBroker(now)
	foreign, _ := NewBroker(now)
	p, _ := b.OpenEnrolment("http://127.0.0.1:0")
	fp, _ := foreign.OpenEnrolment("http://127.0.0.1:0")
	// Even a foreign daemon that knows the code has another key.
	fp.Fingerprint = p.Fingerprint
	if err := newDevice(t).enrol(foreign, fp); err == nil {
		t.Fatal("the device accepted a foreign daemon")
	}

	d := enrolled(t, b)
	b.AddRequest(Samples()["credentials"], ttl)
	s, err := d.fetch(b)
	if err != nil {
		t.Fatal(err)
	}
	changed := Signed{Payload: bytes.Replace(s.Payload, []byte("welt-a"), []byte("welt-b"), 1), Signature: s.Signature}
	if _, err := d.open(changed); !errors.Is(err, ErrSignature) {
		t.Fatalf("changed offer: %v", err)
	}
	other := enrolled(t, b)
	if _, err := other.open(s); !errors.Is(err, ErrWrongRequest) {
		t.Fatalf("offer of another device: %v", err)
	}
}

func TestDecide(t *testing.T) {
	type env struct {
		b     *Broker
		d     *softDevice
		clock *time.Time
		bind  Binding
	}
	ok := func(t *testing.T, e env) (Request, error) {
		return e.b.Decide(e.bind.RequestID, e.d.fp, sign(t, e.d, DecisionDomain, e.bind))
	}
	tests := []struct {
		name   string
		sample string // default credentials
		run    func(*testing.T, env) (Request, error)
		want   string
		err    error
	}{
		{"valid approval", "", ok, DecisionApprove, nil},
		{"valid rejection", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Decision, e.bind.Scope, e.bind.Lifetime = DecisionReject, nil, 0
			return ok(t, e)
		}, DecisionReject, nil},
		{"rejection with the key without biometry", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Decision, e.bind.Scope, e.bind.Lifetime = DecisionReject, nil, 0
			s, err := SignWith(e.d.plain, RejectDomain, e.bind)
			if err != nil {
				t.Fatal(err)
			}
			return e.b.Decide(e.bind.RequestID, e.d.fp, s)
		}, DecisionReject, nil},
		{"approval with the key without biometry", "", func(t *testing.T, e env) (Request, error) {
			s, err := SignWith(e.d.plain, RejectDomain, e.bind)
			if err != nil {
				t.Fatal(err)
			}
			return e.b.Decide(e.bind.RequestID, e.d.fp, s)
		}, "", ErrRejectOnly},
		{"replay", "", func(t *testing.T, e env) (Request, error) {
			s := sign(t, e.d, DecisionDomain, e.bind)
			if _, err := e.b.Decide(e.bind.RequestID, e.d.fp, s); err != nil {
				t.Fatal(err)
			}
			return e.b.Decide(e.bind.RequestID, e.d.fp, s)
		}, "", ErrNoOffer},
		{"second signature over the same binding", "", func(t *testing.T, e env) (Request, error) {
			if _, err := ok(t, e); err != nil {
				t.Fatal(err)
			}
			return ok(t, e)
		}, "", ErrNoOffer},
		{"changed hash of the shown facts", "", func(t *testing.T, e env) (Request, error) {
			e.bind.ViewHash = HashOffer([]byte("other facts"))
			return ok(t, e)
		}, "", ErrViewHash},
		{"decision sent for another request", "", func(t *testing.T, e env) (Request, error) {
			return e.b.Decide("req-command", e.d.fp, sign(t, e.d, DecisionDomain, e.bind))
		}, "", ErrWrongRequest},
		{"binding names another request", "", func(t *testing.T, e env) (Request, error) {
			e.bind.RequestID = "req-command"
			return ok(t, e)
		}, "", ErrWrongRequest},
		{"foreign device, not enrolled", "", func(t *testing.T, e env) (Request, error) {
			e.d = newDevice(t)
			return ok(t, e)
		}, "", ErrUnknownDevice},
		{"foreign device signs for the enrolled device", "", func(t *testing.T, e env) (Request, error) {
			return e.b.Decide(e.bind.RequestID, e.d.fp, sign(t, newDevice(t), DecisionDomain, e.bind))
		}, "", ErrSignature},
		{"second enrolled device uses the offer of the first", "", func(t *testing.T, e env) (Request, error) {
			e.d = enrolled(t, e.b)
			e.bind.DeviceKey = e.d.fp
			return ok(t, e)
		}, "", ErrWrongRequest},
		{"expired request", "", func(t *testing.T, e env) (Request, error) {
			*e.clock = t0.Add(ttl)
			return ok(t, e)
		}, "", ErrExpired},
		{"expiry changed by the app", "", func(t *testing.T, e env) (Request, error) {
			e.bind.ExpiresAt += 3600
			return ok(t, e)
		}, "", ErrExpired},
		{"before 1.5 s", "", func(t *testing.T, e env) (Request, error) {
			*e.clock = t0.Add(time.Second)
			return ok(t, e)
		}, "", ErrTooFast},
		{"reject changed to approve after the signature", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Decision = DecisionReject
			s := sign(t, e.d, DecisionDomain, e.bind)
			s.Payload = bytes.Replace(s.Payload, []byte(`"deny"`), []byte(`"approve"`), 1)
			return e.b.Decide(e.bind.RequestID, e.d.fp, s)
		}, "", ErrSignature},
		{"signature of another domain", "", func(t *testing.T, e env) (Request, error) {
			return e.b.Decide(e.bind.RequestID, e.d.fp, sign(t, e.d, OfferDomain, e.bind))
		}, "", ErrSignature},
		{"credential outside the request", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Scope = []string{"c1", "c9"}
			return ok(t, e)
		}, "", ErrScope},
		{"approval without a credential", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Scope = nil
			return ok(t, e)
		}, "", ErrScope},
		{"lifetime that the daemon did not offer", "", func(t *testing.T, e env) (Request, error) {
			e.bind.Lifetime = 86400
			return ok(t, e)
		}, "", ErrLifetime},
		{"valid approval of a command", "command", ok, DecisionApprove, nil},
		{"unknown field", "", func(t *testing.T, e env) (Request, error) {
			return e.b.Decide(e.bind.RequestID, e.d.fp, sign(t, e.d, DecisionDomain,
				map[string]any{"v": 1, "nonce": e.bind.Nonce, "extra": true}))
		}, "", ErrFormat},
		{"a bad signature does not burn the offer", "", func(t *testing.T, e env) (Request, error) {
			if _, err := e.b.Decide(e.bind.RequestID, e.d.fp, sign(t, newDevice(t), DecisionDomain, e.bind)); !errors.Is(err, ErrSignature) {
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
			samples := Samples()
			if tc.sample == "" {
				tc.sample = "credentials"
			}
			b.AddRequest(samples[tc.sample], ttl)
			if tc.sample != "command" {
				b.AddRequest(samples["command"], ttl)
			}
			d := enrolled(t, b)
			s, err := d.fetch(b)
			if err != nil {
				t.Fatal(err)
			}
			clock = clock.Add(2 * time.Second)
			got, err := tc.run(t, env{b, d, &clock, d.binding(t, s)})
			if got.Decision != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %q, %v; want %q, %v", got.Decision, err, tc.want, tc.err)
			}
		})
	}
}

func TestPending(t *testing.T) {
	clock := t0
	b, _ := NewBroker(func() time.Time { return clock })
	d := newDevice(t)
	p, _ := b.OpenEnrolment("http://127.0.0.1:0")
	if err := d.enrol(b, p); err != nil {
		t.Fatal(err)
	}
	b.AddRequest(Samples()["credentials"], ttl)
	if _, err := d.fetch(b); !errors.Is(err, ErrUnknownDevice) {
		t.Fatalf("device that the owner did not confirm: %v", err)
	}
	if err := b.ConfirmDevice(d.fp); err != nil {
		t.Fatal(err)
	}
	if _, err := d.fetch(b); err != nil {
		t.Fatal(err)
	}
	thief := newDevice(t)
	thief.fp = d.fp // knows the fingerprint, not the key
	if _, err := thief.fetch(b); !errors.Is(err, ErrSignature) {
		t.Fatalf("fetch without the key of the device: %v", err)
	}
	old, err := SignWith(d.plain, FetchDomain, Fetch{DeviceKey: d.fp, Time: t0.Add(-2 * fetchAge).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Pending(d.fp, old); !errors.Is(err, ErrFetchAge) {
		t.Fatalf("old fetch: %v", err)
	}
	clock = t0.Add(ttl)
	if _, err := d.fetch(b); !errors.Is(err, ErrNothing) {
		t.Fatalf("expired request: %v", err)
	}
}

// TestHTTP runs the calls of the app over HTTP.
func TestHTTP(t *testing.T) {
	clock := t0
	b, _ := NewBroker(func() time.Time { return clock })
	srv := httptest.NewServer(b.Handler(func(string, string) {}, func(Request, error) {}))
	defer srv.Close()
	d := enrolled(t, b)
	get := func(x *softDevice) (*http.Response, error) {
		s, err := SignWith(x.plain, FetchDomain, Fetch{DeviceKey: x.fp, Time: clock.Unix()})
		if err != nil {
			return nil, err
		}
		body, _ := json.Marshal(s)
		return http.Post(srv.URL+"/v1/devices/"+x.fp+"/pending", "application/json", bytes.NewReader(body))
	}

	res, err := get(d)
	if err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("no request: %v, %v", res.Status, err)
	}
	b.AddRequest(Samples()["command"], ttl)
	res, err = get(newDevice(t))
	if err != nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign device: %v, %v", res.Status, err)
	}
	res, err = get(d)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("pending: %v, %v", res.Status, err)
	}
	var s Signed
	if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(2 * time.Second)
	body, _ := json.Marshal(sign(t, d, DecisionDomain, d.binding(t, s)))
	for _, want := range []int{http.StatusOK, http.StatusConflict} { // the second is a replay
		res, err = http.Post(srv.URL+"/v1/devices/"+d.fp+"/requests/req-command/decision", "application/json", bytes.NewReader(body))
		if err != nil || res.StatusCode != want {
			t.Fatalf("decision: %v, %v; want %d", res.Status, err, want)
		}
	}
}
