package appspike

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var b64 = base64.RawURLEncoding

// Subscription is what PushManager.subscribe gives to the page.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// recordSize is the record size in the header of RFC 8188.
const recordSize = 4096

// Encrypt encrypts msg for the subscription: RFC 8291 with aes128gcm. The
// plaintext is padded to padTo bytes, so each message has the same length.
func Encrypt(uaPublic, auth, msg []byte, padTo int) ([]byte, error) {
	eph, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return encrypt(uaPublic, auth, msg, padTo, eph, salt)
}

func encrypt(uaPublic, auth, msg []byte, padTo int, eph *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(msg) > padTo || padTo+1+16 > recordSize {
		return nil, errors.New("message does not fit the padded size")
	}
	ua, err := ecdh.P256().NewPublicKey(uaPublic)
	if err != nil {
		return nil, err
	}
	gcm, nonce, err := recordCipher(eph, ua, uaPublic, eph.PublicKey().Bytes(), auth, salt)
	if err != nil {
		return nil, err
	}
	// The delimiter 0x02 marks the last record; zeros after it are padding.
	plain := make([]byte, padTo+1)
	copy(plain, msg)
	plain[len(msg)] = 2
	head := append([]byte{}, salt...)
	head = binary.BigEndian.AppendUint32(head, recordSize)
	head = append(head, byte(len(eph.PublicKey().Bytes())))
	head = append(head, eph.PublicKey().Bytes()...)
	return gcm.Seal(head, nonce, plain, nil), nil
}

// recordCipher derives the content key and the nonce (RFC 8291, 3.4).
func recordCipher(priv *ecdh.PrivateKey, peer *ecdh.PublicKey, uaPub, asPub, auth, salt []byte) (cipher.AEAD, []byte, error) {
	secret, err := priv.ECDH(peer)
	if err != nil {
		return nil, nil, err
	}
	info := "WebPush: info\x00" + string(uaPub) + string(asPub)
	ikm, err := hkdf.Key(sha256.New, secret, auth, info, 32)
	if err != nil {
		return nil, nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, err
	}
	blk, err := aes.NewCipher(cek)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(blk)
	return gcm, nonce, err
}

// jwt signs an ES256 token with the raw 64 byte signature of RFC 7518.
func jwt(key *ecdsa.PrivateKey, header, claims map[string]any) (string, error) {
	h, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	in := b64.EncodeToString(h) + "." + b64.EncodeToString(c)
	d := sha256.Sum256([]byte(in))
	r, s, err := ecdsa.Sign(rand.Reader, key, d[:])
	if err != nil {
		return "", err
	}
	raw := make([]byte, 64)
	r.FillBytes(raw[:32])
	s.FillBytes(raw[32:])
	return in + "." + b64.EncodeToString(raw), nil
}

// ErrEndpoint reports an endpoint outside the allowed push services.
var ErrEndpoint = errors.New("push endpoint not allowed")

// CheckEndpoint allows only https URLs on a host below one of the suffixes.
// The endpoint comes from the device, so the daemon must not post to any
// address it gets.
func CheckEndpoint(raw string, suffixes []string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return nil, ErrEndpoint
	}
	for _, s := range suffixes {
		if strings.HasSuffix(u.Hostname(), s) {
			return u, nil
		}
	}
	return nil, ErrEndpoint
}

// NoticeSize is the fixed plaintext size of a notice before encryption.
const NoticeSize = 256

// Notice returns the fixed declarative push message. It names no request,
// no world and no reference. open is the start page of the app.
func Notice(open string) []byte {
	b, _ := json.Marshal(map[string]any{
		"web_push": 8030,
		"notification": map[string]any{
			"title":    "Passierschein",
			"body":     "Eine Anfrage wartet.",
			"navigate": open,
		},
	})
	return b
}

// WebPusher sends notices over Web Push.
type WebPusher struct {
	Client  *http.Client
	VAPID   *ecdsa.PrivateKey
	Subject string // neutral https URL, no mail address
	Allowed []string
	Now     func() time.Time
}

// Send sends msg to sub. ttl is the rest of the deadline of the request:
// the push service drops the notice after it.
func (p WebPusher) Send(ctx context.Context, sub Subscription, msg []byte, ttl time.Duration) (int, error) {
	u, err := CheckEndpoint(sub.Endpoint, p.Allowed)
	if err != nil {
		return 0, err
	}
	ua, err := b64.DecodeString(sub.Keys.P256dh)
	if err != nil {
		return 0, err
	}
	auth, err := b64.DecodeString(sub.Keys.Auth)
	if err != nil {
		return 0, err
	}
	body, err := Encrypt(ua, auth, msg, NoticeSize)
	if err != nil {
		return 0, err
	}
	tok, err := jwt(p.VAPID, map[string]any{"typ": "JWT", "alg": "ES256"}, map[string]any{
		"aud": "https://" + u.Host, "exp": p.Now().Add(time.Hour).Unix(), "sub": p.Subject,
	})
	if err != nil {
		return 0, err
	}
	pub, err := p.VAPID.PublicKey.Bytes()
	if err != nil {
		return 0, err
	}
	return post(ctx, p.Client, u.String(), body, http.Header{
		"Authorization":    {"vapid t=" + tok + ", k=" + b64.EncodeToString(pub)},
		"Content-Encoding": {"aes128gcm"},
		"Content-Type":     {"application/octet-stream"},
		"Ttl":              {strconv.Itoa(int(ttl.Seconds()))},
		"Urgency":          {"high"},
	})
}

// APNSPusher sends notices over APNs.
type APNSPusher struct {
	Client *http.Client
	Key    *ecdsa.PrivateKey
	Base   string // https://api.push.apple.com in a product
	KeyID  string
	TeamID string
	Topic  string // bundle ID
	Now    func() time.Time
}

// APNSNotice is the fixed payload. The text lives in the app (loc-key).
// Apple can read this payload.
const APNSNotice = `{"aps":{"alert":{"loc-key":"REQUEST_WAITS"},"sound":"default","interruption-level":"time-sensitive"}}`

// Send sends the fixed notice to one device token.
func (p APNSPusher) Send(ctx context.Context, token string, ttl time.Duration) (int, error) {
	tok, err := jwt(p.Key, map[string]any{"alg": "ES256", "kid": p.KeyID},
		map[string]any{"iss": p.TeamID, "iat": p.Now().Unix()})
	if err != nil {
		return 0, err
	}
	return post(ctx, p.Client, p.Base+"/3/device/"+token, []byte(APNSNotice), http.Header{
		"Authorization":   {"bearer " + tok},
		"Apns-Topic":      {p.Topic},
		"Apns-Push-Type":  {"alert"},
		"Apns-Priority":   {"10"},
		"Apns-Expiration": {strconv.FormatInt(p.Now().Add(ttl).Unix(), 10)},
	})
}

func post(ctx context.Context, c *http.Client, u string, body []byte, h http.Header) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header = h
	// An empty value stops net/http from sending its own User-Agent.
	req.Header["User-Agent"] = []string{""}
	cl := *c
	cl.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cl.Do(req)
	if err != nil {
		// The error of net/http names the URL. The endpoint is a bearer
		// secret (RFC 8030, 8.3), so it must not reach a log.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, fmt.Errorf("push: %w", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
