// Package linuxdaemon is throwaway code of the spike for issue 204. It
// models the parts of a38 serve that change on a Linux machine without a
// Mac: the start without a token, two ways to unlock it, and the enrolment
// and the removal of a device. All data is invented. Nothing opens a
// socket. The approval binding is the short form of report 81; report 81
// tests it in full.
package linuxdaemon

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/hpke"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Codes of the agent protocol that the model uses.
var (
	ErrLocked     = errors.New("backend_locked")
	ErrNotAllowed = errors.New("not_allowed")
	ErrNoDevice   = errors.New("ui_failed: no enrolled device")
)

// Errors of the admin side.
var (
	ErrConsole   = errors.New("only the console or an enrolled device can do this")
	ErrCode      = errors.New("enrolment code is wrong or used")
	ErrSignature = errors.New("signature of an unknown device or over other data")
	ErrUnlock    = errors.New("unlock answer does not open the token")
)

const (
	domainApprove = "a38-approval-v1\n"
	domainAdmin   = "a38-admin-v1\n"
	infoWrap      = "a38-token-key-v1"
	infoUnlock    = "a38-unlock-v1\n"
)

// Device is what the daemon knows of a device.
type Device struct {
	Sign  *ecdsa.PublicKey // key for approvals
	Agree *ecdh.PublicKey  // key for the unlock
	ok    bool             // confirmed
}

// Sealed is the token file on the disk: the token under a random key, and
// this key wrapped for each device. It opens nothing without a device.
type Sealed struct {
	Box     []byte            `json:"box"`
	Wrapped map[string][]byte `json:"wrapped"`
}

// Daemon is the model of the daemon.
type Daemon struct {
	Disk    map[string][]byte // everything that survives a restart
	Vaults  []string
	devices map[string]*Device
	code    string
	token   []byte // memory only
	session hpke.PrivateKey
	nonces  map[string]string // nonce -> what it is for
}

// New starts a daemon without a token. The devices come from the last run.
func New(disk map[string][]byte, devices map[string]*Device, vaults ...string) *Daemon {
	k, err := hpke.DHKEM(ecdh.P256()).GenerateKey()
	if err != nil {
		panic(err)
	}
	return &Daemon{Disk: disk, Vaults: vaults, devices: devices, session: k, nonces: map[string]string{}}
}

// UnlockStdin takes the token once from stdin, the way of D86.
func (d *Daemon) UnlockStdin(r io.Reader) error {
	b, err := io.ReadAll(io.LimitReader(r, 16<<10))
	if b = bytes.TrimSpace(b); err != nil || len(b) == 0 {
		return errors.New("no token on stdin")
	}
	d.token = b
	return nil
}

// Seal writes the token to the disk for the confirmed devices, under a new
// key each time.
func (d *Daemon) Seal() error {
	if d.token == nil {
		return ErrLocked
	}
	key := random(32)
	s := Sealed{Box: seal(key, d.token), Wrapped: map[string][]byte{}}
	for fp, dev := range d.devices {
		if !dev.ok {
			continue
		}
		pub, err := hpke.NewDHKEMPublicKey(dev.Agree)
		if err != nil {
			return err
		}
		if s.Wrapped[fp], err = hpke.Seal(pub, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(infoWrap), key); err != nil {
			return err
		}
	}
	d.Disk["token.sealed"], _ = json.Marshal(s)
	return nil
}

// UnlockOffer is what a device gets: its wrapped key and the key of this
// run of the daemon. It does not contain the encrypted token.
type UnlockOffer struct {
	Wrapped []byte
	Session []byte
}

// OfferUnlock returns the offer for one device.
func (d *Daemon) OfferUnlock(fp string) (UnlockOffer, error) {
	s, err := d.sealed()
	if err != nil || s.Wrapped[fp] == nil {
		return UnlockOffer{}, ErrUnlock
	}
	return UnlockOffer{Wrapped: s.Wrapped[fp], Session: d.session.PublicKey().Bytes()}, nil
}

// Unlock opens the token with the answer of a device.
func (d *Daemon) Unlock(answer []byte) error {
	s, err := d.sealed()
	if err != nil {
		return err
	}
	info := infoUnlock + string(d.session.PublicKey().Bytes())
	key, err := hpke.Open(d.session, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(info), answer)
	if err != nil {
		return ErrUnlock
	}
	token, err := open(key, s.Box)
	if err != nil {
		return ErrUnlock
	}
	d.token = token
	return nil
}

func (d *Daemon) sealed() (Sealed, error) {
	var s Sealed
	if json.Unmarshal(d.Disk["token.sealed"], &s) != nil {
		return s, ErrUnlock
	}
	return s, nil
}

// By says who asks for an admin act: the console (the admin socket, over
// SSH) or an enrolled device with a signature over the act.
type By struct {
	Console bool
	Device  string
	Nonce   string
	Sig     []byte
}

// Nonce returns a value that a device signs once for one purpose.
func (d *Daemon) Nonce(purpose string) string {
	n := hex.EncodeToString(random(16))
	d.nonces[n] = purpose
	return n
}

func (d *Daemon) allowed(by By, act string) error {
	if by.Console {
		return nil
	}
	if by.Device == "" {
		return ErrConsole
	}
	return d.verify(by.Device, domainAdmin, act, by.Nonce, by.Sig)
}

// verify checks the signature first. Only a valid one uses up the nonce.
func (d *Daemon) verify(fp, domain, purpose, nonce string, sig []byte) error {
	dev := d.devices[fp]
	if dev == nil || !dev.ok || d.nonces[nonce] != purpose || !ecdsa.VerifyASN1(dev.Sign, digest(domain, purpose, nonce), sig) {
		return ErrSignature
	}
	delete(d.nonces, nonce)
	return nil
}

// OpenEnrolment returns a code for one device.
func (d *Daemon) OpenEnrolment(by By) (string, error) {
	if err := d.allowed(by, "enrol"); err != nil {
		return "", err
	}
	d.code = hex.EncodeToString(random(8))
	return d.code, nil
}

// Register takes the keys of a device. One wrong code closes the window.
func (d *Daemon) Register(code string, dev Device) (string, error) {
	want := d.code
	d.code = ""
	if want == "" || code != want {
		return "", ErrCode
	}
	dev.ok = false
	fp := Fingerprint(dev)
	d.devices[fp] = &dev
	return fp, nil
}

// Confirm makes a registered device valid after a human compared the
// fingerprint.
func (d *Daemon) Confirm(by By, fp string) error {
	if err := d.allowed(by, "confirm "+fp); err != nil {
		return err
	}
	if d.devices[fp] == nil {
		return ErrSignature
	}
	d.devices[fp].ok = true
	return nil
}

// Remove deletes a device and wraps the token again with a new key.
func (d *Daemon) Remove(by By, fp string) error {
	if err := d.allowed(by, "remove "+fp); err != nil {
		return err
	}
	delete(d.devices, fp)
	if d.Disk["token.sealed"] == nil {
		return nil
	}
	if d.token == nil {
		delete(d.Disk, "token.sealed") // cannot wrap again without the token
		return nil
	}
	return d.Seal()
}

// Request checks a request of an agent and returns the nonce of the
// approval request.
func (d *Daemon) Request(vault, ref string) (string, error) {
	switch {
	case !slices.Contains(d.Vaults, vault):
		return "", ErrNotAllowed
	case d.token == nil:
		return "", ErrLocked
	case !d.anyDevice():
		return "", ErrNoDevice
	}
	return d.Nonce("approve " + vault + "/" + ref), nil
}

func (d *Daemon) anyDevice() bool {
	for _, dev := range d.devices {
		if dev.ok {
			return true
		}
	}
	return false
}

// Decide checks the approval of a device.
func (d *Daemon) Decide(fp, vault, ref, nonce string, sig []byte) error {
	return d.verify(fp, domainApprove, "approve "+vault+"/"+ref, nonce, sig)
}

// Fingerprint covers both keys of the device.
func Fingerprint(dev Device) string {
	der, _ := x509.MarshalPKIXPublicKey(dev.Sign)
	h := sha256.Sum256(append(der, dev.Agree.Bytes()...))
	return hex.EncodeToString(h[:8])
}

func digest(domain, purpose, nonce string) []byte {
	h := sha256.Sum256(fmt.Appendf(nil, "%s%s\n%s", domain, purpose, nonce))
	return h[:]
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func gcm(key []byte) cipher.AEAD {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	a, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return a
}

func seal(key, plain []byte) []byte { return gcm(key).Seal(nil, nil, plain, nil) }

func open(key, box []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, ErrUnlock
	}
	return gcm(key).Open(nil, nil, box, nil)
}
