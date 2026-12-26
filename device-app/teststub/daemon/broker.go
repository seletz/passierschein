package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
	"time"
)

// Decision values.
const (
	DecisionApprove = "approve"
	DecisionReject  = "deny" // the value of report 80
)

// Credential is one entry of the request. It never holds a value.
type Credential struct {
	ID          string `json:"id"`
	Account     string `json:"account,omitempty"`
	Vault       string `json:"vault"`
	Title       string `json:"title"`
	Field       string `json:"field"`
	Environment string `json:"environment"`
	// Variables get the value. Only a command has them.
	Variables []string `json:"variables,omitempty"`
	// Deviation is new_item, new_vault or empty.
	Deviation string `json:"deviation,omitempty"`
}

// Command is the command of a run_with_credentials request (D65).
type Command struct {
	Program   string   `json:"program"`
	Args      []string `json:"args"`
	Directory string   `json:"directory"`
	Binding   string   `json:"binding"` // none, program or command (D63)
}

// Grant is the grant that the session already has.
type Grant struct {
	ItemCount int      `json:"item_count"`
	Vaults    []string `json:"vaults"`
	ExpiresAt int64    `json:"expires_at"`
}

// Facts are the facts that the daemon checked itself (D4).
type Facts struct {
	World       string       `json:"world"`
	VMName      string       `json:"vm_name"` // empty: a local process
	NodeID      string       `json:"node_id,omitempty"`
	Tags        []string     `json:"tags,omitempty"`
	Process     string       `json:"process,omitempty"`
	Cwd         string       `json:"cwd,omitempty"`
	Project     string       `json:"project"`
	Environment string       `json:"environment"`
	SessionID   string       `json:"session_id"`
	Credentials []Credential `json:"credentials"`
	Command     *Command     `json:"command,omitempty"`
	// Lifetimes are the permitted lifetimes in seconds, longest first (D63).
	// Empty means: one delivery, no grant.
	Lifetimes     []int64 `json:"lifetimes"`
	ExistingGrant *Grant  `json:"existing_grant,omitempty"`
}

// Claims are the statements of the agent. They do not change the facts.
type Claims struct {
	SessionName string `json:"session_name"`
	Agent       string `json:"agent"`
	Task        string `json:"task"`
	Reason      string `json:"reason"`
}

// Offer is the message that the daemon signs for one device. The app shows
// facts and claims only after it checked the signature of the daemon.
type Offer struct {
	Version   int    `json:"v"`
	DeviceKey string `json:"device"`
	RequestID string `json:"request_id"`
	Facts     Facts  `json:"facts"`
	Claims    Claims `json:"claims"`
	IssuedAt  int64  `json:"issued_at"`
	ExpiresAt int64  `json:"expires_at"`
	Nonce     string `json:"nonce"`
}

// Binding is what the device signs. The fields are those of report 81.
// Lifetime is new: the human can select a shorter lifetime (D63), and
// without the field the daemon would have to trust an unsigned value.
type Binding struct {
	Version   int      `json:"v"`
	RequestID string   `json:"request_id"`
	ViewHash  string   `json:"view_hash"`
	Decision  string   `json:"decision"`
	Scope     []string `json:"scope"` // IDs of the selected credentials
	Lifetime  int64    `json:"lifetime_seconds"`
	ExpiresAt int64    `json:"expires_at"`
	Nonce     string   `json:"nonce"`
	DeviceKey string   `json:"device"`
}

// Errors of the approval path. None of them ends the request; only the
// deadline does (D30, D35).
var (
	ErrUnknownDevice = errors.New("unknown or unconfirmed device key")
	ErrSignature     = errors.New("signature does not verify")
	ErrFormat        = errors.New("message does not have the format")
	ErrBinding       = errors.New("payload is not a valid binding")
	ErrNoOffer       = errors.New("no open offer for this nonce")
	ErrWrongRequest  = errors.New("binding names another request or device")
	ErrViewHash      = errors.New("view hash does not match the offer")
	ErrExpired       = errors.New("offer expired")
	ErrTooFast       = errors.New("decision before the minimum delay")
	ErrScope         = errors.New("scope is not a valid subset of the request")
	ErrLifetime      = errors.New("lifetime is not one of the offered values")
	ErrChallenge     = errors.New("challenge is unknown, used or too old")
	ErrDecided       = errors.New("request already decided")
	ErrUnknown       = errors.New("unknown request")
	ErrNothing       = errors.New("no pending request")
)

// Request is one request of an agent with its result.
type Request struct {
	ID       string
	Facts    Facts
	Claims   Claims
	Created  time.Time
	Deadline time.Time
	Fetched  time.Time // first offer to a device
	Decided  time.Time
	Decision string
	Scope    []string
	Lifetime int64
}

type offer struct {
	Offer
	hash   string
	issued time.Time
}

// Broker is the approval part of the stub.
type Broker struct {
	// MinDelay is the time from a fetch to the first valid approval. A
	// rejection needs no wait.
	MinDelay time.Duration

	mu       sync.Mutex
	now      func() time.Time
	key      *ecdsa.PrivateKey
	devices  map[string]*device // by fingerprint
	window   *window            // the open enrolment, or nil
	requests []*Request
	offers   []offer // the open ones, oldest first
	// challenges are the open random values. Each is valid one time.
	challenges map[string]challenge
}

// NewBroker creates a broker with a fresh signing key of the daemon.
func NewBroker(now func() time.Time) (*Broker, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Broker{MinDelay: 1500 * time.Millisecond, now: now, key: k,
		devices: map[string]*device{}, challenges: map[string]challenge{}}, nil
}

// PublicKey returns the key that the device pins at enrolment.
func (b *Broker) PublicKey() []byte {
	p, _ := b.key.PublicKey.Bytes()
	return p
}

// AddRequest stores a request of an agent. It is open for ttl.
func (b *Broker) AddRequest(r Request, ttl time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r.Created = b.now()
	r.Deadline = r.Created.Add(ttl)
	b.requests = append(b.requests, &r)
}

// Get returns a copy of a request for the log and the tests.
func (b *Broker) Get(id string) (Request, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if r := b.find(id); r != nil {
		return *r, true
	}
	return Request{}, false
}

func (b *Broker) find(id string) *Request {
	for _, r := range b.requests {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// maxOffers is the number of nonces that stay valid. The broker has at most
// one device.
const maxOffers = 16

// challengeAge is the time in which a challenge is valid.
const challengeAge = time.Minute

type challenge struct {
	device string
	issued time.Time
}

// Challenge is the answer to a call before a fetch.
type Challenge struct {
	Challenge string `json:"challenge"` // a random value, valid one time
}

// Fetch is what the device signs with its plain key to get a request. A peer
// that only has the node of the device in the tailnet sees no request.
type Fetch struct {
	Version   int    `json:"v"`
	DeviceKey string `json:"device"`
	Challenge string `json:"challenge"`
}

// Challenge returns a fresh random value for one fetch of the device.
func (b *Broker) Challenge(deviceFP string) (Challenge, error) {
	v, err := randomText()
	if err != nil {
		return Challenge{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if d := b.devices[deviceFP]; d == nil || !d.confirmed {
		return Challenge{}, ErrUnknownDevice
	}
	b.challenges[v] = challenge{device: deviceFP, issued: b.now()}
	return Challenge{Challenge: v}, nil
}

func randomText() (string, error) {
	p := make([]byte, 32)
	if _, err := rand.Read(p); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(p), nil
}

// Pending signs the oldest open request for one confirmed device (D30: one
// request at a time).
func (b *Broker) Pending(deviceFP string, s Signed) (Signed, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.devices[deviceFP]
	if d == nil || !d.confirmed {
		return Signed{}, ErrUnknownDevice
	}
	if err := Verify(d.plainKey, FetchDomain, s); err != nil {
		return Signed{}, err
	}
	var f Fetch
	if err := strictJSON(s.Payload, &f); err != nil {
		return Signed{}, ErrFormat
	}
	now := b.now()
	c, ok := b.challenges[f.Challenge]
	delete(b.challenges, f.Challenge)
	if !ok || f.Version != 1 || f.DeviceKey != deviceFP || c.device != deviceFP || now.Sub(c.issued) > challengeAge {
		return Signed{}, ErrChallenge
	}
	for _, r := range b.requests {
		// In the second of the deadline nothing waits, so issued_at is always
		// before expires_at.
		if r.Decision == "" && now.Unix() < r.Deadline.Unix() {
			return b.offer(r, deviceFP)
		}
	}
	return Signed{}, ErrNothing
}

func (b *Broker) offer(r *Request, deviceFP string) (Signed, error) {
	nonce, err := randomText()
	if err != nil {
		return Signed{}, err
	}
	now := b.now()
	o := Offer{Version: 1, DeviceKey: deviceFP, RequestID: r.ID, Facts: r.Facts, Claims: r.Claims,
		IssuedAt: now.Unix(), ExpiresAt: r.Deadline.Unix(), Nonce: nonce}
	// Both are lists in each message, never null.
	o.Facts.Lifetimes = append([]int64{}, o.Facts.Lifetimes...)
	if c := o.Facts.Command; c != nil {
		full := *c
		full.Args = append([]string{}, c.Args...)
		o.Facts.Command = &full
	}
	s, err := SignWith(b.key, OfferDomain, o)
	if err != nil {
		return Signed{}, err
	}
	if r.Fetched.IsZero() {
		r.Fetched = now
	}
	b.offers = append(b.offers, offer{Offer: o, hash: HashOffer(s.Payload), issued: now})
	if len(b.offers) > maxOffers {
		b.offers = b.offers[1:]
	}
	return s, nil
}

// Decide checks a signed decision for the request in the URL. A bad
// signature consumes nothing: a peer without the key cannot burn an offer.
// A valid signature consumes the nonce before any other check.
func (b *Broker) Decide(id, deviceFP string, s Signed) (Request, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.devices[deviceFP]
	if d == nil || !d.confirmed {
		return Request{}, ErrUnknownDevice
	}
	// The key decides what the message can be: the plain key needs no biometry
	// and never approves.
	kind := DecisionApprove
	if Verify(d.key, DecisionDomain, s) != nil {
		kind = DecisionReject
		if err := Verify(d.plainKey, RejectDomain, s); err != nil {
			return Request{}, err
		}
	}
	// The nonce is used up from here on, also if a later check fails.
	var loose struct {
		Nonce string `json:"nonce"`
	}
	if json.Unmarshal(s.Payload, &loose) != nil {
		return Request{}, ErrBinding
	}
	i := slices.IndexFunc(b.offers, func(o offer) bool { return o.Nonce == loose.Nonce })
	if i < 0 {
		return Request{}, ErrNoOffer
	}
	o := b.offers[i]
	b.offers = slices.Delete(b.offers, i, i+1)
	var got Binding
	if err := strictJSON(s.Payload, &got); err != nil || got.Version != 1 || got.Decision != kind {
		return Request{}, ErrBinding
	}
	if got.RequestID != id || o.RequestID != id || got.DeviceKey != deviceFP || o.DeviceKey != deviceFP {
		return Request{}, ErrWrongRequest
	}
	if got.ViewHash != o.hash {
		return Request{}, ErrViewHash
	}
	now := b.now()
	if got.ExpiresAt != o.ExpiresAt {
		return Request{}, ErrBinding
	}
	r := b.find(id)
	if r == nil {
		return Request{}, ErrUnknown
	}
	if r.Decision != "" {
		return Request{}, ErrDecided
	}
	if !now.Before(r.Deadline) { // not the rounded time of the offer
		return Request{}, ErrExpired
	}
	if got.Decision == DecisionApprove && now.Sub(o.issued) < b.MinDelay {
		return Request{}, ErrTooFast
	}
	if !validScope(got.Decision, got.Scope, o.Facts) {
		return Request{}, ErrScope
	}
	if !validLifetime(got.Decision, got.Lifetime, o.Facts) {
		return Request{}, ErrLifetime
	}
	r.Decided, r.Decision, r.Scope, r.Lifetime = now, got.Decision, slices.Clone(got.Scope), got.Lifetime
	return *r, nil
}

// strictJSON decodes exactly one object without unknown fields.
func strictJSON(p []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(p))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrFormat
	}
	return nil
}

func validScope(decision string, scope []string, f Facts) bool {
	switch decision {
	case DecisionReject:
		return len(scope) == 0
	case DecisionApprove:
		seen := map[string]bool{}
		for _, id := range scope {
			if seen[id] || !slices.ContainsFunc(f.Credentials, func(c Credential) bool { return c.ID == id }) {
				return false
			}
			seen[id] = true
		}
		// A command needs every variable.
		if f.Command != nil {
			return len(scope) == len(f.Credentials)
		}
		return len(scope) > 0
	}
	return false
}

func validLifetime(decision string, lifetime int64, f Facts) bool {
	if decision == DecisionReject {
		return lifetime == 0
	}
	if len(f.Lifetimes) == 0 {
		return f.Command != nil && lifetime == 0
	}
	return slices.Contains(f.Lifetimes, lifetime)
}
