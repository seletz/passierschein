// Package daemon is the daemon side for the tests of the device app. It
// started as a copy of the stub of the prototype (spikes/geraete-app) and
// follows the design where the prototype does not (D106, D123). Issue 223
// replaces it by the real daemon.
//
// The code is not production code. It uses only the standard library and
// invented data. The signature scheme (Signed, the domains, the checks of
// Decide) is a copy of spikes/app-auf-geraet of report 81, extended by the
// enrolment, the command of the exec way and the lifetime.
package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Domains separate the signatures from each other and from any other use of
// the keys.
const (
	OfferDomain    = "a38-offer-v1\n"
	DecisionDomain = "a38-approval-v1\n"
	RejectDomain   = "a38-reject-v1\n"
	FetchDomain    = "a38-fetch-v1\n"
	EnrolDomain    = "a38-enrol-v1\n"
)

// Signed is a message with a signature over the domain and the exact bytes
// of Payload. The receiver checks the bytes it got, so Go and Swift need no
// common canonical JSON.
type Signed struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"` // ASN.1 DER, as derRepresentation of CryptoKit
}

// Fingerprint names a public key in X9.63 form: SHA-256, first 16 bytes.
func Fingerprint(x963 []byte) string {
	s := sha256.Sum256(x963)
	return hex.EncodeToString(s[:16])
}

// DeviceFingerprint names a device. It covers both public keys. Each has the
// fixed length of 65 bytes, so their order is clear.
func DeviceFingerprint(key, plainKey []byte) string {
	return Fingerprint(append(bytes.Clone(key), plainKey...))
}

// HashOffer is the hash of the shown facts: SHA-256 over the offer bytes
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
