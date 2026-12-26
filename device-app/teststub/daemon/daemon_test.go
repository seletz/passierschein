package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// phone is a device in software. It speaks only over HTTP, as the app does.
type phone struct {
	t          *testing.T
	b          *Broker
	now        time.Time
	url        string
	key, plain *ecdsa.PrivateKey
	device     string // the fingerprint in the receipt
}

func public(t *testing.T, k *ecdsa.PrivateKey) []byte {
	t.Helper()
	p, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func newPhone(t *testing.T) *phone {
	t.Helper()
	p := &phone{t: t, now: time.Unix(1797069600, 0)}
	var err error
	if p.b, err = NewBroker(func() time.Time { return p.now }); err != nil {
		t.Fatal(err)
	}
	for _, k := range []**ecdsa.PrivateKey{&p.key, &p.plain} {
		if *k, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader); err != nil {
			t.Fatal(err)
		}
	}
	srv := httptest.NewServer(p.b.Handler(func(string) {}, func(Request, error) {}))
	t.Cleanup(srv.Close)
	p.url = srv.URL
	qr, err := p.b.OpenEnrolment(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := EnrolProof(qr.Code, public(t, p.key), public(t, p.plain))
	if err != nil {
		t.Fatal(err)
	}
	var s Signed
	p.post("/v1/enrol", EnrolRequest{Key: public(t, p.key), PlainKey: public(t, p.plain), Proof: proof}, "", &s)
	var receipt struct {
		Device string `json:"device"`
	}
	if err := json.Unmarshal(s.Payload, &receipt); err != nil {
		t.Fatal(err)
	}
	p.device = receipt.Device
	if err := p.b.ConfirmDevice(p.device); err != nil {
		t.Fatal(err)
	}
	p.b.AddRequest(Samples()["credentials"], 5*time.Minute)
	return p
}

// post sends a message. It expects the status 200, or the status and the code
// of refusal, for example "403 rejected".
func (p *phone) post(path string, body any, refusal string, out any) {
	p.t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		p.t.Fatal(err)
	}
	r, err := http.Post(p.url+path, "application/json", bytes.NewReader(b))
	if err != nil {
		p.t.Fatal(err)
	}
	defer r.Body.Close()
	got := ""
	if r.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(r.Body).Decode(&e)
		got = fmt.Sprintf("%d %s", r.StatusCode, e.Error)
	}
	if got != refusal {
		p.t.Fatalf("POST %s: refusal %q, want %q", path, got, refusal)
	}
	if out != nil && got == "" {
		if err := json.NewDecoder(r.Body).Decode(out); err != nil {
			p.t.Fatal(err)
		}
	}
}

func (p *phone) sign(k *ecdsa.PrivateKey, domain string, v any) Signed {
	p.t.Helper()
	s, err := SignWith(k, domain, v)
	if err != nil {
		p.t.Fatal(err)
	}
	return s
}

// fetch signs a fetch with a fresh challenge, but does not send it.
func (p *phone) fetch() Signed {
	p.t.Helper()
	var c struct {
		Challenge string `json:"challenge"`
	}
	p.post("/v1/challenge", struct{}{}, "", &c)
	return p.sign(p.plain, FetchDomain, map[string]any{"v": 1, "device": p.device, "challenge": c.Challenge})
}

func (p *phone) pending(s Signed, refusal string) Signed {
	p.t.Helper()
	var out Signed
	p.post("/v1/pending", s, refusal, &out)
	return out
}

func (p *phone) decide(k *ecdsa.PrivateKey, domain, decision string, offer Signed, refusal string) {
	p.t.Helper()
	var o Offer
	if err := json.Unmarshal(offer.Payload, &o); err != nil {
		p.t.Fatal(err)
	}
	d := Binding{Version: 1, RequestID: o.RequestID, ViewHash: HashOffer(offer.Payload), Decision: decision,
		Scope: []string{}, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, DeviceKey: p.device}
	if decision == DecisionApprove {
		d.Scope, d.Lifetime = []string{"c1"}, o.Facts.Lifetimes[0]
	}
	p.post("/v1/requests/"+o.RequestID+"/decision", p.sign(k, domain, d), refusal, nil)
}

// T75: the fingerprint of the device covers both keys (D123).
func TestTheFingerprintCoversBothKeys(t *testing.T) {
	p := newPhone(t)
	want := Fingerprint(append(public(t, p.key), public(t, p.plain)...))
	if p.device != want {
		t.Errorf("device = %s, want the fingerprint of both keys %s", p.device, want)
	}
}

// D123: a fetch needs a fresh random value of the daemon, valid one time.
func TestAFetchNeedsAFreshChallenge(t *testing.T) {
	p := newPhone(t)
	first := p.fetch()
	p.pending(first, "")
	p.pending(first, "403 rejected")

	p.pending(p.sign(p.plain, FetchDomain, map[string]any{"v": 1, "device": p.device, "challenge": "invented"}), "403 rejected")
	p.pending(p.sign(p.plain, FetchDomain, map[string]any{"device": p.device, "time": p.now.Unix()}), "400 invalid_request")

	old := p.fetch()
	p.now = p.now.Add(61 * time.Second)
	p.pending(old, "403 rejected")
	p.pending(p.fetch(), "")
}

// The daemon refuses a fetch with a wrong version or for another device as a
// wrong challenge, and the challenge is used.
func TestAFetchForAnotherDeviceIsRejected(t *testing.T) {
	for _, change := range []map[string]any{{"v": 2}, {"device": "other"}} {
		p := newPhone(t)
		var c struct {
			Challenge string `json:"challenge"`
		}
		p.post("/v1/challenge", struct{}{}, "", &c)
		f := map[string]any{"v": 1, "device": p.device, "challenge": c.Challenge}
		good := p.sign(p.plain, FetchDomain, f)
		maps.Copy(f, change)
		p.pending(p.sign(p.plain, FetchDomain, f), "403 rejected")
		p.pending(good, "403 rejected")
	}
}

// T83 (part of the daemon): a valid signature uses up the nonce, also if the
// binding is wrong. The key decides what a message can be: the key for
// approvals does not reject, and the other key does not approve (D123).
func TestAWrongBindingUsesUpTheNonce(t *testing.T) {
	for name, send := range map[string]func(p *phone, offer Signed){
		"unknown field": func(p *phone, offer Signed) {
			var o Offer
			if err := json.Unmarshal(offer.Payload, &o); err != nil {
				t.Fatal(err)
			}
			p.post("/v1/requests/"+o.RequestID+"/decision", p.sign(p.plain, RejectDomain, map[string]any{"nonce": o.Nonce, "note": 1}), "403 rejected", nil)
		},
		"approval with the plain key": func(p *phone, offer Signed) {
			p.now = p.now.Add(2 * time.Second)
			p.decide(p.plain, RejectDomain, DecisionApprove, offer, "403 rejected")
		},
		"rejection with the key for approvals": func(p *phone, offer Signed) {
			p.decide(p.key, DecisionDomain, DecisionReject, offer, "403 rejected")
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPhone(t)
			offer := p.pending(p.fetch(), "")
			send(p, offer)
			p.decide(p.plain, RejectDomain, DecisionReject, offer, "403 rejected")
		})
	}
}

// Without an offered lifetime only a command can be approved.
func TestOnlyACommandNeedsNoLifetime(t *testing.T) {
	credentials := Facts{Credentials: []Credential{{ID: "c1"}}}
	command := Facts{Credentials: []Credential{{ID: "c1"}}, Command: &Command{}}
	for _, tt := range []struct {
		facts Facts
		want  bool
	}{{credentials, false}, {command, true}} {
		if got := validLifetime(DecisionApprove, 0, tt.facts); got != tt.want {
			t.Errorf("validLifetime(command %v) = %v, want %v", tt.facts.Command != nil, got, tt.want)
		}
	}
}

// T79, step 1 and 4: a rejection counts at once, a fetch is no rejection.
func TestARejectionNeedsNoWait(t *testing.T) {
	p := newPhone(t)
	p.decide(p.plain, FetchDomain, DecisionReject, p.pending(p.fetch(), ""), "403 rejected")
	p.decide(p.plain, RejectDomain, DecisionReject, p.pending(p.fetch(), ""), "")
	if r, _ := p.b.Get("req-credentials"); r.Decision != DecisionReject {
		t.Errorf("decision = %q, want a rejection", r.Decision)
	}
}

// D106: an approval in the first 1.5 s does not count.
func TestAnApprovalNeedsTheWait(t *testing.T) {
	p := newPhone(t)
	p.decide(p.key, DecisionDomain, DecisionApprove, p.pending(p.fetch(), ""), "403 rejected")
	offer := p.pending(p.fetch(), "")
	p.now = p.now.Add(1500 * time.Millisecond)
	p.decide(p.key, DecisionDomain, DecisionApprove, offer, "")
}

// Only the last 16 nonces of a device stay valid.
func TestTheOldestNonceGoesFirst(t *testing.T) {
	p := newPhone(t)
	var offers []Signed
	for range 17 {
		offers = append(offers, p.pending(p.fetch(), ""))
	}
	p.decide(p.plain, RejectDomain, DecisionReject, offers[0], "403 rejected")
	p.decide(p.plain, RejectDomain, DecisionReject, offers[1], "")
}

// The end of a request has its own code. A device that is not confirmed and
// a message with an unknown field have one too.
func TestErrorCodes(t *testing.T) {
	p := newPhone(t)
	one, two := p.pending(p.fetch(), ""), p.pending(p.fetch(), "")
	p.decide(p.plain, RejectDomain, DecisionReject, one, "")
	p.decide(p.plain, RejectDomain, DecisionReject, two, "409 decided")

	p.b.AddRequest(Request{ID: "req-late", Facts: Samples()["credentials"].Facts}, time.Minute)
	late := p.pending(p.fetch(), "")
	p.now = p.now.Add(time.Minute)
	p.decide(p.plain, RejectDomain, DecisionReject, late, "409 expired")

	p.post("/v1/pending", map[string]any{"payload": "", "signature": "", "note": 1}, "400 invalid_request", nil)
	p.post("/v1/status", struct{}{}, "404 not_found", nil)

	b, err := NewBroker(time.Now)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(b.Handler(func(string) {}, func(Request, error) {}))
	defer srv.Close()
	p.url = srv.URL
	p.post("/v1/challenge", struct{}{}, "403 rejected", nil)
}

// A caller without the code gets one answer for everything, so it does not
// learn if a window is open (gap G82).
func TestEachRefusedEnrolmentLooksTheSame(t *testing.T) {
	p := newPhone(t) // It used the first window.
	good := func(code string) EnrolRequest {
		t.Helper()
		proof, err := EnrolProof(code, public(t, p.key), public(t, p.plain))
		if err != nil {
			t.Fatal(err)
		}
		return EnrolRequest{Key: public(t, p.key), PlainKey: public(t, p.plain), Proof: proof}
	}
	refused := func(when string) {
		t.Helper()
		for _, m := range []any{EnrolRequest{}, good("AAAQEAYEAUDAOCAJBIFQYDIOB4"), map[string]any{"note": 1}} {
			t.Log(when)
			p.post("/v1/enrol", m, "403 rejected", nil)
		}
	}
	refused("no window")
	qr, err := p.b.OpenEnrolment(p.url)
	if err != nil {
		t.Fatal(err)
	}
	refused("open window")
	// A message without the proof does not close the window; the right one
	// uses it up.
	p.post("/v1/enrol", good(qr.Code), "", nil)
	p.post("/v1/enrol", good(qr.Code), "403 rejected", nil)
}

// Only a rejection ends the connection.
func TestARejectionEndsTheConnection(t *testing.T) {
	p := newPhone(t)
	for _, c := range []struct {
		path, body string
		ends       bool
	}{
		{"/v1/challenge", "{}", false},
		{"/v1/enrol", "{}", true},
		{"/v1/pending", `{"payload":"","signature":""}`, true},
		{"/v1/pending", `{"note":1}`, false},
		{"/v1/status", "{}", false},
	} {
		resp, err := http.Post(p.url+c.path, "application/json", bytes.NewReader([]byte(c.body)))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.Close != c.ends {
			t.Errorf("%s %s: the connection ends = %v, want %v", c.path, c.body, resp.Close, c.ends)
		}
	}
}

// An offer always has a rest of time: issued_at is before expires_at. In the
// second of the deadline nothing waits, but a decision for an earlier fetch
// counts until the exact deadline.
func TestTheSecondOfTheDeadline(t *testing.T) {
	p := newPhone(t)
	p.decide(p.plain, RejectDomain, DecisionReject, p.pending(p.fetch(), ""), "")
	p.now = p.now.Add(500 * time.Millisecond)
	p.b.AddRequest(Request{ID: "req-edge", Facts: Samples()["credentials"].Facts}, 2*time.Second)
	early := p.pending(p.fetch(), "")
	late := p.pending(p.fetch(), "")
	p.now = p.now.Add(1500 * time.Millisecond) // 0.5 s before the deadline
	p.pending(p.fetch(), "204 ")
	p.decide(p.plain, RejectDomain, DecisionReject, early, "")

	p.b.AddRequest(Request{ID: "req-end", Facts: Samples()["credentials"].Facts}, time.Second)
	end := p.pending(p.fetch(), "")
	p.now = p.now.Add(time.Second)
	p.decide(p.plain, RejectDomain, DecisionReject, end, "409 expired")
	p.decide(p.plain, RejectDomain, DecisionReject, late, "409 decided")
}

// lifetimes and args are lists in each request, never null and never missing.
func TestEmptyListsAreInTheOffer(t *testing.T) {
	p := newPhone(t)
	p.decide(p.plain, RejectDomain, DecisionReject, p.pending(p.fetch(), ""), "")
	f := Samples()["command"].Facts
	f.Lifetimes, f.Command = nil, &Command{Program: "/usr/bin/env", Directory: "/", Binding: "command"}
	p.b.AddRequest(Request{ID: "req-once", Facts: f}, time.Minute)
	got := string(p.pending(p.fetch(), "").Payload)
	for _, want := range []string{`"lifetimes":[]`, `"args":[]`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
}

// After "rejected" the app asks for a challenge: the daemon gives one only to
// a confirmed device.
func TestAChallengeTellsIfTheDeviceIsKnown(t *testing.T) {
	p := newPhone(t)
	p.pending(p.sign(p.key, FetchDomain, map[string]any{"v": 1}), "403 rejected")
	p.post("/v1/challenge", struct{}{}, "", nil)
}
