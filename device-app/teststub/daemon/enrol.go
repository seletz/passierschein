package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// enrolTTL is the time of one enrolment window.
const enrolTTL = 5 * time.Minute

// Errors of the enrolment.
var (
	ErrNoWindow  = errors.New("no open enrolment")
	ErrProof     = errors.New("proof of the code does not match")
	ErrDeviceKey = errors.New("device key is not a P-256 key")
)

type device struct {
	key       []byte // X9.63; opens only with biometry
	plainKey  []byte // X9.63; opens without biometry, signs rejections and fetches
	confirmed bool   // the owner compared the fingerprint at the Mac
}

type window struct {
	code    []byte
	expires time.Time
}

// EnrolPayload is what the QR code at the Mac carries. It does not use the
// network, so the device learns the fingerprint of the daemon from the Mac.
type EnrolPayload struct {
	Version     int    `json:"v"`
	URL         string `json:"url"`
	Code        string `json:"code"`
	Fingerprint string `json:"fingerprint"`
}

// EnrolRequest is sent by the device. The code itself never crosses the
// network: Proof is HMAC-SHA256(code, domain || key || plain key), so a peer
// in the middle cannot put its own key in place of a key of the device.
type EnrolRequest struct {
	Key      []byte `json:"key"`       // X9.63, approval
	PlainKey []byte `json:"plain_key"` // X9.63, rejection and fetch
	Proof    []byte `json:"proof"`
}

// EnrolReceipt is signed by the daemon. The app compares the fingerprint of
// DaemonKey with the QR code and then checks the signature.
type EnrolReceipt struct {
	Version   int    `json:"v"`
	DaemonKey []byte `json:"daemon_key"`
	Key       string `json:"key"`       // fingerprint of the approval key
	PlainKey  string `json:"plain_key"` // fingerprint of the plain key
	DeviceKey string `json:"device"`    // fingerprint of both keys; both screens show it
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// OpenEnrolment opens the window for one device and returns the payload of
// the QR code. It replaces an open window.
func (b *Broker) OpenEnrolment(url string) (EnrolPayload, error) {
	code := make([]byte, 16)
	if _, err := rand.Read(code); err != nil {
		return EnrolPayload{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.window = &window{code: code, expires: b.now().Add(enrolTTL)}
	return EnrolPayload{Version: 1, URL: url, Code: b32.EncodeToString(code), Fingerprint: Fingerprint(b.PublicKey())}, nil
}

// String returns the payload as one line of JSON.
func (p EnrolPayload) String() string {
	s, _ := json.Marshal(p)
	return string(s)
}

// EnrolProof is the proof that the device knows the code. Both keys have the
// fixed length of 65 bytes, so their order is clear.
func EnrolProof(code string, key, plainKey []byte) ([]byte, error) {
	c, err := b32.DecodeString(strings.ToUpper(code))
	if err != nil {
		return nil, err
	}
	m := hmac.New(sha256.New, c)
	m.Write([]byte(EnrolDomain))
	m.Write(key)
	m.Write(plainKey)
	return m.Sum(nil), nil
}

// Enrol stores the key of a device. The device cannot approve anything
// before ConfirmDevice.
func (b *Broker) Enrol(r EnrolRequest) (Signed, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	w := b.window
	if w == nil || !b.now().Before(w.expires) {
		return Signed{}, ErrNoWindow
	}
	want, err := EnrolProof(b32.EncodeToString(w.code), r.Key, r.PlainKey)
	if err != nil {
		return Signed{}, err
	}
	// A caller without the code does not close the window (gap G82).
	if !hmac.Equal(want, r.Proof) {
		return Signed{}, ErrProof
	}
	b.window = nil // the right proof uses up the code
	for _, k := range [][]byte{r.Key, r.PlainKey} {
		if _, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), k); err != nil {
			return Signed{}, ErrDeviceKey
		}
	}
	if bytes.Equal(r.Key, r.PlainKey) {
		return Signed{}, ErrDeviceKey
	}
	fp := DeviceFingerprint(r.Key, r.PlainKey)
	if b.devices[fp] == nil {
		b.devices[fp] = &device{key: bytes.Clone(r.Key), plainKey: bytes.Clone(r.PlainKey)}
	}
	return SignWith(b.key, EnrolDomain, EnrolReceipt{Version: 1, DaemonKey: b.PublicKey(),
		Key: Fingerprint(r.Key), PlainKey: Fingerprint(r.PlainKey), DeviceKey: fp})
}

// ConfirmDevice stands for the last step of the enrolment: the owner
// compared the fingerprint and confirmed it at the Mac with Touch ID.
func (b *Broker) ConfirmDevice(fp string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.devices[fp]
	if d == nil {
		return ErrUnknownDevice
	}
	d.confirmed = true
	return nil
}
