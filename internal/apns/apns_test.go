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
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/device/devicetest"
	"github.com/seletz/passierschein/internal/session"
	"github.com/seletz/passierschein/internal/token"
)

// deviceToken is an invented device token.
const deviceToken = "a38a38a38a38"

type received struct {
	path   string
	header http.Header
	body   string
}

// service stands for the push service. It listens on 127.0.0.1.
type service struct {
	*httptest.Server
	got    chan received
	status int
}

func newService(t *testing.T, status int) *service {
	t.Helper()
	s := &service{got: make(chan received, 10), status: status}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.got <- received{r.URL.Path, r.Header.Clone(), string(b)}
		if s.status == http.StatusFound {
			w.Header().Set("Location", "/other")
		}
		w.WriteHeader(s.status)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *service) wait(t *testing.T) received {
	t.Helper()
	select {
	case r := <-s.got:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("no notice")
		return received{}
	}
}

func newClient(t *testing.T, url string, clk clock.Clock) *Client {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(Options{Key: key, KeyID: "BEISPIEL01", TeamID: "BEISPIEL02", Topic: "com.example.beispiel", Clock: clk})
	if err != nil {
		t.Fatal(err)
	}
	if c.url != "https://api.push.apple.com" {
		t.Errorf("address = %q", c.url)
	}
	c.url = url
	return c
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func request(world, vm, project, item string, n int) approval.Request {
	r := approval.Request{Version: approval.Version, Type: approval.TypeRequest, RequestID: "approval-" + world,
		Verified: session.Facts{SessionID: "s-" + session.ID(world), Origin: session.OriginVM, World: world, VMName: vm, Project: project, NodeID: "nVM" + world},
		Claims:   session.Claims{SessionName: "sitzung-" + world, Task: "aufgabe-" + world, Reason: "grund-" + world},
		Grant:    approval.GrantProposal{TTLSeconds: 900}}
	for i := range n {
		r.Credentials = append(r.Credentials, approval.Credential{ID: "c" + strconv.Itoa(i+1), Vault: "beispiel.app.k8s-dev", Title: item, Field: "password", Environment: config.EnvDev})
	}
	return r
}

// T73 (steps 1 to 4), D110, D111, D135: the notice holds the key of the text,
// the number and the world or the project, and nothing else of the request.
func TestNoticeNamesOnlyWorldOrProject(t *testing.T) {
	local := request("welt-b", "vm-anders", "anderesprojekt", "objektspeicher-dev", 3)
	local.Verified = session.Facts{SessionID: "s-lokal", Origin: session.OriginLocal, Project: "anderesprojekt", Cwd: "/srv/beispiel", Process: "beispiel-prozess"}
	odd := local
	odd.Verified.Project = "\u202e" + strings.Repeat("\"x", 40)
	for name, tt := range map[string]struct {
		req     approval.Request
		waiting int
		body    string
		hidden  []string
	}{
		"one request of a world": {request("welt-a", "vm-beispiel", "beispielprojekt", "datenbank-dev", 1), 1,
			`{"aps":{"alert":{"loc-key":"REQUEST_WAITS","loc-args":["1","welt-a"]}}}`, []string{"beispielprojekt"}},
		"three requests, local": {local, 3,
			`{"aps":{"alert":{"loc-key":"REQUESTS_WAIT","loc-args":["3","anderesprojekt"]}}}`, nil},
		"a long name": {odd, 1,
			`{"aps":{"alert":{"loc-key":"REQUEST_WAITS","loc-args":["1","` + strings.Repeat(`\"x`, 32) + `"]}}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newService(t, http.StatusOK)
			clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
			desk, phone := newDesk(t, newClient(t, srv.URL, clk), clk, slog.New(slog.DiscardHandler), func(o *device.Options) {
				o.Waiting = func() int { return tt.waiting }
			})
			deadline := clk.Now().Add(2 * time.Minute)
			ticket := desk.Open(tt.req, deadline)
			got := srv.wait(t)
			ticket.Close(device.ErrDecided)
			if got.body != tt.body {
				t.Errorf("body = %s, want %s", got.body, tt.body)
			}
			if e := got.header.Get("Apns-Expiration"); e != strconv.FormatInt(deadline.Unix(), 10) {
				t.Errorf("Apns-Expiration = %q", e)
			}
			if got.path != "/3/device/"+deviceToken {
				t.Errorf("path = %q", got.path)
			}
			all := strings.ToLower(fmt.Sprint(got))
			v, c := tt.req.Verified, tt.req.Claims
			hidden := append(tt.hidden, v.VMName, v.NodeID, v.Cwd, v.Process, string(v.SessionID), tt.req.RequestID, c.SessionName, c.Task, c.Reason,
				tt.req.Credentials[0].Vault, tt.req.Credentials[0].Title, phone.NodeID, "geraet-beispiel", phone.Fingerprint(), "a38-freigabe")
			for _, name := range hidden {
				if name != "" && strings.Contains(all, strings.ToLower(name)) {
					t.Errorf("the notice holds %q", name)
				}
			}
		})
	}
}

func newDesk(t *testing.T, c *Client, clk clock.Clock, log *slog.Logger, change ...func(*device.Options)) (*device.Desk, *devicetest.Device) {
	t.Helper()
	phone := devicetest.New(t, "nGeraet")
	path := filepath.Join(t.TempDir(), "push-tokens.json")
	if err := device.SavePushTokens(path, map[string]string{phone.Fingerprint(): deviceToken}); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o := device.Options{Key: key, Devices: []config.Device{phone.Entry("geraet-beispiel")},
		Store: config.NewFile("", nil), URL: func(context.Context) string { return "" }, Record: func(audit.Event) error { return nil },
		Clock: clk, Logger: log, Notifier: c, Locked: func() bool { return true }, PushTokens: path}
	for _, c := range change {
		c(&o)
	}
	d, err := device.New(o)
	if err != nil {
		t.Fatal(err)
	}
	return d, phone
}

// T73 (step 5), D110: a failure of the push service changes nothing for the
// request, and the log holds neither the device token nor a key.
func TestNoticeFailure(t *testing.T) {
	down := newService(t, http.StatusOK)
	down.Close()
	for name, srv := range map[string]*service{"refused": newService(t, http.StatusForbidden), "redirect": newService(t, http.StatusFound), "down": down} {
		t.Run(name, func(t *testing.T) {
			clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
			c, log := newClient(t, srv.URL, clk), &syncBuffer{}
			desk, _ := newDesk(t, c, clk, slog.New(slog.NewTextHandler(log, nil)))
			ticket := desk.Open(request("welt-a", "vm-beispiel", "beispielprojekt", "datenbank-dev", 1), clk.Now().Add(time.Minute))
			for deadline := time.Now().Add(10 * time.Second); !strings.Contains(log.String(), "notice"); time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("no line in the log")
				}
			}
			select {
			case <-ticket.Decided():
				t.Error("the failure decided the request")
			default:
			}
			if !ticket.Close(device.ErrExpired) || ticket.NoticeSentAt() != 0 {
				t.Error("the request did not wait, or a notice counts as sent")
			}
			c.mu.Lock()
			sender := c.sender
			c.mu.Unlock()
			if s := log.String(); strings.Contains(s, deviceToken) || strings.Contains(s, sender) || sender == "" {
				t.Errorf("the log holds a secret")
			}
			if len(srv.got) > 1 {
				t.Error("the client follows a redirect")
			}
		})
	}
}

// D110: the token of the sender is a valid ES256 signature. The client uses it
// again and renews it before one hour.
func TestSenderToken(t *testing.T) {
	srv := newService(t, http.StatusOK)
	clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	c := newClient(t, srv.URL, clk)
	send := func() string {
		t.Helper()
		if err := c.Notify(t.Context(), token.New(deviceToken), device.Notice{Waiting: 1, Expires: clk.Now().Add(time.Minute)}); err != nil {
			t.Fatal(err)
		}
		return strings.TrimPrefix(srv.wait(t).header.Get("Authorization"), "bearer ")
	}
	first := send()
	p := strings.Split(first, ".")
	if len(p) != 3 {
		t.Fatalf("%d parts", len(p))
	}
	sig, err := base64.RawURLEncoding.DecodeString(p[2])
	if err != nil || len(sig) != 64 {
		t.Fatalf("signature: %d bytes, %v", len(sig), err)
	}
	sum := sha256.Sum256([]byte(p[0] + "." + p[1]))
	if !ecdsa.Verify(&c.opts.Key.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Error("the signature is not valid")
	}
	var claims struct {
		Iss string `json:"iss"`
		Iat int64  `json:"iat"`
	}
	b, _ := base64.RawURLEncoding.DecodeString(p[1])
	if err := json.Unmarshal(b, &claims); err != nil || claims.Iss != "BEISPIEL02" || claims.Iat != clk.Now().Unix() {
		t.Errorf("claims = %+v, %v", claims, err)
	}
	clk.Advance(30 * time.Minute)
	if send() != first {
		t.Error("a new token after 30 minutes")
	}
	clk.Advance(20 * time.Minute)
	if send() == first {
		t.Error("the same token after 50 minutes")
	}
}

func TestNewRejects(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range []Options{{}, {Key: key, KeyID: "a", TeamID: "b", Topic: "c"}} {
		if _, err := New(o); err == nil {
			t.Error("New() accepts bad options")
		}
	}
}
