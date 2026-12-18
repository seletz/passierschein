// Package appspike is throwaway code for issue #197: the form of the app
// with which the owner approves a request on a device.
//
// The code is not production code. It uses only the standard library, a
// software key and invented data. It never talks to a real push service.
package appspike

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
	"time"
)

// Domains separate the two signatures from each other and from any other
// use of the keys. DecisionDomain is the domain of report 80.
const (
	OfferDomain    = "a38-offer-v1\n"
	DecisionDomain = "a38-approval-v1\n"
)

// Decision values.
const (
	DecisionApprove = "approve"
	DecisionDeny    = "deny"
)

// Facts are the facts that the daemon checked itself (D4).
type Facts struct {
	World   string   `json:"world"`
	VMName  string   `json:"vm_name"`
	Project string   `json:"project"`
	Env     string   `json:"env"`
	Refs    []string `json:"refs"`
}

// Claims are the statements of the agent. They do not change the facts.
type Claims struct {
	SessionName string `json:"session_name"`
	Reason      string `json:"reason"`
}

// View is what the device shows.
type View struct {
	RequestID string `json:"request_id"`
	Facts     Facts  `json:"facts"`
	Claims    Claims `json:"claims"`
	Deadline  int64  `json:"deadline"`
}

// Offer is the message that the daemon signs for one device. The app shows
// View only after it checked the signature of the daemon.
type Offer struct {
	Version   int    `json:"v"`
	DeviceKey string `json:"device"`
	View      View   `json:"view"`
	ExpiresAt int64  `json:"expires_at"`
	Nonce     string `json:"nonce"`
}

// Binding is what the device signs. The fields are those of report 80.
// DeviceKey is new: the app names its own key.
type Binding struct {
	Version   int      `json:"v"`
	RequestID string   `json:"request_id"`
	ViewHash  string   `json:"view_hash"`
	Decision  string   `json:"decision"`
	Scope     []string `json:"scope"`
	ExpiresAt int64    `json:"expires_at"`
	Nonce     string   `json:"nonce"`
	DeviceKey string   `json:"device"`
}

// Signed is a message with a signature over the domain and the exact bytes
// of Payload. The receiver checks the bytes it got, so Go and Swift need no
// common canonical JSON.
type Signed struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"` // ASN.1 DER, as derRepresentation of CryptoKit
}

// Errors of the approval path. None of them ends the request; only the
// deadline does (D30, D35).
var (
	ErrUnknownDevice = errors.New("unknown or unconfirmed device key")
	ErrSignature     = errors.New("signature does not verify")
	ErrFormat        = errors.New("payload is not a valid binding")
	ErrNoOffer       = errors.New("no open offer for this nonce")
	ErrWrongRequest  = errors.New("binding names another request or device")
	ErrViewHash      = errors.New("view hash does not match the offer")
	ErrExpired       = errors.New("offer expired")
	ErrTooFast       = errors.New("decision before the minimum delay")
	ErrScope         = errors.New("scope is not a valid subset of the request")
	ErrDecided       = errors.New("request already decided")
	ErrUnknown       = errors.New("unknown request")
)

// Fingerprint names a public key in X9.63 form: SHA-256, first 16 bytes.
func Fingerprint(x963 []byte) string {
	s := sha256.Sum256(x963)
	return hex.EncodeToString(s[:16])
}

// HashOffer is the view hash of the binding: SHA-256 over the offer bytes
// that the daemon signed.
func HashOffer(payload []byte) string {
	s := sha256.Sum256(payload)
	return hex.EncodeToString(s[:])
}

// Digest returns SHA-256(domain || payload).
func Digest(domain string, payload []byte) []byte {
	s := sha256.Sum256(append([]byte(domain), payload...))
	return s[:]
}

// SignWith signs v with a software key in the format of the Secure Enclave:
// ECDSA P-256 over SHA-256, DER.
func SignWith(key *ecdsa.PrivateKey, domain string, v any) (Signed, error) {
	p, err := json.Marshal(v)
	if err != nil {
		return Signed{}, err
	}
	sig, err := ecdsa.SignASN1(rand.Reader, key, Digest(domain, p))
	return Signed{Payload: p, Signature: sig}, err
}

// Verify checks s against a public key in X9.63 form (65 bytes). It refuses
// a point that is not on the curve.
func Verify(x963 []byte, domain string, s Signed) error {
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), x963)
	if err != nil {
		return ErrUnknownDevice
	}
	if !ecdsa.VerifyASN1(pub, Digest(domain, s.Payload), s.Signature) {
		return ErrSignature
	}
	return nil
}

type request struct {
	view    View
	decided bool
	granted []string
}

type offer struct {
	Offer
	hash   string
	issued time.Time
}

// Broker is the approval part of the spike daemon.
type Broker struct {
	MinDelay time.Duration

	mu       sync.Mutex
	now      func() time.Time
	key      *ecdsa.PrivateKey
	devices  map[string][]byte // fingerprint -> X9.63 key, confirmed at the Mac
	requests map[string]*request
	offers   map[string]offer // by nonce
}

// NewBroker creates a broker with a fresh signing key of the daemon.
func NewBroker(now func() time.Time) (*Broker, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Broker{MinDelay: 1500 * time.Millisecond, now: now, key: k,
		devices: map[string][]byte{}, requests: map[string]*request{}, offers: map[string]offer{}}, nil
}

// PublicKey returns the key that the device pins at enrolment.
func (b *Broker) PublicKey() []byte {
	p, _ := b.key.PublicKey.Bytes()
	return p
}

// ConfirmDevice stands for the enrolment of report 80: the owner compared
// the fingerprint and confirmed it at the Mac with Touch ID.
func (b *Broker) ConfirmDevice(x963 []byte) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	fp := Fingerprint(x963)
	b.devices[fp] = bytes.Clone(x963)
	return fp
}

// AddRequest stores a request of an agent.
func (b *Broker) AddRequest(v View) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests[v.RequestID] = &request{view: v}
}

// Offer signs the view of a request for one device.
func (b *Broker) Offer(id, deviceFP string) (Signed, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.devices[deviceFP]; !ok {
		return Signed{}, ErrUnknownDevice
	}
	r, ok := b.requests[id]
	if !ok {
		return Signed{}, ErrUnknown
	}
	if r.decided {
		return Signed{}, ErrDecided
	}
	n := make([]byte, 32)
	if _, err := rand.Read(n); err != nil {
		return Signed{}, err
	}
	o := Offer{Version: 1, DeviceKey: deviceFP, View: r.view, ExpiresAt: r.view.Deadline,
		Nonce: base64.RawURLEncoding.EncodeToString(n)}
	s, err := SignWith(b.key, OfferDomain, o)
	if err != nil {
		return Signed{}, err
	}
	b.offers[o.Nonce] = offer{Offer: o, hash: HashOffer(s.Payload), issued: b.now()}
	return s, nil
}

// Decide checks a signed decision for the request in the URL. A bad
// signature consumes nothing: a peer without the key cannot burn an offer.
// A valid signature consumes the nonce before any other check.
func (b *Broker) Decide(id, deviceFP string, s Signed) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	pub, ok := b.devices[deviceFP]
	if !ok {
		return "", ErrUnknownDevice
	}
	if err := Verify(pub, DecisionDomain, s); err != nil {
		return "", err
	}
	var got Binding
	dec := json.NewDecoder(bytes.NewReader(s.Payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil || got.Version != 1 {
		return "", ErrFormat
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", ErrFormat
	}
	o, ok := b.offers[got.Nonce]
	if !ok {
		return "", ErrNoOffer
	}
	delete(b.offers, got.Nonce)
	if got.RequestID != id || o.View.RequestID != id || got.DeviceKey != deviceFP || o.DeviceKey != deviceFP {
		return "", ErrWrongRequest
	}
	if got.ViewHash != o.hash {
		return "", ErrViewHash
	}
	now := b.now()
	if got.ExpiresAt != o.ExpiresAt || now.Unix() > o.ExpiresAt {
		return "", ErrExpired
	}
	if now.Sub(o.issued) < b.MinDelay {
		return "", ErrTooFast
	}
	r := b.requests[id]
	if r.decided {
		return "", ErrDecided
	}
	if !validScope(got.Decision, got.Scope, o.View.Facts.Refs) {
		return "", ErrScope
	}
	r.decided = true
	r.granted = slices.Clone(got.Scope)
	return got.Decision, nil
}

func validScope(decision string, scope, refs []string) bool {
	switch decision {
	case DecisionDeny:
		return len(scope) == 0
	case DecisionApprove:
		seen := map[string]bool{}
		for _, s := range scope {
			if seen[s] || !slices.Contains(refs, s) {
				return false
			}
			seen[s] = true
		}
		return len(scope) > 0
	}
	return false
}
