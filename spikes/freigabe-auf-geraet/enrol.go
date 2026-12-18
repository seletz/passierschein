package freigabespike

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// Errors of the enrolment path.
var (
	ErrNoTouchID      = errors.New("enrolment needs Touch ID at the Mac")
	ErrEnrolCode      = errors.New("enrolment code is wrong, used or expired")
	ErrRegistration   = errors.New("registration does not verify")
	ErrUnknownPending = errors.New("no unconfirmed credential with this fingerprint")
)

// EnrolTTL is the lifetime of an enrolment code.
const EnrolTTL = 5 * time.Minute

type credential struct {
	c         webauthn.Credential
	fp        string
	device    string
	confirmed bool
}

type owner struct {
	id    []byte
	creds []*credential
}

func (o *owner) WebAuthnID() []byte          { return o.id }
func (o *owner) WebAuthnName() string        { return "eigentuemer" }
func (o *owner) WebAuthnDisplayName() string { return "Eigentümer" }
func (o *owner) WebAuthnCredentials() []webauthn.Credential {
	out := make([]webauthn.Credential, 0, len(o.creds))
	for _, c := range o.creds {
		out = append(out, c.c)
	}
	return out
}

func (o *owner) byID(id []byte) *credential {
	for _, c := range o.creds {
		if bytes.Equal(c.c.ID, id) {
			return c
		}
	}
	return nil
}

func (o *owner) confirmedIDs() [][]byte {
	var out [][]byte
	for _, c := range o.creds {
		if c.confirmed {
			out = append(out, c.c.ID)
		}
	}
	return out
}

func (o *owner) confirmedDescriptors() []protocol.CredentialDescriptor {
	var out []protocol.CredentialDescriptor
	for _, c := range o.creds {
		if c.confirmed {
			out = append(out, c.c.Descriptor())
		}
	}
	return out
}

type enrolState struct {
	code    string
	expires time.Time
	session *webauthn.SessionData
}

// OpenEnrolment opens an enrolment window. The approval app on the Mac
// calls it after Touch ID; touchID stands for that check. The code is shown
// only in the approval app.
func (d *Daemon) OpenEnrolment(touchID func() bool) (string, error) {
	if !touchID() {
		return "", ErrNoTouchID
	}
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.enrol = &enrolState{code: code, expires: d.now().Add(EnrolTTL)}
	d.audit = append(d.audit, AuditEntry{Event: "enrol_open"})
	return code, nil
}

// BeginEnrolment starts the registration on the device. The code is single
// use: a wrong code also closes the window.
func (d *Daemon) BeginEnrolment(code string) (*protocol.CredentialCreation, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e := d.enrol
	if e == nil || e.session != nil || d.now().After(e.expires) || code != e.code {
		d.enrol = nil
		return nil, ErrEnrolCode
	}
	var excl []protocol.CredentialDescriptor
	for _, c := range d.owner.creds {
		excl = append(excl, c.c.Descriptor())
	}
	creation, session, err := d.wa.BeginRegistration(d.owner, webauthn.WithExclusions(excl))
	if err != nil {
		return nil, err
	}
	e.session = session
	return creation, nil
}

// FinishEnrolment verifies the registration and stores the credential as
// unconfirmed. It returns the fingerprint that both the device page and the
// approval app show.
func (d *Daemon) FinishEnrolment(body []byte, device string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e := d.enrol
	d.enrol = nil
	if e == nil || e.session == nil || d.now().After(e.expires) {
		return "", ErrEnrolCode
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(body)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrRegistration, err)
	}
	c, err := d.wa.CreateCredential(d.owner, *e.session, parsed)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrRegistration, err)
	}
	if c.Flags.BackupState && !d.cfg.AllowSynced {
		return "", ErrSyncedNotAllowed
	}
	s := sha256.Sum256(c.PublicKey)
	fp := hex.EncodeToString(s[:8])
	d.owner.creds = append(d.owner.creds, &credential{c: *c, fp: fp, device: device})
	d.audit = append(d.audit, AuditEntry{Event: "enrol_registered", Device: device, CredFP: fp, Flags: flagString(parsed.Response.AttestationObject.AuthData.Flags)})
	return fp, nil
}

// ConfirmCredential activates a credential. The approval app on the Mac
// shows the fingerprint and the device and calls it after Touch ID.
func (d *Daemon) ConfirmCredential(fp string, touchID func() bool) error {
	if !touchID() {
		return ErrNoTouchID
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, c := range d.owner.creds {
		if c.fp == fp && !c.confirmed {
			c.confirmed = true
			d.audit = append(d.audit, AuditEntry{Event: "enrol_confirmed", Device: c.device, CredFP: fp})
			return nil
		}
	}
	return ErrUnknownPending
}
