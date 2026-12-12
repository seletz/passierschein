package tailnetspike

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// This file models option O3 over a store-and-poll relay (the /inbox model
// that pa plans): each message is sealed and signed end to end. The relay
// stores and forwards opaque envelopes only.

// Envelope is what the relay sees and stores.
type Envelope struct {
	KeyID      string `json:"key_id"`  // fingerprint of the sender signing key
	EphPub     []byte `json:"eph_pub"` // request: ephemeral X25519 key of the VM
	Ciphertext []byte `json:"ct"`
	Sig        []byte `json:"sig"`
}

// SealedRequest is the plaintext inside a request envelope.
type SealedRequest struct {
	RequestID string    `json:"request_id"`
	IssuedAt  time.Time `json:"issued_at"`
	Request   Request   `json:"request"`
}

// SealedResponse is the plaintext inside a response envelope.
type SealedResponse struct {
	RequestID string   `json:"request_id"`
	Response  Response `json:"response"`
}

// KeyID returns a short fingerprint of an ed25519 public key.
func KeyID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

func deriveKey(label string, shared, ephPub, staticPub []byte) []byte {
	h := sha256.New()
	h.Write([]byte(label))
	h.Write(shared)
	h.Write(ephPub)
	h.Write(staticPub)
	return h.Sum(nil)
}

func seal(key, plain, ad []byte) ([]byte, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, plain, ad), nil
}

func open(key, ct, ad []byte) ([]byte, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	if len(ct) < g.NonceSize() {
		return nil, errors.New("short ciphertext")
	}
	return g.Open(nil, ct[:g.NonceSize()], ct[g.NonceSize():], ad)
}

// VMKeys are the keys that live in the VM (enrolled at the daemon).
type VMKeys struct {
	Sign ed25519.PrivateKey
}

// DaemonKeys are the keys of the daemon; the VM pins the public parts.
type DaemonKeys struct {
	Box  *ecdh.PrivateKey
	Sign ed25519.PrivateKey
}

// NewDaemonKeys makes new daemon keys.
func NewDaemonKeys() (DaemonKeys, error) {
	b, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return DaemonKeys{}, err
	}
	_, s, err := ed25519.GenerateKey(rand.Reader)
	return DaemonKeys{Box: b, Sign: s}, err
}

// PendingRequest is held in the VM until the answer comes.
type PendingRequest struct {
	ID  string
	eph *ecdh.PrivateKey
	// daemon static public key that the VM pinned
	daemonBox  []byte
	daemonSign ed25519.PublicKey
}

// SealRequest makes a request envelope in the VM.
func SealRequest(vm VMKeys, daemonBox *ecdh.PublicKey, daemonSign ed25519.PublicKey, req Request, now time.Time) (Envelope, *PendingRequest, error) {
	eph, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return Envelope{}, nil, err
	}
	shared, err := eph.ECDH(daemonBox)
	if err != nil {
		return Envelope{}, nil, err
	}
	idb := make([]byte, 16)
	if _, err := rand.Read(idb); err != nil {
		return Envelope{}, nil, err
	}
	id := hex.EncodeToString(idb)
	plain, err := json.Marshal(SealedRequest{RequestID: id, IssuedAt: now, Request: req})
	if err != nil {
		return Envelope{}, nil, err
	}
	key := deriveKey("a38-spike-req", shared, eph.PublicKey().Bytes(), daemonBox.Bytes())
	kid := KeyID(vm.Sign.Public().(ed25519.PublicKey))
	ct, err := seal(key, plain, []byte(kid))
	if err != nil {
		return Envelope{}, nil, err
	}
	env := Envelope{KeyID: kid, EphPub: eph.PublicKey().Bytes(), Ciphertext: ct}
	env.Sig = ed25519.Sign(vm.Sign, sigInput(env))
	return env, &PendingRequest{ID: id, eph: eph, daemonBox: daemonBox.Bytes(), daemonSign: daemonSign}, nil
}

func sigInput(e Envelope) []byte {
	b := []byte("a38-spike-env\x00" + e.KeyID + "\x00")
	b = append(b, e.EphPub...)
	b = append(b, 0)
	return append(b, e.Ciphertext...)
}

// EnrolledVM is the record that the daemon keeps per VM key in O3.
type EnrolledVM struct {
	World   string
	Project string
	Env     string
	VMName  string
	Pub     ed25519.PublicKey
}

// EnvelopeDaemon opens request envelopes, checks them and answers sealed.
type EnvelopeDaemon struct {
	Keys     DaemonKeys
	Enrolled map[string]EnrolledVM // key id -> record
	MaxAge   time.Duration
	Core     *Daemon

	mu   sync.Mutex
	seen map[string]time.Time
}

// Errors of the envelope check.
var (
	ErrUnknownKey = errors.New("unknown vm key")
	ErrBadSig     = errors.New("bad signature")
	ErrReplay     = errors.New("request id seen before")
	ErrTooOld     = errors.New("request too old")
)

// Handle opens one request envelope and returns a response envelope.
func (d *EnvelopeDaemon) Handle(env Envelope, now time.Time) (Envelope, error) {
	vm, ok := d.Enrolled[env.KeyID]
	if !ok {
		return Envelope{}, ErrUnknownKey
	}
	if !ed25519.Verify(vm.Pub, sigInput(env), env.Sig) {
		return Envelope{}, ErrBadSig
	}
	ephPub, err := ecdh.X25519().NewPublicKey(env.EphPub)
	if err != nil {
		return Envelope{}, err
	}
	shared, err := d.Keys.Box.ECDH(ephPub)
	if err != nil {
		return Envelope{}, err
	}
	key := deriveKey("a38-spike-req", shared, env.EphPub, d.Keys.Box.PublicKey().Bytes())
	plain, err := open(key, env.Ciphertext, []byte(env.KeyID))
	if err != nil {
		return Envelope{}, fmt.Errorf("open: %w", err)
	}
	var sr SealedRequest
	if err := json.Unmarshal(plain, &sr); err != nil {
		return Envelope{}, err
	}
	if now.Sub(sr.IssuedAt) > d.MaxAge || sr.IssuedAt.After(now.Add(time.Minute)) {
		return Envelope{}, ErrTooOld
	}
	d.mu.Lock()
	if d.seen == nil {
		d.seen = map[string]time.Time{}
	}
	if _, dup := d.seen[sr.RequestID]; dup {
		d.mu.Unlock()
		return Envelope{}, ErrReplay
	}
	d.seen[sr.RequestID] = now
	d.mu.Unlock()

	id := Identity{World: vm.World, Project: vm.Project, Env: vm.Env, NodeID: "key:" + env.KeyID, VMName: vm.VMName, Way: "relay"}
	resp := d.Core.handle(id, sr.Request)

	rplain, err := json.Marshal(SealedResponse{RequestID: sr.RequestID, Response: resp})
	if err != nil {
		return Envelope{}, err
	}
	rkey := deriveKey("a38-spike-resp", shared, env.EphPub, d.Keys.Box.PublicKey().Bytes())
	rct, err := seal(rkey, rplain, []byte(sr.RequestID))
	if err != nil {
		return Envelope{}, err
	}
	out := Envelope{KeyID: KeyID(d.Keys.Sign.Public().(ed25519.PublicKey)), Ciphertext: rct}
	out.Sig = ed25519.Sign(d.Keys.Sign, sigInput(out))
	return out, nil
}

// OpenResponse checks and opens a response envelope in the VM.
func (p *PendingRequest) OpenResponse(env Envelope) (Response, error) {
	if env.KeyID != KeyID(p.daemonSign) || !ed25519.Verify(p.daemonSign, sigInput(env), env.Sig) {
		return Response{}, ErrBadSig
	}
	daemonBox, err := ecdh.X25519().NewPublicKey(p.daemonBox)
	if err != nil {
		return Response{}, err
	}
	shared, err := p.eph.ECDH(daemonBox)
	if err != nil {
		return Response{}, err
	}
	key := deriveKey("a38-spike-resp", shared, p.eph.PublicKey().Bytes(), p.daemonBox)
	plain, err := open(key, env.Ciphertext, []byte(p.ID))
	if err != nil {
		return Response{}, fmt.Errorf("open: %w", err)
	}
	var sr SealedResponse
	if err := json.Unmarshal(plain, &sr); err != nil {
		return Response{}, err
	}
	if sr.RequestID != p.ID {
		return Response{}, errors.New("response for another request")
	}
	return sr.Response, nil
}
