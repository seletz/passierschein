package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
)

// Errors of a decision. Only the two errors for the human of the device have
// an own code in the answer; each other one is a rejection.
var (
	// ErrDecided: another decision came first (D114).
	ErrDecided = errors.New("the request is decided already")
	// ErrExpired: the deadline of the request passed.
	ErrExpired = errors.New("the request expired")

	errNonce       = errors.New("the nonce is unknown or used")
	errBinding     = errors.New("the binding is not valid")
	errRequest     = errors.New("the binding names another request or device")
	errViewHash    = errors.New("the hash of the view is not the hash of the offer")
	errExpiry      = errors.New("the binding names another expiry")
	errTooEarly    = errors.New("the approval came before the minimum time")
	errScope       = errors.New("the scope is not valid for the request")
	errLifetime    = errors.New("the lifetime was not offered")
	errEnvironment = errors.New("a device does not approve this environment")
	errChallenge   = errors.New("the challenge is unknown, used or too old")
)

// Decided is the valid decision of a device.
type Decided struct {
	// Decision is the decision in the form of the UI on the Mac.
	Decision approval.Decision
	// Device holds the facts for the audit log (D119).
	Device audit.Device
}

// Ticket is a request that waits for the devices.
type Ticket struct {
	desk     *Desk
	req      approval.Request
	opened   time.Time
	deadline time.Time
	// decided gets the decision of a device. It has a buffer of one.
	decided chan Decided

	// won, state and offers are guarded by desk.mu. won is true if a device
	// decided.
	won    bool
	state  error // nil while the request waits, else ErrDecided or ErrExpired
	offers []openOffer
	// noticed holds the time of the notice for each fingerprint.
	noticed map[string]int64
	// ended closes when state gets its value.
	ended chan struct{}
}

// end ends the request for the devices. The caller holds desk.mu.
func (t *Ticket) end(reason error) {
	if t.state == nil {
		t.state = reason
		close(t.ended)
	}
}

// openOffer is an offer whose nonce is not used.
type openOffer struct {
	Offer
	hash   string
	issued time.Time
}

type challenge struct {
	device string
	value  string
	issued time.Time
}

// Open gives the request to the devices until the deadline. It returns nil
// if no device may approve the request. There is one waiting request at a
// time (D30): a new one replaces the one before.
func (d *Desk) Open(req approval.Request, deadline time.Time) *Ticket {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.devices) == 0 || !d.Allowed(req) {
		return nil
	}
	if d.ticket != nil {
		d.ticket.end(ErrExpired)
	}
	d.ticket = &Ticket{desk: d, req: req, opened: d.clock.Now(), deadline: deadline, decided: make(chan Decided, 1),
		noticed: map[string]int64{}, ended: make(chan struct{})}
	if d.notifier != nil {
		go d.notify(d.ticket)
	}
	return d.ticket
}

// Decided returns the channel that gets the decision of a device.
func (t *Ticket) Decided() <-chan Decided { return t.decided }

// Close takes the request away from the devices. It returns false if a
// device decided before: its decision is then in [Ticket.Decided] and counts.
// reason is [ErrDecided] or [ErrExpired]; a late device gets it as answer.
func (t *Ticket) Close(reason error) bool {
	t.desk.mu.Lock()
	defer t.desk.mu.Unlock()
	t.end(reason)
	return !t.won
}

// find returns the confirmed device of a node. The caller holds the lock.
func (d *Desk) find(nodeID string) (config.Device, bool) {
	i := slices.IndexFunc(d.devices, func(c config.Device) bool { return c.NodeID == nodeID })
	if i < 0 {
		return config.Device{}, false
	}
	return d.devices[i], true
}

// Challenge returns a fresh random value for a fetch (D123).
func (d *Desk) Challenge(nodeID string) (Challenge, error) {
	v, err := randomText()
	if err != nil {
		return Challenge{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	dev, ok := d.find(nodeID)
	if !ok {
		return Challenge{}, ErrRejected
	}
	fp := DeviceFingerprint(dev.Key, dev.PlainKey)
	d.challenges = addOpen(d.challenges, challenge{device: fp, value: v, issued: d.clock.Now()}, func(c challenge) bool { return c.device == fp })
	return Challenge{Challenge: v}, nil
}

// addOpen appends v. If the device has too many open values, its oldest one
// goes.
func addOpen[T any](list []T, v T, same func(T) bool) []T {
	n := 0
	for _, e := range list {
		if same(e) {
			n++
		}
	}
	if n >= maxOpen {
		i := slices.IndexFunc(list, same)
		list = slices.Delete(list, i, i+1)
	}
	return append(list, v)
}

// Pending returns the waiting request, signed for the device of the node. It
// needs a signature of the device over a fresh challenge: the node alone
// does not read a request (D123). It returns [ErrNothing] if no request
// waits.
func (d *Desk) Pending(nodeID string, s Signed) (Signed, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dev, ok := d.find(nodeID)
	if !ok {
		return Signed{}, ErrRejected
	}
	if err := Verify(dev.PlainKey, DomainFetch, s); err != nil {
		return Signed{}, err
	}
	var f Fetch
	if err := strictJSON(s.Payload, &f); err != nil {
		return Signed{}, err
	}
	fp, now := DeviceFingerprint(dev.Key, dev.PlainKey), d.clock.Now()
	i := slices.IndexFunc(d.challenges, func(c challenge) bool { return c.device == fp && c.value == f.Challenge })
	if i < 0 {
		return Signed{}, errChallenge
	}
	issued := d.challenges[i].issued
	d.challenges = slices.Delete(d.challenges, i, i+1)
	if f.Version != formatVersion || f.Device != fp || clock.Passed(now, issued.Add(challengeLifetime)) {
		return Signed{}, errChallenge
	}
	t := d.ticket
	if t == nil || t.state != nil || clock.Passed(now, t.deadline) {
		return Signed{}, ErrNothing
	}
	o := offerOf(t.req, t.deadline)
	o.Device, o.IssuedAt = fp, now.Unix()
	if o.IssuedAt >= o.ExpiresAt {
		// Both are whole seconds. In the second of the deadline there is no
		// new offer: issued_at is always before expires_at.
		return Signed{}, ErrNothing
	}
	var err error
	if o.Nonce, err = randomText(); err != nil {
		return Signed{}, err
	}
	out, err := Sign(d.key, DomainOffer, o)
	if err != nil {
		return Signed{}, err
	}
	t.offers = addOpen(t.offers, openOffer{Offer: o, hash: ViewHash(out.Payload), issued: now}, func(e openOffer) bool { return e.Device == fp })
	return out, nil
}

// Decide checks a signed decision for the request (D107). A rejected
// decision does not end the request.
func (d *Desk) Decide(nodeID, requestID string, s Signed) (Result, error) {
	dev, res, err := d.decide(nodeID, requestID, s)
	if err != nil {
		d.recordRejected(nodeID, dev, err)
	}
	return res, err
}

func (d *Desk) decide(nodeID, requestID string, s Signed) (config.Device, Result, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	// 1. The node belongs to a confirmed device.
	dev, ok := d.find(nodeID)
	if !ok {
		return dev, Result{}, ErrRejected
	}
	// 2. The signature fits the received bytes. The key decides what the
	// message can be: the key without biometry never approves (D123).
	kind := Approve
	if Verify(dev.Key, DomainApproval, s) != nil {
		kind = Deny
		if err := Verify(dev.PlainKey, DomainReject, s); err != nil {
			return dev, Result{}, err
		}
	}
	// 3. The nonce is used up from here on, also if a later check fails. A
	// device never uses up the nonce of another device.
	fp, now := DeviceFingerprint(dev.Key, dev.PlainKey), d.clock.Now()
	var loose struct {
		Nonce string `json:"nonce"`
	}
	if json.Unmarshal(s.Payload, &loose) != nil {
		return dev, Result{}, errBinding
	}
	t := d.ticket
	if t == nil {
		return dev, Result{}, errNonce
	}
	i := slices.IndexFunc(t.offers, func(o openOffer) bool { return o.Device == fp && o.Nonce == loose.Nonce })
	if i < 0 {
		return dev, Result{}, errNonce
	}
	o := t.offers[i]
	t.offers = slices.Delete(t.offers, i, i+1)
	// 4. Each field fits the state of the daemon.
	var b Binding
	if strictJSON(s.Payload, &b) != nil || b.Version != formatVersion || b.Decision != kind || b.Nonce != o.Nonce {
		return dev, Result{}, errBinding
	}
	if err := d.checkBinding(t, o, b, requestID, now); err != nil {
		return dev, Result{}, err
	}

	t.won = true
	t.end(ErrDecided)
	dec := approval.Decision{Version: approval.Version, Type: approval.TypeDecision, RequestID: t.req.RequestID,
		Outcome: approval.OutcomeDenied, ApprovedCredentialIDs: []string{}, ElapsedMS: now.Sub(t.opened).Milliseconds()}
	if kind == Approve {
		dec.Outcome, dec.ApprovedCredentialIDs, dec.TTLSeconds = approval.OutcomeApproved, slices.Clone(b.Scope), b.Lifetime
		dec.Auth = &approval.AuthResult{Policy: approval.PolicyDevice, OK: true}
	}
	t.decided <- Decided{Decision: dec, Device: audit.Device{DecidedVia: audit.DecidedDevice, Name: dev.Name, NodeID: dev.NodeID,
		KeyFingerprint: fp, Binding: string(s.Payload), Signature: slices.Clone(s.Signature), NoticeSentAt: t.noticed[fp]}}
	return dev, Result{Decision: kind, Credentials: len(b.Scope), Lifetime: b.Lifetime}, nil
}

// checkBinding compares the binding with the offer and the request. The
// clock of the daemon counts.
func (d *Desk) checkBinding(t *Ticket, o openOffer, b Binding, requestID string, now time.Time) error {
	switch {
	case b.RequestID != o.RequestID || requestID != o.RequestID || b.Device != o.Device:
		return errRequest
	case b.ViewHash != o.hash:
		return errViewHash
	case b.ExpiresAt != o.ExpiresAt:
		return errExpiry
	case t.state != nil:
		return t.state
	case clock.Passed(now, t.deadline):
		return ErrExpired
	}
	if b.Decision == Deny {
		// A rejection needs no minimum time (D106).
		if len(b.Scope) != 0 || b.Lifetime != 0 {
			return errBinding
		}
		return nil
	}
	switch {
	case now.Sub(o.issued) < MinDelay:
		return errTooEarly
	case !d.Allowed(t.req):
		return errEnvironment
	case !validScope(b.Scope, o.Facts):
		return errScope
	case !validLifetime(b.Lifetime, o.Facts):
		return errLifetime
	}
	return nil
}

// validScope reports whether the scope holds entries of the request only,
// each one time. A command needs each entry.
func validScope(scope []string, f OfferFacts) bool {
	seen := map[string]bool{}
	for _, id := range scope {
		if seen[id] || !slices.ContainsFunc(f.Credentials, func(c OfferCredential) bool { return c.ID == id }) {
			return false
		}
		seen[id] = true
	}
	if f.Command != nil {
		return len(scope) == len(f.Credentials)
	}
	return len(scope) > 0
}

func validLifetime(lifetime int64, f OfferFacts) bool {
	if len(f.Lifetimes) == 0 {
		return f.Command != nil && lifetime == 0
	}
	return slices.Contains(f.Lifetimes, lifetime)
}

// rejection counts equal rejected decisions of one node.
type rejection struct {
	count int
	since time.Time
}

// rejectionWindow is the time after which the count of equal rejections
// starts again.
const rejectionWindow = 10 * time.Minute

// recordRejected writes a rejected decision to the audit log (D119). Of many
// equal attempts of one node, it writes only the attempts 1, 10, 100 and so
// on: a device cannot fill the log (T81).
func (d *Desk) recordRejected(nodeID string, dev config.Device, reason error) {
	d.mu.Lock()
	key, now := nodeID+"\x00"+reason.Error(), d.clock.Now()
	r := d.rejections[key]
	if r.count == 0 || clock.Passed(now, r.since.Add(rejectionWindow)) {
		r = rejection{since: now}
	}
	r.count++
	d.rejections[key] = r
	d.mu.Unlock()
	if !powerOfTen(r.count) {
		return
	}
	facts := &audit.Device{Name: dev.Name, NodeID: nodeID}
	if dev.Name != "" {
		facts.KeyFingerprint = DeviceFingerprint(dev.Key, dev.PlainKey)
	}
	detail := reason.Error()
	if r.count > 1 {
		detail = fmt.Sprintf("%s (attempt %d)", detail, r.count)
	}
	if err := d.record(audit.Event{Type: audit.EventDecisionRejected, Device: facts, Result: audit.Result{Detail: detail}}); err != nil {
		d.log.Error("a rejected decision is not in the audit log", "node_id", nodeID)
	}
}

func powerOfTen(n int) bool {
	for n >= 10 && n%10 == 0 {
		n /= 10
	}
	return n == 1
}

// HasDevice reports whether the device with the fingerprint is in the list.
// The broker asks it before it creates a grant (D120).
func (d *Desk) HasDevice(fingerprint string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.ContainsFunc(d.devices, func(c config.Device) bool { return DeviceFingerprint(c.Key, c.PlainKey) == fingerprint })
}
