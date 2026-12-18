package device

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"slices"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/session"
)

const (
	// MinDelay is the time from a fetch to the first valid approval (D106).
	// The daemon measures it with its own clock.
	MinDelay = 1500 * time.Millisecond
	// challengeLifetime is the time in which a challenge is valid.
	challengeLifetime = time.Minute
	// maxOpen is the maximum number of open challenges and of open nonces of
	// one device. The oldest one goes first.
	maxOpen = 16
	// formatVersion is the version of each signed message.
	formatVersion = 1
)

// Fetch is the message with which a device asks for the waiting request. The
// device signs it with the key without biometry and the domain
// [DomainFetch] (D123).
type Fetch struct {
	Version int `json:"v"`
	// Device is the fingerprint of the device.
	Device string `json:"device"`
	// Challenge is the value of [Challenge].
	Challenge string `json:"challenge"`
}

// Offer is the request for exactly one device, signed by the daemon with the
// domain [DomainOffer] (D107). It holds names only, never a value (D34).
type Offer struct {
	Version int `json:"v"`
	// Device is the fingerprint of the device that may answer.
	Device    string `json:"device"`
	RequestID string `json:"request_id"`
	// Facts is what the daemon verified. Claims is what the agent says. The
	// app shows them apart (D4).
	Facts  OfferFacts  `json:"facts"`
	Claims OfferClaims `json:"claims"`
	// IssuedAt and ExpiresAt are Unix seconds.
	IssuedAt  int64 `json:"issued_at"`
	ExpiresAt int64 `json:"expires_at"`
	// Nonce is valid for one decision.
	Nonce string `json:"nonce"`
}

// OfferFacts holds the verified facts. World, VMName, NodeID and Tags are
// set for a request from a VM, Process and Cwd for a local request.
type OfferFacts struct {
	World       string             `json:"world"`
	VMName      string             `json:"vm_name"`
	NodeID      string             `json:"node_id,omitempty"`
	Tags        []string           `json:"tags,omitempty"`
	Process     string             `json:"process,omitempty"`
	Cwd         string             `json:"cwd,omitempty"`
	Project     string             `json:"project"`
	Environment config.Environment `json:"environment"`
	SessionID   string             `json:"session_id"`
	Credentials []OfferCredential  `json:"credentials"`
	Command     *OfferCommand      `json:"command,omitempty"`
	// Lifetimes lists the offered lifetimes of the grant in seconds, longest
	// first. Empty means: for one command only.
	Lifetimes []int64 `json:"lifetimes"`
	// ExistingGrant is set if the request goes beyond a grant.
	ExistingGrant *OfferGrant `json:"existing_grant,omitempty"`
}

// OfferCredential is one entry of the request.
type OfferCredential struct {
	ID      string `json:"id"`
	Account string `json:"account,omitempty"`
	Vault   string `json:"vault"`
	Title   string `json:"title"`
	Field   string `json:"field"`
	// Environment is the environment of the vault (D47).
	Environment config.Environment `json:"environment"`
	// Variables lists the variables of the command that get the value.
	Variables []string `json:"variables,omitempty"`
	// Deviation says how the entry goes beyond the existing grant.
	Deviation approval.Deviation `json:"deviation,omitempty"`
}

// OfferCommand is the command of a request of the exec way (D65).
type OfferCommand struct {
	Program   string           `json:"program"`
	Args      []string         `json:"args"`
	Directory string           `json:"directory"`
	Binding   approval.Binding `json:"binding"`
}

// OfferGrant is the grant that the session has.
type OfferGrant struct {
	ItemCount int      `json:"item_count"`
	Vaults    []string `json:"vaults"`
	ExpiresAt int64    `json:"expires_at"`
}

// OfferClaims holds the unverified text of the agent.
type OfferClaims struct {
	SessionName string `json:"session_name"`
	Agent       string `json:"agent"`
	Task        string `json:"task"`
	Reason      string `json:"reason"`
}

// Binding is the decision of the device (D107). An approval is signed with
// the key with biometry and the domain [DomainApproval], a rejection with the
// other key and the domain [DomainReject].
type Binding struct {
	Version   int    `json:"v"`
	RequestID string `json:"request_id"`
	// ViewHash is the SHA-256 of the received payload of the offer, in hex.
	ViewHash string `json:"view_hash"`
	// Decision is [Approve] or [Deny].
	Decision string `json:"decision"`
	// Scope lists the IDs of the approved entries. It is empty for a
	// rejection.
	Scope []string `json:"scope"`
	// Lifetime is one of the offered lifetimes. It is 0 for a rejection and
	// for an approval of one command.
	Lifetime  int64  `json:"lifetime_seconds"`
	ExpiresAt int64  `json:"expires_at"`
	Nonce     string `json:"nonce"`
	Device    string `json:"device"`
}

// The decisions of a [Binding].
const (
	Approve = "approve"
	Deny    = "deny"
)

// ViewHash returns the hash of the payload of an offer.
func ViewHash(payload []byte) string {
	s := sha256.Sum256(payload)
	return hex.EncodeToString(s[:])
}

// offerOf returns the request without the fields of one device.
func offerOf(req approval.Request, deadline time.Time) Offer {
	f, c := req.Verified, req.Claims
	o := Offer{Version: formatVersion, RequestID: req.RequestID, ExpiresAt: deadline.Unix(),
		Claims: OfferClaims{SessionName: c.SessionName, Agent: c.Agent, Task: c.Task, Reason: c.Reason},
		Facts: OfferFacts{World: f.World, VMName: f.VMName, NodeID: f.NodeID, Tags: f.Tags, Process: f.Process, Cwd: f.Cwd,
			Project: f.Project, Environment: strictest(req.Credentials), SessionID: string(f.SessionID),
			Credentials: []OfferCredential{}, Lifetimes: approval.ExecLifetimeChoices(req.Grant.TTLSeconds)}}
	variables := map[string][]string{}
	if e := req.Exec; e != nil {
		o.Facts.Environment = e.Environment
		o.Facts.Command = &OfferCommand{Program: e.Program, Args: append([]string{}, e.Args...), Directory: e.Cwd, Binding: e.Approval.Binding}
		o.Facts.Lifetimes = e.Approval.LifetimeChoicesSeconds
		for _, v := range e.Env {
			variables[v.CredentialID] = append(variables[v.CredentialID], v.Name)
		}
	}
	if o.Facts.Lifetimes == nil {
		o.Facts.Lifetimes = []int64{}
	}
	for _, e := range req.Credentials {
		o.Facts.Credentials = append(o.Facts.Credentials, OfferCredential{ID: e.ID, Account: e.Account, Vault: e.Vault,
			Title: e.Title, Field: e.Field, Environment: e.Environment, Variables: variables[e.ID], Deviation: e.Deviation})
	}
	if g := req.ExistingGrant; g != nil {
		o.Facts.ExistingGrant = &OfferGrant{ItemCount: g.ItemCount, Vaults: append([]string{}, g.Scope.Vaults...), ExpiresAt: g.ExpiresAt.Unix()}
	}
	return o
}

// Allowed reports whether an enrolled device may approve the request: one of
// each environment (D115), with the rules of the environment (D136).
func (d *Desk) Allowed(req approval.Request) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.devices) > 0 && keepsRules(req)
}

// keepsRules reports whether the request has the form that its environments
// demand (D136): test and prod only as a command, prod without a lifetime and
// for this one command, and a command from a VM for test or prod bound to the
// command (D88). The broker builds each request this way; the desk does not
// rely on it.
func keepsRules(req approval.Request) bool {
	if len(req.Credentials) == 0 || req.Validate() != nil {
		return false
	}
	fromVM := req.Verified.Origin != session.OriginLocal
	return strictest(req.Credentials) == config.EnvDev || !fromVM || req.Exec.Approval.Binding == approval.BindingCommand
}

// strictest returns the strictest environment of the entries: prod before
// test before dev.
func strictest(entries []approval.Credential) config.Environment {
	for _, env := range []config.Environment{config.EnvProd, config.EnvTest} {
		if slices.ContainsFunc(entries, func(c approval.Credential) bool { return c.Environment == env }) {
			return env
		}
	}
	return config.EnvDev
}

// randomText returns 256 random bits as text.
func randomText() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
