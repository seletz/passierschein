package device

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/asn1"
	"encoding/json"
	"errors"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/session"
)

// desk returns a harness with the confirmed devices.
func newDesk(t *testing.T, devices ...*softDevice) *harness {
	t.Helper()
	return newHarness(t, func(o *Options) {
		for i, d := range devices {
			o.Devices = append(o.Devices, d.entry("geraet-"+string(rune('a'+i))))
		}
	})
}

// request returns a request for two fields of one item of dev.
func request(id string) approval.Request {
	r := approval.Request{Version: approval.Version, Type: approval.TypeRequest, RequestID: id,
		Verified: session.Facts{SessionID: "s-1", Origin: session.OriginVM, Project: "beispielprojekt", World: "welt-a", NodeID: "nVM1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent"}},
		Claims:   session.Claims{SessionName: "beispiel", Agent: "coding-agent", Task: "Migration", Reason: "Test"},
		Grant:    approval.GrantProposal{TTLSeconds: 14400}}
	for _, f := range []string{"username", "password"} {
		r.Credentials = append(r.Credentials, approval.Credential{ID: f, Vault: "beispiel.app.k8s-dev", Title: "datenbank-dev", Field: f, Environment: config.EnvDev})
	}
	return r
}

func execRequest(id string) approval.Request {
	r := request(id)
	r.Exec = &approval.ExecCommand{Environment: config.EnvDev, Program: "/usr/bin/psql", Args: []string{"-h", "datenbank-dev"}, Cwd: "/srv/beispiel",
		Env:      []approval.ExecVariable{{Name: "PGUSER", CredentialID: "username"}, {Name: "PGPASSWORD", CredentialID: "password"}, {Name: "PGPASS2", CredentialID: "password"}},
		Approval: approval.ExecApproval{Kind: approval.ExecApprovalOnce, Binding: approval.BindingCommand}}
	r.Grant.TTLSeconds = 0
	return r
}

func (h *harness) open(r approval.Request) *Ticket {
	h.t.Helper()
	t := h.desk.Open(r, h.clk.Now().Add(approval.DefaultTimeout))
	if t == nil {
		h.t.Fatal("the devices do not get the request")
	}
	return t
}

// sign signs v for the domain.
func sign(t *testing.T, key *ecdsa.PrivateKey, domain string, v any) Signed {
	t.Helper()
	s, err := Sign(key, domain, v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// fetch signs a message for a fetch with a fresh challenge.
func (h *harness) fetch(d *softDevice) Signed {
	h.t.Helper()
	c, err := h.desk.Challenge(d.node.ID)
	if err != nil {
		h.t.Fatal(err)
	}
	return sign(h.t, d.plain, DomainFetch, Fetch{Version: 1, Device: DeviceFingerprint(d.pub, d.ppub), Challenge: c.Challenge})
}

// view fetches the request and returns a complete approval of it.
func (h *harness) view(d *softDevice) (Offer, Binding) {
	h.t.Helper()
	s, err := h.desk.Pending(d.node.ID, h.fetch(d))
	if err != nil {
		h.t.Fatal(err)
	}
	if err := Verify(h.desk.daemonKey, DomainOffer, s); err != nil {
		h.t.Fatal(err)
	}
	var o Offer
	if err := strictJSON(s.Payload, &o); err != nil {
		h.t.Fatal(err)
	}
	b := Binding{Version: 1, RequestID: o.RequestID, ViewHash: ViewHash(s.Payload), Decision: Approve, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, Device: o.Device}
	for _, c := range o.Facts.Credentials {
		b.Scope = append(b.Scope, c.ID)
	}
	if len(o.Facts.Lifetimes) > 0 {
		b.Lifetime = o.Facts.Lifetimes[0]
	}
	return o, b
}

// deny returns the rejection of the request of b.
func deny(b Binding) Binding {
	b.Decision, b.Scope, b.Lifetime = Deny, []string{}, 0
	return b
}

func (h *harness) approve(d *softDevice, b Binding) error {
	h.t.Helper()
	_, err := h.desk.Decide(d.node.ID, b.RequestID, sign(h.t, d.key, DomainApproval, b))
	return err
}

// waits checks that the request has no decision and still waits.
func (h *harness) waits(tk *Ticket) {
	h.t.Helper()
	select {
	case d := <-tk.Decided():
		h.t.Fatalf("the request has a decision: %+v", d)
	default:
	}
	h.desk.mu.Lock()
	defer h.desk.mu.Unlock()
	if tk.state != nil {
		h.t.Fatalf("the request does not wait: %v", tk.state)
	}
}

// T67 (steps 2 and 4), UC22: the decision has exactly the signed scope and
// lifetime, and the device gets exactly the facts of the request.
func TestDecideApproval(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	o, b := h.view(dev)
	want := OfferFacts{World: "welt-a", VMName: "vm-beispiel", NodeID: "nVM1CNTRL", Tags: []string{"tag:agent"}, Project: "beispielprojekt",
		Environment: config.EnvDev, SessionID: "s-1", Lifetimes: []int64{14400, 7200, 900, 300},
		Credentials: []OfferCredential{{ID: "username", Vault: "beispiel.app.k8s-dev", Title: "datenbank-dev", Field: "username", Environment: config.EnvDev},
			{ID: "password", Vault: "beispiel.app.k8s-dev", Title: "datenbank-dev", Field: "password", Environment: config.EnvDev}}}
	if !reflect.DeepEqual(o.Facts, want) || o.Claims != (OfferClaims{"beispiel", "coding-agent", "Migration", "Test"}) {
		t.Errorf("offer = %+v", o)
	}
	b.Scope, b.Lifetime = []string{"password"}, 900
	h.clk.Advance(MinDelay)
	s := sign(t, dev.key, DomainApproval, b)
	res, err := h.desk.Decide(dev.node.ID, "req-1", s)
	if err != nil || res != (Result{Decision: Approve, Credentials: 1, Lifetime: 900}) {
		t.Fatalf("Decide() = %+v, %v", res, err)
	}
	got := recv(t, tk.Decided())
	if d := got.Decision; d.Outcome != approval.OutcomeApproved || !slices.Equal(d.ApprovedCredentialIDs, []string{"password"}) || d.TTLSeconds != 900 || d.RequestID != "req-1" {
		t.Errorf("decision = %+v", d)
	}
	// T81 (step 4): the signature fits the stored binding.
	if a := got.Device; a.DecidedVia != audit.DecidedDevice || a.Name != "geraet-a" || a.KeyFingerprint != o.Device ||
		Verify(dev.pub, DomainApproval, Signed{Payload: []byte(a.Binding), Signature: a.Signature}) != nil {
		t.Errorf("facts for the audit log = %+v", a)
	}
	if tk.Close(ErrDecided) {
		t.Error("Close() takes a decided request away")
	}
}

// D65, D63: a command shows each variable, and its approval needs each entry
// and no lifetime.
func TestDecideCommand(t *testing.T) {
	dev := newDevice(t, deviceNode)
	for _, tt := range []struct {
		name   string
		change func(*Binding)
		want   error
	}{
		{"complete", func(*Binding) {}, nil},
		{"one entry is missing", func(b *Binding) { b.Scope = b.Scope[:1] }, errScope},
		{"with a lifetime", func(b *Binding) { b.Lifetime = 900 }, errLifetime},
	} {
		h := newDesk(t, dev)
		h.open(execRequest("req-1"))
		o, b := h.view(dev)
		if c := o.Facts.Command; c == nil || c.Program != "/usr/bin/psql" || len(c.Args) != 2 || c.Directory != "/srv/beispiel" || !slices.Equal(o.Facts.Credentials[1].Variables, []string{"PGPASSWORD", "PGPASS2"}) {
			t.Errorf("command = %+v, %+v", c, o.Facts.Credentials)
		}
		h.clk.Advance(MinDelay)
		tt.change(&b)
		if err := h.approve(dev, b); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}

// T67 (steps 5 and 7), T69 (steps 1 and 4), T70 (step 2), T72 (steps 1 and
// 3), T86 (step 4): each wrong binding is rejected, the nonce is used up, the
// request waits, and the audit log names the reason.
func TestDecideRejects(t *testing.T) {
	dev := newDevice(t, deviceNode)
	for _, tt := range []struct {
		name   string
		early  bool
		change func(*Binding)
		want   error
	}{
		{"lifetime not offered", false, func(b *Binding) { b.Lifetime = 3600 }, errLifetime},
		{"longer lifetime", false, func(b *Binding) { b.Lifetime = 86400 }, errLifetime},
		{"no lifetime", false, func(b *Binding) { b.Lifetime = 0 }, errLifetime},
		{"entry outside the request", false, func(b *Binding) { b.Scope = []string{"password", "fremd"} }, errScope},
		{"entry twice", false, func(b *Binding) { b.Scope = []string{"password", "password"} }, errScope},
		{"empty scope", false, func(b *Binding) { b.Scope = nil }, errScope},
		{"other hash", false, func(b *Binding) { b.ViewHash = ViewHash([]byte("x")) }, errViewHash},
		{"other request", false, func(b *Binding) { b.RequestID = "req-2" }, errRequest},
		{"other device", false, func(b *Binding) { b.Device = "00" }, errRequest},
		{"later expiry", false, func(b *Binding) { b.ExpiresAt += 60 }, errExpiry},
		{"other version", false, func(b *Binding) { b.Version = 2 }, errBinding},
		{"rejection with the key of the approval", false, func(b *Binding) { *b = deny(*b) }, errBinding},
		{"too early", true, func(*Binding) {}, errTooEarly},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newDesk(t, dev)
			tk := h.open(request("req-1"))
			_, good := h.view(dev)
			bad := good
			tt.change(&bad)
			delay := MinDelay
			if tt.early {
				delay = 1400 * time.Millisecond
			}
			h.clk.Advance(delay)
			if err := h.approve(dev, bad); !errors.Is(err, tt.want) {
				t.Errorf("Decide() = %v, want %v", err, tt.want)
			}
			h.waits(tk)
			if n := len(h.events); n != 1 || h.events[0].Type != audit.EventDecisionRejected || h.events[0].Result.Detail != tt.want.Error() {
				t.Errorf("events = %+v", h.events)
			}
			h.clk.Advance(MinDelay)
			if err := h.approve(dev, good); !errors.Is(err, errNonce) {
				t.Errorf("the same nonce again: %v", err)
			}
			h.waits(tk)
		})
	}
}

// T69 (step 4): an unknown field in the binding.
func TestDecideUnknownField(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	_, b := h.view(dev)
	h.clk.Advance(MinDelay)
	s := sign(t, dev.key, DomainApproval, struct {
		Binding
		Note string `json:"note"`
	}{b, "x"})
	if _, err := h.desk.Decide(dev.node.ID, "req-1", s); !errors.Is(err, errBinding) {
		t.Errorf("Decide() = %v", err)
	}
	h.waits(tk)
}

// highS returns the second valid form of an ECDSA signature.
func highS(t *testing.T, sig []byte) []byte {
	t.Helper()
	var v struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sig, &v); err != nil {
		t.Fatal(err)
	}
	v.S = new(big.Int).Sub(elliptic.P256().Params().N, v.S)
	out, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// T68: a decision is valid one time, also with the other form of the
// signature and for a new request with the same entries. An invalid
// signature does not use up the nonce.
func TestDecideReplay(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	_, b := h.view(dev)
	h.clk.Advance(MinDelay)
	s := sign(t, dev.key, DomainApproval, b)

	broken := Signed{Payload: s.Payload, Signature: slices.Clone(s.Signature)}
	broken.Signature[len(broken.Signature)-1] ^= 1
	if _, err := h.desk.Decide(dev.node.ID, "req-1", broken); !errors.Is(err, ErrSignature) {
		t.Errorf("invalid signature: %v", err)
	}
	h.waits(tk)
	if _, err := h.desk.Decide(dev.node.ID, "req-1", s); err != nil {
		t.Fatalf("valid decision after an invalid signature: %v", err)
	}
	recv(t, tk.Decided())

	second := Signed{Payload: s.Payload, Signature: highS(t, s.Signature)}
	if err := Verify(dev.pub, DomainApproval, second); err != nil {
		t.Fatal("the test has no second valid signature")
	}
	for name, again := range map[string]Signed{"same bytes": s, "second form": second} {
		if _, err := h.desk.Decide(dev.node.ID, "req-1", again); !errors.Is(err, errNonce) {
			t.Errorf("%s: %v", name, err)
		}
	}
	next := h.open(request("req-2"))
	h.view(dev)
	h.clk.Advance(MinDelay)
	for _, id := range []string{"req-1", "req-2"} {
		if _, err := h.desk.Decide(dev.node.ID, id, s); !errors.Is(err, errNonce) {
			t.Errorf("old decision for %s: %v", id, err)
		}
	}
	h.waits(next)
}

// T69 (steps 2 and 3), T67 (step 6): the signature covers the received
// bytes. A changed or newly encoded binding is not valid.
func TestDecideChangedBytes(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	_, b := h.view(dev)
	h.clk.Advance(MinDelay)

	no := sign(t, dev.plain, DomainReject, deny(b))
	no.Payload = []byte(strings.Replace(string(no.Payload), `"deny"`, `"approve"`, 1))
	yes := sign(t, dev.key, DomainApproval, b)
	longer := Signed{Payload: []byte(strings.Replace(string(yes.Payload), `"lifetime_seconds":14400`, `"lifetime_seconds":86400`, 1)), Signature: yes.Signature}
	var fields map[string]any
	if err := json.Unmarshal(yes.Payload, &fields); err != nil {
		t.Fatal(err)
	}
	sorted, err := json.Marshal(fields)
	if err != nil || string(sorted) == string(yes.Payload) || string(longer.Payload) == string(yes.Payload) {
		t.Fatal("the test changes nothing")
	}
	for name, s := range map[string]Signed{"deny to approve": no, "lifetime": longer, "new encoding": {Payload: sorted, Signature: yes.Signature}} {
		if _, err := h.desk.Decide(dev.node.ID, "req-1", s); !errors.Is(err, ErrSignature) {
			t.Errorf("%s: %v", name, err)
		}
		h.waits(tk)
	}
}

// T70: a decision for one request does not count for another one, whether
// the path or the binding names the other request.
func TestDecideOtherRequest(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	for _, tt := range []struct{ path, binding string }{{"req-2", "req-1"}, {"req-1", "req-2"}, {"req-2", "req-2"}} {
		_, b := h.view(dev)
		h.clk.Advance(MinDelay)
		b.RequestID = tt.binding
		if _, err := h.desk.Decide(dev.node.ID, tt.path, sign(t, dev.key, DomainApproval, b)); !errors.Is(err, errRequest) {
			t.Errorf("path %s, binding %s: %v", tt.path, tt.binding, err)
		}
		h.waits(tk)
	}
}

// T71 (steps 1, 5 and 6): only the device of the offer decides. The other
// device does not use up the nonce.
func TestDecideOtherDevice(t *testing.T) {
	a, b, stranger := newDevice(t, "nA"), newDevice(t, "nB"), newDevice(t, "nFremd1CNTRL")
	h := newDesk(t, a, b)
	tk := h.open(request("req-1"))
	_, bind := h.view(a)
	h.clk.Advance(MinDelay)
	if _, err := h.desk.Decide("nB", "req-1", sign(t, b.key, DomainApproval, bind)); !errors.Is(err, errNonce) {
		t.Errorf("device B with the nonce of A: %v", err)
	}
	if _, err := h.desk.Decide("nA", "req-1", sign(t, stranger.key, DomainApproval, bind)); !errors.Is(err, ErrSignature) {
		t.Errorf("unknown key: %v", err)
	}
	if _, err := h.desk.Decide(stranger.node.ID, "req-1", sign(t, a.key, DomainApproval, bind)); !errors.Is(err, ErrRejected) {
		t.Errorf("unknown node: %v", err)
	}
	if _, err := h.desk.Challenge(stranger.node.ID); !errors.Is(err, ErrRejected) {
		t.Errorf("challenge of an unknown node: %v", err)
	}
	h.waits(tk)
	if err := h.approve(a, bind); err != nil {
		t.Errorf("device A after it: %v", err)
	}
}

// T72 (steps 2 and 4), D113: the clock of the daemon ends the request.
func TestDecideAfterDeadline(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	h.open(request("req-1"))
	_, b := h.view(dev)
	h.clk.Advance(approval.DefaultTimeout + time.Second)
	if err := h.approve(dev, b); !errors.Is(err, ErrExpired) {
		t.Errorf("Decide() = %v", err)
	}
	if _, err := h.desk.Pending(dev.node.ID, h.fetch(dev)); !errors.Is(err, ErrNothing) {
		t.Errorf("Pending() = %v", err)
	}
}

// T72, D113: an offer is issued before it expires, also in whole seconds. In
// the last second the daemon has no offer, but a decision on an earlier one
// counts until the deadline.
func TestOfferBeforeItsExpiry(t *testing.T) {
	const ms = time.Millisecond
	for name, tt := range map[string]struct {
		start, left time.Duration // the fraction of the first second, the time to the deadline
		offered     bool
	}{
		"deadline at a full second, 1 s left":  {0, time.Second, true},
		"deadline at a full second, 1 ms left": {0, ms, true},
		"same second as the deadline":          {700 * ms, 600 * ms, false},
		"start of that second":                 {700 * ms, 700 * ms, false},
		"last moment of the second before":     {700 * ms, 701 * ms, true},
	} {
		t.Run(name, func(t *testing.T) {
			dev := newDevice(t, deviceNode)
			h := newDesk(t, dev)
			h.clk.Advance(tt.start)
			tk := h.open(request("req-1"))
			_, b := h.view(dev)
			h.clk.Advance(approval.DefaultTimeout - tt.left)
			s, err := h.desk.Pending(dev.node.ID, h.fetch(dev))
			if !tt.offered {
				if !errors.Is(err, ErrNothing) {
					t.Errorf("Pending() = %v, want no request", err)
				}
			} else {
				var o Offer
				if err != nil || strictJSON(s.Payload, &o) != nil || o.IssuedAt >= o.ExpiresAt {
					t.Errorf("Pending() = %v, issued_at %d, expires_at %d", err, o.IssuedAt, o.ExpiresAt)
				}
			}
			h.waits(tk)
			if err := h.approve(dev, b); err != nil {
				t.Errorf("a decision before the deadline: %v", err)
			}
		})
	}
}

// T79, UC23, D123: a rejection needs no biometry and no minimum time, but a
// signature for exactly this use.
func TestDecideDeny(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	tk := h.open(request("req-1"))
	fetched := h.fetch(dev)
	if _, err := h.desk.Pending(dev.node.ID, fetched); err != nil {
		t.Fatal(err)
	}
	_, b := h.view(dev)
	no := deny(b)
	payload := sign(t, dev.plain, DomainReject, no).Payload
	for name, s := range map[string]Signed{
		"no signature":           {Payload: payload},
		"signature of the fetch": {Payload: payload, Signature: fetched.Signature},
		"message of the fetch":   fetched,
	} {
		if _, err := h.desk.Decide(dev.node.ID, "req-1", s); !errors.Is(err, ErrSignature) {
			t.Errorf("%s: %v", name, err)
		}
		h.waits(tk)
	}
	// A rejection names no entry and no lifetime.
	for name, change := range map[string]func(*Binding){
		"scope":    func(b *Binding) { b.Scope = []string{"username"} },
		"lifetime": func(b *Binding) { b.Lifetime = 900 },
	} {
		_, b := h.view(dev)
		b = deny(b)
		change(&b)
		if _, err := h.desk.Decide(dev.node.ID, "req-1", sign(t, dev.plain, DomainReject, b)); !errors.Is(err, errBinding) {
			t.Errorf("rejection with a %s: %v", name, err)
		}
		h.waits(tk)
	}
	if _, err := h.desk.Decide(dev.node.ID, "req-1", sign(t, dev.plain, DomainReject, no)); err != nil {
		t.Fatal(err)
	}
	if d := recv(t, tk.Decided()).Decision; d.Outcome != approval.OutcomeDenied || len(d.ApprovedCredentialIDs) != 0 {
		t.Errorf("decision = %+v", d)
	}
	// T86 (step 4): the key without biometry never approves.
	h.open(request("req-2"))
	_, b = h.view(dev)
	h.clk.Advance(MinDelay)
	for _, domain := range []string{DomainReject, DomainApproval} {
		if _, err := h.desk.Decide(dev.node.ID, "req-2", sign(t, dev.plain, domain, b)); err == nil {
			t.Error("the key without biometry approves")
		}
	}
}

// T86 (steps 1 to 3), D123: the node alone reads no request, and a fetch is
// valid one time.
func TestPendingNeedsSignature(t *testing.T) {
	dev, other := newDevice(t, deviceNode), newDevice(t, "nB")
	h := newDesk(t, dev, other)
	h.open(request("req-1"))
	good := h.fetch(dev)
	if _, err := h.desk.Pending(dev.node.ID, good); err != nil {
		t.Fatal(err)
	}
	fp := DeviceFingerprint(dev.pub, dev.ppub)
	old := h.fetch(dev)
	h.clk.Advance(challengeLifetime)
	c, err := h.desk.Challenge("nB")
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]Signed{
		"replay":                      good,
		"old challenge":               old,
		"no signature":                {Payload: good.Payload},
		"invented challenge":          sign(t, dev.plain, DomainFetch, Fetch{Version: 1, Device: fp, Challenge: "x"}),
		"challenge of another device": sign(t, dev.plain, DomainFetch, Fetch{Version: 1, Device: fp, Challenge: c.Challenge}),
	} {
		out, err := h.desk.Pending(dev.node.ID, s)
		if err == nil || len(out.Payload) != 0 || strings.Contains(err.Error(), "datenbank") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Only the signature is wrong: the challenge is fresh and belongs to the
	// device. Without the check of the signature, each of them gets the request.
	for name, change := range map[string]func(f Fetch) Signed{
		"no signature": func(f Fetch) Signed { return Signed{Payload: sign(t, dev.plain, DomainFetch, f).Payload} },
		"no valid signature": func(f Fetch) Signed {
			return Signed{Payload: sign(t, dev.plain, DomainFetch, f).Payload, Signature: []byte{0x30}}
		},
		"other key":                    func(f Fetch) Signed { return sign(t, other.plain, DomainFetch, f) },
		"key of the approval":          func(f Fetch) Signed { return sign(t, dev.key, DomainFetch, f) },
		"signature for another domain": func(f Fetch) Signed { return sign(t, dev.plain, DomainReject, f) },
	} {
		c, err := h.desk.Challenge(dev.node.ID)
		if err != nil {
			t.Fatal(err)
		}
		out, err := h.desk.Pending(dev.node.ID, change(Fetch{Version: 1, Device: fp, Challenge: c.Challenge}))
		if !errors.Is(err, ErrSignature) || len(out.Payload) != 0 {
			t.Errorf("fresh challenge, %s: %v, want %v", name, err, ErrSignature)
		}
	}
}

// execIn returns a command for one entry of the environment, as the broker
// asks for it.
func execIn(id string, env config.Environment) approval.Request {
	r := execRequest(id)
	r.Exec.Environment = env
	for i := range r.Credentials {
		r.Credentials[i].Environment = env
	}
	if env != config.EnvProd {
		r.Exec.Approval = approval.ExecApproval{Kind: approval.ExecApprovalGrant, Binding: approval.BindingCommand, LifetimeChoicesSeconds: []int64{1800, 900}}
		r.Grant.TTLSeconds = 1800
	}
	return r
}

// T76 (steps 4, 6 and 8), D136, D115: a device gets a request of each
// environment, but no request that breaks a rule of its environment. The desk
// checks this itself, before the offer and at the decision.
func TestDeskKeepsRules(t *testing.T) {
	dev := newDevice(t, deviceNode)
	local := func(r approval.Request) approval.Request {
		r.Verified = session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
		return r
	}
	for name, tt := range map[string]struct {
		req  approval.Request
		edit func(*approval.Request)
		want bool
	}{
		"dev":                          {request("r"), nil, true},
		"command, dev":                 {execIn("r", config.EnvDev), nil, true},
		"command, test":                {execIn("r", config.EnvTest), nil, true},
		"command, prod":                {execIn("r", config.EnvProd), nil, true},
		"dev and prod":                 {execIn("r", config.EnvProd), func(r *approval.Request) { r.Credentials[0].Environment = config.EnvDev }, true},
		"local, test, binding program": {local(execIn("r", config.EnvTest)), func(r *approval.Request) { r.Exec.Approval.Binding = approval.BindingProgram }, true},

		"test without a command": {request("r"), func(r *approval.Request) { r.Credentials[1].Environment = config.EnvTest }, false},
		"prod without a command": {request("r"), func(r *approval.Request) { r.Credentials[0].Environment = config.EnvProd }, false},
		"prod with a lifetime": {execIn("r", config.EnvTest), func(r *approval.Request) {
			r.Exec.Environment, r.Credentials[0].Environment = config.EnvProd, config.EnvProd
		}, false},
		"prod named as test":          {execIn("r", config.EnvTest), func(r *approval.Request) { r.Credentials[0].Environment = config.EnvProd }, false},
		"prod, binding program":       {execIn("r", config.EnvProd), func(r *approval.Request) { r.Exec.Approval.Binding = approval.BindingProgram }, false},
		"VM, test, binding program":   {execIn("r", config.EnvTest), func(r *approval.Request) { r.Exec.Approval.Binding = approval.BindingProgram }, false},
		"an unknown environment":      {request("r"), func(r *approval.Request) { r.Credentials[0].Environment = "labor" }, false},
		"a request without any entry": {request("r"), func(r *approval.Request) { r.Credentials = nil }, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := newDesk(t, dev)
			if tt.edit != nil {
				tt.edit(&tt.req)
			}
			if got := h.desk.Allowed(tt.req); got != tt.want {
				t.Errorf("Allowed() = %v", got)
			}
			if got := h.desk.Open(tt.req, h.clk.Now().Add(time.Minute)) != nil; got != tt.want {
				t.Errorf("Open() gives a ticket: %v", got)
			}
			if _, err := h.desk.Pending(dev.node.ID, h.fetch(dev)); (err == nil) != tt.want || (err != nil && !errors.Is(err, ErrNothing)) {
				t.Errorf("Pending() = %v", err)
			}
		})
	}
	if h := newDesk(t); h.desk.Open(request("r"), h.clk.Now().Add(time.Minute)) != nil {
		t.Error("a request waits without a device")
	}
	// The second check is at the decision.
	h := newDesk(t, dev)
	tk := h.open(request("req-2"))
	_, b := h.view(dev)
	h.clk.Advance(MinDelay)
	tk.req.Credentials[0].Environment = config.EnvTest
	if err := h.approve(dev, b); !errors.Is(err, errRules) {
		t.Errorf("Decide() = %v", err)
	}
}

// D114: the offer names the environment of each entry, and the strictest one
// for the request. Without a device nothing is allowed (D113).
func TestOfferEnvironments(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newHarness(t, func(o *Options) {
		o.Devices = []config.Device{dev.entry("geraet-a")}
	})
	for want, envs := range map[config.Environment][2]config.Environment{
		config.EnvDev:  {config.EnvDev, config.EnvDev},
		config.EnvTest: {config.EnvTest, config.EnvDev},
		config.EnvProd: {config.EnvTest, config.EnvProd},
	} {
		r := execIn("req-"+string(want), want)
		r.Credentials[0].Environment, r.Credentials[1].Environment = envs[0], envs[1]
		h.open(r)
		o, _ := h.view(dev)
		if c := o.Facts.Credentials; o.Facts.Environment != want || c[0].Environment != envs[0] || c[1].Environment != envs[1] {
			t.Errorf("environments = %s, %+v; want %s, %v", o.Facts.Environment, c, want, envs)
		}
	}
	if !h.desk.Allowed(request("r")) || newDesk(t).desk.Allowed(request("r")) {
		t.Error("Allowed() does not look at the list of the devices")
	}
}

// D134, D114: the fields that an app can rely on. A local request with the
// fewest facts has them all; only the named optional fields are absent.
func TestOfferFields(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	local := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	mcp, exec := request("req-1"), execRequest("req-2")
	for _, r := range []*approval.Request{&mcp, &exec} {
		r.Verified, r.Claims = local, session.Claims{}
	}
	exec.Exec.Args = nil
	for name, tt := range map[string]struct {
		req        approval.Request
		facts      []string
		credential []string
	}{
		"without a command": {mcp, []string{"credentials", "environment", "lifetimes", "project", "session_id", "vm_name", "world"},
			[]string{"environment", "field", "id", "title", "vault"}},
		"with a command": {exec, []string{"command", "credentials", "environment", "lifetimes", "project", "session_id", "vm_name", "world"},
			[]string{"environment", "field", "id", "title", "variables", "vault"}},
	} {
		t.Run(name, func(t *testing.T) {
			h.open(tt.req)
			s, err := h.desk.Pending(dev.node.ID, h.fetch(dev))
			if err != nil {
				t.Fatal(err)
			}
			var o struct {
				Facts  map[string]any `json:"facts"`
				Claims map[string]any `json:"claims"`
			}
			if err := json.Unmarshal(s.Payload, &o); err != nil {
				t.Fatal(err)
			}
			equal := func(what string, m map[string]any, want []string) {
				t.Helper()
				if got := slices.Sorted(maps.Keys(m)); !slices.Equal(got, want) {
					t.Errorf("%s = %v, want %v", what, got, want)
				}
			}
			equal("facts", o.Facts, tt.facts)
			equal("claims", o.Claims, []string{"agent", "reason", "session_name", "task"})
			for _, f := range []string{"project", "environment", "session_id"} {
				if o.Facts[f] == "" {
					t.Errorf("%s is empty", f)
				}
			}
			if _, ok := o.Facts["lifetimes"].([]any); !ok {
				t.Errorf("lifetimes = %v, want a list", o.Facts["lifetimes"])
			}
			for _, c := range o.Facts["credentials"].([]any) {
				equal("credential", c.(map[string]any), tt.credential)
			}
			if c, ok := o.Facts["command"].(map[string]any); ok {
				equal("command", c, []string{"args", "binding", "directory", "program"})
				if _, ok := c["args"].([]any); !ok {
					t.Errorf("args = %v, want a list", c["args"])
				}
			}
		})
	}
}

// T78 (steps 2 and 4), D114: the first valid decision counts. A late device
// gets an own answer.
func TestDecideLate(t *testing.T) {
	a, b := newDevice(t, "nA"), newDevice(t, "nB")
	for name, first := range map[string]func(*harness, *Ticket, Binding){
		"device": func(h *harness, _ *Ticket, bind Binding) {
			if err := h.approve(a, bind); err != nil {
				h.t.Fatal(err)
			}
		},
		"mac": func(h *harness, tk *Ticket, _ Binding) {
			if !tk.Close(ErrDecided) {
				h.t.Fatal("Close() = false")
			}
		},
	} {
		h := newDesk(t, a, b)
		tk := h.open(request("req-1"))
		_, bindA := h.view(a)
		_, bindB := h.view(b)
		h.clk.Advance(MinDelay)
		first(h, tk, bindA)
		if _, err := h.desk.Decide("nB", "req-1", sign(t, b.plain, DomainReject, deny(bindB))); !errors.Is(err, ErrDecided) {
			t.Errorf("%s first: late decision: %v", name, err)
		}
		if _, err := h.desk.Pending("nB", h.fetch(b)); !errors.Is(err, ErrNothing) {
			t.Errorf("%s first: Pending() = %v", name, err)
		}
	}
}

// T80 (steps 2 to 4), D120: the open offer of a removed device is worthless.
func TestDecideRemovedDevice(t *testing.T) {
	a, b := newDevice(t, "nA"), newDevice(t, "nB")
	h := newDesk(t, a, b)
	tk := h.open(request("req-1"))
	_, bind := h.view(a)
	h.clk.Advance(MinDelay)
	if _, err := h.desk.Remove("geraet-a"); err != nil {
		t.Fatal(err)
	}
	if err := h.approve(a, bind); !errors.Is(err, ErrRejected) {
		t.Errorf("Decide() = %v", err)
	}
	if len(tk.offers) != 0 {
		t.Error("an offer of the removed device is left")
	}
	h.waits(tk)
}

// T81 (step 3), D119: many equal attempts do not fill the audit log.
func TestRejectionsAreCounted(t *testing.T) {
	dev, stranger := newDevice(t, deviceNode), newDevice(t, "x")
	h := newDesk(t, dev)
	h.open(request("req-1"))
	_, b := h.view(dev)
	s := sign(t, stranger.key, DomainApproval, b)
	for range 100 {
		_, _ = h.desk.Decide(dev.node.ID, "req-1", s)
	}
	if n := len(h.events); n != 3 || !strings.Contains(h.events[2].Result.Detail, "attempt 100") {
		t.Errorf("%d events: %+v", n, h.events)
	}
	h.clk.Advance(rejectionWindow)
	_, _ = h.desk.Decide(dev.node.ID, "req-1", s)
	if len(h.events) != 4 {
		t.Error("a later attempt is not in the log")
	}
}

// The number of open values of one device has a limit. The newest one stays
// valid.
func TestOpenValuesLimit(t *testing.T) {
	a, b := newDevice(t, "nA"), newDevice(t, "nB")
	h := newDesk(t, a, b)
	tk := h.open(request("req-1"))
	_, bindB := h.view(b)
	var last Binding
	for range 3 * maxOpen {
		_, last = h.view(a)
		if _, err := h.desk.Challenge("nA"); err != nil {
			t.Fatal(err)
		}
	}
	if len(tk.offers) != maxOpen+1 || len(h.desk.challenges) > maxOpen {
		t.Errorf("%d offers, %d challenges", len(tk.offers), len(h.desk.challenges))
	}
	if !slices.ContainsFunc(tk.offers, func(o openOffer) bool { return o.Nonce == bindB.Nonce }) {
		t.Error("device A removed the offer of device B")
	}
	h.clk.Advance(MinDelay)
	if err := h.approve(a, last); err != nil {
		t.Error(err)
	}
}

// D107, D136: the lifetime 0 is an approval of one command. Without a command
// it is never valid, also if the offer names no lifetime.
func TestValidLifetime(t *testing.T) {
	for _, tt := range []struct {
		name     string
		offered  []int64
		command  bool
		lifetime int64
		want     bool
	}{
		{"one command", nil, true, 0, true},
		{"one command with a lifetime", nil, true, 900, false},
		{"no command and no offer", nil, false, 0, false},
		{"offered", []int64{900, 3600}, true, 3600, true},
		{"not offered", []int64{900, 3600}, false, 1800, false},
		{"0 not offered", []int64{900}, true, 0, false},
	} {
		f := OfferFacts{Lifetimes: tt.offered}
		if tt.command {
			f.Command = &OfferCommand{Program: "/usr/bin/psql"}
		}
		if got := validLifetime(tt.lifetime, f); got != tt.want {
			t.Errorf("%s: validLifetime(%d) = %v", tt.name, tt.lifetime, got)
		}
	}
}
