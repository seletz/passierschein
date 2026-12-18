package device

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
)

// The domains separate the signatures from each other: a signature for one
// use is never valid for another use (D123).
const (
	// DomainOffer: the daemon signs a request for one device.
	DomainOffer = "a38-offer-v1\n"
	// DomainApproval: the device approves, with the key with biometry.
	DomainApproval = "a38-approval-v1\n"
	// DomainReject: the device rejects, with the key without biometry.
	DomainReject = "a38-reject-v1\n"
	// DomainFetch: the device fetches, with the key without biometry.
	DomainFetch = "a38-fetch-v1\n"
	// DomainEnrol: the proof of the code and the receipt of the daemon.
	DomainEnrol = "a38-enrol-v1\n"
)

// Signed is a message with a signature over the domain and the exact bytes
// of Payload. The receiver checks the bytes that it received and never
// encodes them again: Go and Swift write the same JSON differently (D107).
type Signed struct {
	// Payload is the JSON text of the message.
	Payload []byte `json:"payload"`
	// Signature is ECDSA P-256 over SHA-256 in ASN.1 DER form, the form of
	// the Secure Enclave.
	Signature []byte `json:"signature"`
}

// Sign signs the message v for the domain.
func Sign(key *ecdsa.PrivateKey, domain string, v any) (Signed, error) {
	p, err := json.Marshal(v)
	if err != nil {
		return Signed{}, err
	}
	sig, err := ecdsa.SignASN1(rand.Reader, key, digest(domain, p))
	if err != nil {
		return Signed{}, err
	}
	return Signed{Payload: p, Signature: sig}, nil
}

// Verify checks the signature with a public key in X9.63 form.
func Verify(x963 []byte, domain string, s Signed) error {
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), x963)
	if err != nil || !ecdsa.VerifyASN1(pub, digest(domain, s.Payload), s.Signature) {
		return ErrSignature
	}
	return nil
}

func digest(domain string, payload []byte) []byte {
	s := sha256.Sum256(append([]byte(domain), payload...))
	return s[:]
}

// Fingerprint names one public key in X9.63 form: the first 16 bytes of its
// SHA-256, as lower-case hex.
func Fingerprint(x963 []byte) string {
	s := sha256.Sum256(x963)
	return hex.EncodeToString(s[:16])
}

// DeviceFingerprint names a device. It covers both public keys, so the
// human compares both with one text (D123). Both keys have the fixed length
// of 65 bytes, so their order is clear.
func DeviceFingerprint(key, plainKey []byte) string {
	return Fingerprint(append(bytes.Clone(key), plainKey...))
}

// strictJSON decodes exactly one object without an unknown field.
func strictJSON(p []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(p))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return ErrFormat
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrFormat
	}
	return nil
}
