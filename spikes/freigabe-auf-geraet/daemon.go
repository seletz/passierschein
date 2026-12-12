// Package freigabespike is throwaway code for issue #184: an approval on a
// device of the owner through a page that the daemon serves on its own node.
//
// The code is not production code. It uses a fake backend and invented data.
package freigabespike

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// ChallengeDomain separates the approval challenge from any other use of
// the same key.
const ChallengeDomain = "a38-approval-v1\n"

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

// View is the document that the device page shows. Its hash goes into the
// challenge.
type View struct {
	RequestID string `json:"request_id"`
	Facts     Facts  `json:"facts"`
	Claims    Claims `json:"claims"`
	Deadline  int64  `json:"deadline"`
}

// Hash returns the SHA-256 of the canonical JSON of the view as hex.
func (v View) Hash() string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Binding is what the signature of the device covers.
type Binding struct {
	Version   int      `json:"v"`
	RequestID string   `json:"request_id"`
	ViewHash  string   `json:"view_hash"`
	Decision  string   `json:"decision"`
	Scope     []string `json:"scope"`
	ExpiresAt int64    `json:"expires_at"`
	Nonce     string   `json:"nonce"`
}

// Challenge returns SHA-256(ChallengeDomain || canonical JSON of b). The
// daemon computes it from its own state. It never takes it from the page.
func (b Binding) Challenge() []byte {
	j, err := json.Marshal(b)
	if err != nil {
		panic(err)
	}
	s := sha256.Sum256(append([]byte(ChallengeDomain), j...))
	return s[:]
}

// Decision values.
const (
	DecisionApprove = "approve"
	DecisionDeny    = "deny"
)

// Errors of the approval path. Each one leaves the request pending; only the
// deadline of the request ends it (D30, D35).
var (
	ErrUnknownRequest   = errors.New("unknown request")
	ErrNoPending        = errors.New("no pending challenge for this request")
	ErrViewChanged      = errors.New("view hash does not match the request")
	ErrScope            = errors.New("scope is not a non-empty subset of the request")
	ErrDecision         = errors.New("decision is not approve or deny")
	ErrExpired          = errors.New("challenge expired")
	ErrTooFast          = errors.New("assertion before the minimum delay")
	ErrAssertion        = errors.New("assertion does not verify")
	ErrCounter          = errors.New("signature counter did not increase")
	ErrNotConfirmed     = errors.New("credential is not confirmed at the Mac")
	ErrRequestDecided   = errors.New("request already decided")
	ErrSyncedNotAllowed = errors.New("synced passkey not allowed by config")
)

// Config is the device part of the daemon configuration.
type Config struct {
	// RPID is the full MagicDNS name of the approval node.
	RPID string
	// Origin is https://RPID.
	Origin string
	// MinDelay is the shortest time between showing the view and the
	// decision (D31).
	MinDelay time.Duration
	// ChallengeTTL is the lifetime of one challenge.
	ChallengeTTL time.Duration
	// AllowSynced allows a passkey with the backup state flag (BS=1).
	AllowSynced bool
}

// Request is a pending request of an agent.
type Request struct {
	View     View
	ShownAt  time.Time
	Decided  bool
	Decision string
	Granted  []string
}

// AuditEntry is one event of the spike audit log. It never holds a value.
type AuditEntry struct {
	Event     string `json:"event"`
	RequestID string `json:"request_id,omitempty"`
	Way       string `json:"way,omitempty"`
	Device    string `json:"device,omitempty"`
	CredFP    string `json:"cred_fp,omitempty"`
	Binding   string `json:"binding,omitempty"`
	Flags     string `json:"flags,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type pending struct {
	binding  Binding
	issuedAt time.Time
}

// Daemon is the spike daemon. It holds requests, enrolled credentials and
// one pending challenge per request.
type Daemon struct {
	mu      sync.Mutex
	cfg     Config
	wa      *webauthn.WebAuthn
	owner   *owner
	now     func() time.Time
	backend map[string]string

	requests map[string]*Request
	pend     map[string]pending
	enrol    *enrolState
	audit    []AuditEntry
}

// NewDaemon creates a spike daemon with a fake backend.
func NewDaemon(cfg Config, now func() time.Time) (*Daemon, error) {
	wa, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.RPID,
		RPDisplayName: "Passierschein",
		RPOrigins:     []string{cfg.Origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		},
		AttestationPreference: protocol.PreferNoAttestation,
	})
	if err != nil {
		return nil, err
	}
	id := make([]byte, 32)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	return &Daemon{
		cfg:   cfg,
		wa:    wa,
		owner: &owner{id: id},
		now:   now,
		backend: map[string]string{
			"beispiel.app.k8s-dev/datenbank-dev/password": "fake-wert-1",
			"beispiel.app.k8s-dev/datenbank-dev/username": "fake-wert-2",
		},
		requests: map[string]*Request{},
		pend:     map[string]pending{},
	}, nil
}

// AddRequest stores a request as if it came from an agent over B1 or B4.
func (d *Daemon) AddRequest(id string, f Facts, c Claims, deadline time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	slices.Sort(f.Refs)
	d.requests[id] = &Request{View: View{RequestID: id, Facts: f, Claims: c, Deadline: deadline.Unix()}}
	d.audit = append(d.audit, AuditEntry{Event: "request", RequestID: id, Way: "tailnet"})
}

// ShowView returns the view for the device page and records the time.
func (d *Daemon) ShowView(id string) (View, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r, ok := d.requests[id]
	if !ok {
		return View{}, ErrUnknownRequest
	}
	if r.ShownAt.IsZero() {
		r.ShownAt = d.now()
	}
	return r.View, nil
}

// BeginApproval creates the challenge for one decision. The page sends the
// decision, the checked references and the hash of the view it shows.
func (d *Daemon) BeginApproval(id, decision string, scope []string, viewHash string) (*protocol.CredentialAssertion, Binding, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r, ok := d.requests[id]
	if !ok {
		return nil, Binding{}, ErrUnknownRequest
	}
	if r.Decided {
		return nil, Binding{}, ErrRequestDecided
	}
	if viewHash != r.View.Hash() {
		return nil, Binding{}, ErrViewChanged
	}
	scope = slices.Clone(scope)
	slices.Sort(scope)
	switch decision {
	case DecisionApprove:
		if len(scope) == 0 || len(slices.Compact(slices.Clone(scope))) != len(scope) {
			return nil, Binding{}, ErrScope
		}
		for _, s := range scope {
			if !slices.Contains(r.View.Facts.Refs, s) {
				return nil, Binding{}, ErrScope
			}
		}
	case DecisionDeny:
		scope = []string{}
	default:
		return nil, Binding{}, ErrDecision
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return nil, Binding{}, err
	}
	now := d.now()
	exp := now.Add(d.cfg.ChallengeTTL)
	if dl := time.Unix(r.View.Deadline, 0); dl.Before(exp) {
		exp = dl
	}
	b := Binding{
		Version: 1, RequestID: id, ViewHash: r.View.Hash(), Decision: decision,
		Scope: scope, ExpiresAt: exp.Unix(), Nonce: base64.RawURLEncoding.EncodeToString(nonce),
	}
	assertion, _, err := d.wa.BeginLogin(d.owner,
		webauthn.WithChallenge(b.Challenge()),
		webauthn.WithUserVerification(protocol.VerificationRequired),
		webauthn.WithAllowedCredentials(d.owner.confirmedDescriptors()),
	)
	if err != nil {
		return nil, Binding{}, err
	}
	// A new begin replaces the old challenge of this request.
	d.pend[id] = pending{binding: b, issuedAt: now}
	return assertion, b, nil
}

// FinishApproval verifies the assertion against the stored binding. The
// pending challenge is removed before the check, so each challenge is used
// at most once.
func (d *Daemon) FinishApproval(id string, body []byte, device string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	reject := func(err error) (string, error) {
		d.audit = append(d.audit, AuditEntry{Event: "approval_rejected", RequestID: id, Way: "geraet", Device: device, Reason: err.Error()})
		return "", err
	}
	r, ok := d.requests[id]
	if !ok {
		return reject(ErrUnknownRequest)
	}
	p, ok := d.pend[id]
	if !ok {
		return reject(ErrNoPending)
	}
	delete(d.pend, id)
	if r.Decided {
		return reject(ErrRequestDecided)
	}
	now := d.now()
	if now.Unix() > p.binding.ExpiresAt {
		return reject(ErrExpired)
	}
	if now.Sub(r.ShownAt) < d.cfg.MinDelay {
		return reject(ErrTooFast)
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		return reject(fmt.Errorf("%w: %v", ErrAssertion, err))
	}
	cred := d.owner.byID(parsed.RawID)
	if cred == nil {
		return reject(fmt.Errorf("%w: unknown credential", ErrAssertion))
	}
	if !cred.confirmed {
		return reject(ErrNotConfirmed)
	}
	session := webauthn.SessionData{
		Challenge:            base64.RawURLEncoding.EncodeToString(p.binding.Challenge()),
		RelyingPartyID:       d.cfg.RPID,
		UserID:               d.owner.id,
		AllowedCredentialIDs: d.owner.confirmedIDs(),
		// Expires stays zero: the library compares it with time.Now
		// (webauthn/login.go). The daemon checks ExpiresAt with its own
		// clock above.
		UserVerification: protocol.VerificationRequired,
	}
	got, err := d.wa.ValidateLogin(d.owner, session, parsed)
	if err != nil {
		return reject(fmt.Errorf("%w: %v", ErrAssertion, err))
	}
	if got.Authenticator.CloneWarning {
		return reject(ErrCounter)
	}
	if got.Flags.BackupState && !d.cfg.AllowSynced {
		return reject(ErrSyncedNotAllowed)
	}
	cred.c.Authenticator.SignCount = got.Authenticator.SignCount
	r.Decided = true
	r.Decision = p.binding.Decision
	bj, _ := json.Marshal(p.binding)
	d.audit = append(d.audit, AuditEntry{
		Event: "decision", RequestID: id, Way: "geraet", Device: device,
		CredFP: cred.fp, Binding: string(bj), Flags: flagString(parsed.Response.AuthenticatorData.Flags),
	})
	if p.binding.Decision == DecisionApprove {
		r.Granted = slices.Clone(p.binding.Scope)
		d.audit = append(d.audit, AuditEntry{Event: "grant", RequestID: id, Binding: string(bj)})
	}
	return p.binding.Decision, nil
}

// Deliver reads the granted values from the fake backend on the Mac. Only
// the agent path calls it; the device page never does.
func (d *Daemon) Deliver(id string) (map[string]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r, ok := d.requests[id]
	if !ok || !r.Decided || r.Decision != DecisionApprove {
		return nil, errors.New("denied")
	}
	out := map[string]string{}
	for _, ref := range r.Granted {
		v, ok := d.backend[ref]
		if !ok {
			return nil, errors.New("not_found")
		}
		out[ref] = v
	}
	d.audit = append(d.audit, AuditEntry{Event: "delivery", RequestID: id})
	return out, nil
}

// Audit returns a copy of the audit entries.
func (d *Daemon) Audit() []AuditEntry {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.audit)
}

// Request returns a copy of a request.
func (d *Daemon) Request(id string) Request {
	d.mu.Lock()
	defer d.mu.Unlock()
	return *d.requests[id]
}

func flagString(f protocol.AuthenticatorFlags) string {
	s := ""
	for _, x := range []struct {
		on   bool
		name string
	}{
		{f.UserPresent(), "UP"}, {f.UserVerified(), "UV"},
		{f.HasBackupEligible(), "BE"}, {f.HasBackupState(), "BS"},
	} {
		if x.on {
			if s != "" {
				s += ","
			}
			s += x.name
		}
	}
	return s
}
