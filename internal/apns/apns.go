// Package apns sends the notice "a request waits" to a device of the human,
// directly to the push service of Apple (F37, D110).
//
// The notice holds the key of a text, the number of the waiting requests and
// one name: the world or the project (D111, D135). It holds no VM, reference,
// vault, command, environment, reason, session or ID. The text itself is in the
// app. Apple reads the notice (RI30). It also sees the time, the device, the
// public address of the Mac and the end of the deadline.
package apns

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/token"
)

// address is the push service of Apple. It is fixed: no device and no
// configuration names another one (D110).
const address = "https://api.push.apple.com"

// The keys of the two texts in the app. The service does not know plural forms,
// so the daemon selects the text. Both texts get the same arguments: the number
// and the name.
const (
	TextKeyOne  = "REQUEST_WAITS"
	TextKeyMany = "REQUESTS_WAIT"
)

// payload is the complete content of a notice. It has no sound and no button
// (D111).
type payload struct {
	APS struct {
		Alert struct {
			Key  string   `json:"loc-key"`
			Args []string `json:"loc-args"`
		} `json:"alert"`
	} `json:"aps"`
}

func payloadOf(n device.Notice) ([]byte, error) {
	var p payload
	p.APS.Alert.Key = TextKeyOne
	if n.Waiting > 1 {
		p.APS.Alert.Key = TextKeyMany
	}
	p.APS.Alert.Args = []string{strconv.Itoa(n.Waiting), n.Name}
	return json.Marshal(p)
}

const (
	// sendTimeout limits one notice.
	sendTimeout = 10 * time.Second
	// senderLifetime is the time that the daemon uses one sender token. The
	// service accepts it for one hour and refuses too many new ones.
	senderLifetime = 45 * time.Minute
)

// Options holds the identity of the sender.
type Options struct {
	// Key is the APNs key, a P-256 key. Where the daemon keeps it is open
	// (G68).
	Key *ecdsa.PrivateKey
	// KeyID, TeamID and Topic name the key, the developer team and the app.
	KeyID, TeamID, Topic string
	// Clock is the time source. Nil means the system clock.
	Clock clock.Clock
}

// Client sends notices. It is safe for concurrent use.
type Client struct {
	opts Options
	url  string // a test replaces it
	http *http.Client

	mu     sync.Mutex
	sender string // the signed token of the sender
	signed time.Time
}

// New returns a client. It opens no connection.
func New(o Options) (*Client, error) {
	if o.Key == nil || o.Key.Curve != elliptic.P256() || o.KeyID == "" || o.TeamID == "" || o.Topic == "" {
		return nil, errors.New("apns: the key, its ID, the team and the topic are necessary")
	}
	if o.Clock == nil {
		o.Clock = clock.System{}
	}
	return &Client{opts: o, url: address, http: &http.Client{
		// No proxy and no redirect: no other service sees the notice.
		Transport:     &http.Transport{ForceAttemptHTTP2: true, IdleConnTimeout: time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// Notify sends the notice to one device. The service drops it at the deadline
// of the request. No error holds the device token or the key.
func (c *Client) Notify(ctx context.Context, to token.Token, n device.Notice) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	body, err := payloadOf(n)
	if err != nil {
		return errors.New("apns: cannot write the notice")
	}
	sender, err := c.senderToken()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/3/device/"+url.PathEscape(to.Reveal()), bytes.NewReader(body))
	if err != nil {
		return errors.New("apns: the device token is not valid")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "bearer "+sender)
	req.Header.Set("Apns-Topic", c.opts.Topic)
	req.Header.Set("Apns-Push-Type", "alert")
	req.Header.Set("Apns-Priority", "10")
	req.Header.Set("Apns-Expiration", strconv.FormatInt(n.Expires.Unix(), 10))
	res, err := c.http.Do(req)
	if err != nil {
		// The error of net/http holds the address with the device token.
		if u, ok := errors.AsType[*url.Error](err); ok {
			err = u.Err
		}
		return fmt.Errorf("apns: no answer of the push service: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("apns: the push service answers with the status %d", res.StatusCode)
	}
	return nil
}

// senderToken returns the signed token of the sender (JWT, ES256).
func (c *Client) senderToken() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.opts.Clock.Now()
	if c.sender != "" && !clock.Passed(now, c.signed.Add(senderLifetime)) {
		return c.sender, nil
	}
	head, err := json.Marshal(map[string]string{"alg": "ES256", "kid": c.opts.KeyID})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"iss": c.opts.TeamID, "iat": now.Unix()})
	if err != nil {
		return "", err
	}
	b64 := base64.RawURLEncoding
	text := b64.EncodeToString(head) + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(text))
	r, s, err := ecdsa.Sign(rand.Reader, c.opts.Key, sum[:])
	if err != nil {
		return "", errors.New("apns: cannot sign the token of the sender")
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	c.sender, c.signed = text+"."+b64.EncodeToString(sig), now
	return c.sender, nil
}
