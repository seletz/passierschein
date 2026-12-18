package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync/atomic"
)

// sessionID is the ID of the fake session.
const sessionID = "AAAAAAAAAAAAAAAAAAAAAAAAAA"

var (
	b64 = base64.RawURLEncoding
	// groupN is the prime of the 4096 bit group of RFC 3526.
	groupN, _ = new(big.Int).SetString(prime, 16)
	groupG    = big.NewInt(5)
	// srpX of the synthetic token is 1, so the verifier is g^1.
	verifier = groupG
)

// Faults of the fake server.
const (
	faultNone    = ""
	faultRequest = "request" // the network is gone
	faultRefresh = "refresh" // the session ended, and the network is gone in the sign-in
	faultHang    = "hang"    // the session ended, and the sign-in gets no answer
	faultKeysets = "keysets" // the network is gone while the core loads the keysets
)

// server is a http.RoundTripper that plays the sign-in of 1Password inside
// the process. It opens no socket.
type server struct {
	fault string
	key   []byte // session key
	a     *big.Int
	// hangNext makes the next request wait for the end of its context.
	hangNext atomic.Bool
	// hangAll makes each request wait for the end of its context.
	hangAll atomic.Bool
}

func hash(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

func pad(x *big.Int) []byte { return x.FillBytes(make([]byte, 512)) }

func num(b []byte) *big.Int { return new(big.Int).SetBytes(b) }

var errNoNetwork = errors.New("dial tcp: lookup beispiel.1password.com: no such host")

func (s *server) RoundTrip(req *http.Request) (*http.Response, error) {
	// A real transport sends no request after the end of the context.
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
	}
	path := req.URL.Path
	if s.hangAll.Load() || s.hangNext.CompareAndSwap(true, false) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	auth, keysets := strings.Contains(path, "/auth"), strings.HasSuffix(path, "/keysets")
	switch {
	case s.fault == faultRequest, s.fault == faultRefresh && auth, s.fault == faultKeysets && keysets:
		return nil, errNoNetwork
	case s.fault == faultHang && auth:
		<-req.Context().Done()
		return nil, req.Context().Err()
	case (s.fault == faultRefresh || s.fault == faultHang) && !auth:
		return answer(req, http.StatusUnauthorized, []byte("{}")), nil
	}
	return answer(req, http.StatusOK, s.reply(path, body)), nil
}

func answer(req *http.Request, status int, body []byte) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(bytes.NewReader(body)), Request: req}
}

func (s *server) reply(path string, body []byte) []byte {
	switch {
	case strings.HasSuffix(path, "/auth/start"):
		return marshal(map[string]any{"status": "ok", "sessionID": sessionID, "accountKeyFormat": "A3", "accountKeyUuid": "222222", "userAuth": userAuth()})
	case strings.HasSuffix(path, "/auth"):
		return s.keyExchange(body)
	case strings.HasSuffix(path, "/auth/confirm-key"):
		var in struct {
			ClientVerifyHash string `json:"clientVerifyHash"`
		}
		_ = json.Unmarshal(body, &in)
		m1, _ := b64.DecodeString(in.ClientVerifyHash)
		return marshal(map[string]string{"serverVerifyHash": b64.EncodeToString(hash(s.a.Bytes(), m1, s.key))})
	case strings.HasSuffix(path, "/auth/complete"):
		return s.seal(map[string]any{"userUuid": strings.Repeat("B", 26)})
	case strings.HasSuffix(path, "/vaults"):
		return s.seal([]any{})
	}
	return s.seal(map[string]any{"keysets": []any{}})
}

// keyExchange is the server side of SRP: k = H(N | pad(g)),
// u = H(pad(A) | pad(B)), K = H(hex(S)).
func (s *server) keyExchange(body []byte) []byte {
	var in struct {
		UserA string `json:"userA"`
	}
	_ = json.Unmarshal(body, &in)
	s.a, _ = new(big.Int).SetString(in.UserA, 16)
	secret := num(hash([]byte("beispiel")))
	pub := new(big.Int).Exp(groupG, secret, groupN)
	pub.Add(pub, new(big.Int).Mul(num(hash(pad(groupN), pad(groupG))), verifier)).Mod(pub, groupN)
	shared := new(big.Int).Exp(verifier, num(hash(pad(s.a), pad(pub))), groupN)
	shared.Mul(shared, s.a).Mod(shared, groupN).Exp(shared, secret, groupN)
	s.key = hash([]byte(shared.Text(16)))
	return marshal(map[string]string{"userB": pub.Text(16)})
}

// seal encrypts an answer with the session key.
func (s *server) seal(v any) []byte {
	block, _ := aes.NewCipher(s.key)
	gcm, _ := cipher.NewGCM(block)
	iv := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(iv)
	return marshal(map[string]string{"kid": sessionID, "enc": "A256GCM", "cty": "b5+jwk+json",
		"iv": b64.EncodeToString(iv), "data": b64.EncodeToString(gcm.Seal(nil, iv, marshal(v), nil))})
}

func marshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func userAuth() map[string]any {
	return map[string]any{"method": "SRPg-4096", "alg": "PBES2g-HS256", "iterations": 650000, "salt": b64.EncodeToString(make([]byte, 16))}
}

// syntheticToken returns a token in the form of a service account token. All
// parts are zeros or repeated characters. It belongs to no account.
func syntheticToken() string { return syntheticTokenFor("beispiel.1password.com") }

func syntheticTokenFor(host string) string {
	return "ops_" + b64.EncodeToString(marshal(map[string]any{
		"signInAddress":  host,
		"userAuth":       userAuth(),
		"email":          "beispiel@1passwordserviceaccounts.com",
		"srpX":           strings.Repeat("0", 63) + "1",
		"muk":            map[string]any{"alg": "A256GCM", "ext": true, "k": b64.EncodeToString(make([]byte, 32)), "key_ops": []string{"encrypt", "decrypt"}, "kty": "oct", "kid": "mp"},
		"secretKey":      "A3-222222-222222-22222-22222-22222-22222",
		"throttleSecret": map[string]any{"seed": strings.Repeat("2", 64), "uuid": strings.Repeat("A", 26)},
		"deviceUuid":     strings.Repeat("a", 26),
	}))
}
