package linuxdaemon

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hpke"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

const (
	vault     = "beispiel.app.k8s-dev"
	ref       = "datenbank-dev/password"
	testToken = "ops_beispiel_kein_token"
)

// phone plays the app. Its keys are in software; on a real device they are
// in the Secure Enclave.
type phone struct {
	sign  *ecdsa.PrivateKey
	agree *ecdh.PrivateKey
}

func newPhone(t *testing.T) phone {
	t.Helper()
	s, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return phone{s, a}
}

func (p phone) device() Device { return Device{Sign: &p.sign.PublicKey, Agree: p.agree.PublicKey()} }
func (p phone) fp() string     { return Fingerprint(p.device()) }

func (p phone) signs(domain, purpose, nonce string) []byte {
	sig, err := ecdsa.SignASN1(rand.Reader, p.sign, digest(domain, purpose, nonce))
	if err != nil {
		panic(err)
	}
	return sig
}

// admin is an admin act with the signature of the phone.
func (p phone) admin(d *Daemon, act string) By {
	n := d.Nonce(act)
	return By{Device: p.fp(), Nonce: n, Sig: p.signs(domainAdmin, act, n)}
}

// unlock opens the wrapped key and seals it for this run of the daemon.
func (p phone) unlock(o UnlockOffer) ([]byte, error) {
	k, err := hpke.NewDHKEMPrivateKey(p.agree)
	if err != nil {
		return nil, err
	}
	key, err := hpke.Open(k, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(infoWrap), o.Wrapped)
	if err != nil {
		return nil, err
	}
	pub, err := hpke.DHKEM(ecdh.P256()).NewPublicKey(o.Session)
	if err != nil {
		return nil, err
	}
	return hpke.Seal(pub, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(infoUnlock+string(o.Session)), key)
}

func want(t *testing.T, what string, got, wantErr error) {
	t.Helper()
	if !errors.Is(got, wantErr) {
		t.Fatalf("%s: got %v, want %v", what, got, wantErr)
	}
	t.Logf("measured: %s: %v", what, got)
}

func enrol(t *testing.T, d *Daemon, by func(act string) By, p phone) {
	t.Helper()
	code, err := d.OpenEnrolment(by("enrol"))
	if err != nil {
		t.Fatal(err)
	}
	fp, err := d.Register(code, p.device())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Confirm(by("confirm "+fp), fp); err != nil {
		t.Fatal(err)
	}
}

func console(string) By { return By{Console: true} }

// approve runs one request with the approval of the phone.
func approve(d *Daemon, p phone) error {
	n, err := d.Request(vault, ref)
	if err != nil {
		return err
	}
	return d.Decide(p.fp(), vault, ref, n, p.signs(domainApprove, "approve "+vault+"/"+ref, n))
}

func TestStartIsLockedUntilStdin(t *testing.T) {
	d, p := New(map[string][]byte{}, map[string]*Device{}, vault), newPhone(t)
	enrol(t, d, console, p)
	want(t, "request before the token", approve(d, p), ErrLocked)
	_, err := d.Request("anderer.vault", ref)
	want(t, "request for a vault of the other daemon", err, ErrNotAllowed)
	if err := d.UnlockStdin(strings.NewReader(testToken + "\n")); err != nil {
		t.Fatal(err)
	}
	want(t, "request after the token, approved on the device", approve(d, p), nil)
	if len(d.Disk) != 0 {
		t.Fatal("the token entry wrote to the disk")
	}
	d = New(d.Disk, d.devices, vault)
	want(t, "request after a restart", approve(d, p), ErrLocked)
}

func TestDeviceUnlocksAfterRestart(t *testing.T) {
	disk := map[string][]byte{}
	d, p, lost := New(disk, map[string]*Device{}, vault), newPhone(t), newPhone(t)
	enrol(t, d, console, p)
	enrol(t, d, console, lost)
	if err := d.UnlockStdin(strings.NewReader(testToken)); err != nil {
		t.Fatal(err)
	}
	if err := d.Seal(); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(disk["token.sealed"], []byte(testToken)) {
		t.Fatal("the disk holds the token in clear")
	}

	d = New(disk, d.devices, vault)
	offer, err := d.OfferUnlock(p.fp())
	if err != nil {
		t.Fatal(err)
	}
	s, _ := d.sealed()
	if bytes.Contains(offer.Wrapped, s.Box) {
		t.Fatal("the offer holds the encrypted token")
	}
	answer, err := p.unlock(offer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newPhone(t).unlock(offer); err == nil {
		t.Fatal("a foreign device opened the offer")
	}
	if bytes.Contains(answer, []byte(testToken)) {
		t.Fatal("the answer holds the token")
	}
	want(t, "unlock by the device", d.Unlock(answer), nil)
	want(t, "request after the unlock", approve(d, p), nil)

	lostOffer, err := d.OfferUnlock(lost.fp())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Remove(By{Console: true}, lost.fp()); err != nil {
		t.Fatal(err)
	}
	d = New(disk, d.devices, vault)
	want(t, "replay of the answer after a restart", d.Unlock(answer), ErrUnlock)
	_, err = d.OfferUnlock(lost.fp())
	want(t, "offer for the removed device", err, ErrUnlock)
	lostOffer.Session = d.session.PublicKey().Bytes()
	old, err := lost.unlock(lostOffer)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "unlock with the old key of the removed device", d.Unlock(old), ErrUnlock)
}

func TestEnrolmentWithoutMac(t *testing.T) {
	d, first, second := New(map[string][]byte{}, map[string]*Device{}, vault), newPhone(t), newPhone(t)
	_ = d.UnlockStdin(strings.NewReader(testToken))
	want(t, "request without a device", approve(d, first), ErrNoDevice)
	_, err := d.OpenEnrolment(By{})
	want(t, "open the window over the network", err, ErrConsole)
	code, _ := d.OpenEnrolment(By{Console: true})
	_, err = d.Register("falsch", first.device())
	want(t, "wrong code", err, ErrCode)
	_, err = d.Register(code, first.device())
	want(t, "right code after a wrong code", err, ErrCode)

	code, _ = d.OpenEnrolment(By{Console: true})
	fp, err := d.Register(code, first.device())
	if err != nil {
		t.Fatal(err)
	}
	want(t, "approval by an unconfirmed device", approve(d, first), ErrNoDevice)
	want(t, "device confirms itself", d.Confirm(first.admin(d, "confirm "+fp), fp), ErrSignature)
	want(t, "console confirms the first device", d.Confirm(By{Console: true}, fp), nil)
	enrol(t, d, func(act string) By { return first.admin(d, act) }, second)
	want(t, "approval by the second device, confirmed by the first", approve(d, second), nil)

	n, _ := d.Request(vault, ref)
	asAdmin := By{Device: first.fp(), Nonce: n, Sig: first.signs(domainApprove, "approve "+vault+"/"+ref, n)}
	want(t, "approval signature used for an admin act", d.Remove(asAdmin, second.fp()), ErrSignature)
}

func TestLossOfADevice(t *testing.T) {
	d, lost, other := New(map[string][]byte{}, map[string]*Device{}, vault), newPhone(t), newPhone(t)
	_ = d.UnlockStdin(strings.NewReader(testToken))
	enrol(t, d, console, lost)
	enrol(t, d, console, other)
	n, _ := d.Request(vault, ref)
	want(t, "other device removes the lost device", d.Remove(other.admin(d, "remove "+lost.fp()), lost.fp()), nil)
	want(t, "open request, signed by the removed device",
		d.Decide(lost.fp(), vault, ref, n, lost.signs(domainApprove, "approve "+vault+"/"+ref, n)), ErrSignature)
	want(t, "same request, signed by the other device",
		d.Decide(other.fp(), vault, ref, n, other.signs(domainApprove, "approve "+vault+"/"+ref, n)), nil)
	want(t, "console removes the last device", d.Remove(By{Console: true}, other.fp()), nil)
	want(t, "request without a device", approve(d, other), ErrNoDevice)
}
