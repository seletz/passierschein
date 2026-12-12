package freigabespike

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-webauthn/webauthn/protocol"
)

// Authenticator flags (WebAuthn Level 3, section 6.1).
const (
	flagUP = 0x01
	flagUV = 0x04
	flagBE = 0x08
	flagBS = 0x10
	flagAT = 0x40
)

// softAuth is a software authenticator for the tests. It holds one ES256
// key. It signs whatever challenge and origin the test gives it; it stands
// for a browser plus a platform authenticator.
type softAuth struct {
	t       *testing.T
	key     *ecdsa.PrivateKey
	credID  []byte
	userID  []byte
	rpID    string
	counter uint32
	// flags for the next ceremony; UP and UV by default
	flags byte
	// countStep is added to the counter per assertion; 0 models an
	// authenticator that always sends 0.
	countStep uint32
}

func newSoftAuth(t *testing.T, rpID string) *softAuth {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &softAuth{t: t, key: k, credID: id, rpID: rpID, flags: flagUP | flagUV, countStep: 1}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *softAuth) authData(rpID string, flags byte, attested []byte) []byte {
	h := sha256.Sum256([]byte(rpID))
	out := append([]byte{}, h[:]...)
	out = append(out, flags)
	out = binary.BigEndian.AppendUint32(out, a.counter)
	return append(out, attested...)
}

func (a *softAuth) coseKey() []byte {
	x := a.key.X.FillBytes(make([]byte, 32))
	y := a.key.Y.FillBytes(make([]byte, 32))
	em, _ := cbor.CoreDetEncOptions().EncMode()
	b, err := em.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	if err != nil {
		a.t.Fatal(err)
	}
	return b
}

func clientData(typ string, challenge []byte, origin string) []byte {
	b, _ := json.Marshal(map[string]any{
		"type": typ, "challenge": b64(challenge), "origin": origin, "crossOrigin": false,
	})
	return b
}

// register answers a registration with attestation "none".
func (a *softAuth) register(c *protocol.CredentialCreation, origin string) []byte {
	switch id := c.Response.User.ID.(type) {
	case protocol.URLEncodedBase64:
		a.userID = id
	case []byte:
		a.userID = id
	default:
		a.t.Fatalf("user id type %T", id)
	}
	att := make([]byte, 16) // AAGUID zero, as with attestation "none"
	att = binary.BigEndian.AppendUint16(att, uint16(len(a.credID)))
	att = append(att, a.credID...)
	att = append(att, a.coseKey()...)
	ad := a.authData(a.rpID, a.flags|flagAT, att)
	em, _ := cbor.CoreDetEncOptions().EncMode()
	ao, err := em.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": ad})
	if err != nil {
		a.t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64(clientData("webauthn.create", c.Response.Challenge, origin)),
			"attestationObject": b64(ao),
			"transports":        []string{"internal", "hybrid"},
		},
	})
	return body
}

// assert signs the challenge for the origin.
func (a *softAuth) assert(challenge []byte, origin string) []byte {
	a.counter += a.countStep
	ad := a.authData(a.rpID, a.flags, nil)
	cd := clientData("webauthn.get", challenge, origin)
	cdh := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, ad...), cdh[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64(cd),
			"authenticatorData": b64(ad),
			"signature":         b64(sig),
			"userHandle":        b64(a.userID),
		},
	})
	return body
}
