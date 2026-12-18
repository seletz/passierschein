package appspike

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func dec(t *testing.T, s string) []byte {
	t.Helper()
	b, err := b64.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestRFC8291Vector uses the published example of RFC 8291, section 5.
func TestRFC8291Vector(t *testing.T) {
	ua := dec(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcx aOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4")
	eph, err := ecdh.P256().NewPrivateKey(dec(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("When I grow up, I want to be a watermelon")
	got, err := encrypt(ua, dec(t, "BTBZMqHH6r4Tts7J_aSIgg"), msg, len(msg), eph, dec(t, "DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	want := dec(t, `DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml
		mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT
		pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN`)
	if !bytes.Equal(got, want) {
		t.Fatalf("got  %x\nwant %x", got, want)
	}
	t.Logf("measured: RFC 8291 example, %d bytes, equal", len(got))
}

// fakeDevice is the browser side of a subscription.
type fakeDevice struct {
	priv *ecdh.PrivateKey
	auth []byte
}

func newFakeDevice(t *testing.T) fakeDevice {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a := make([]byte, 16)
	_, _ = rand.Read(a)
	return fakeDevice{k, a}
}

func (d fakeDevice) subscription(endpoint string) Subscription {
	s := Subscription{Endpoint: endpoint}
	s.Keys.P256dh = b64.EncodeToString(d.priv.PublicKey().Bytes())
	s.Keys.Auth = b64.EncodeToString(d.auth)
	return s
}

func (d fakeDevice) decrypt(body []byte) ([]byte, error) {
	if len(body) < 86 {
		return nil, errors.New("short")
	}
	salt, as, ct := body[:16], body[21:86], body[86:]
	peer, err := ecdh.P256().NewPublicKey(as)
	if err != nil {
		return nil, err
	}
	gcm, nonce, err := recordCipher(d.priv, peer, d.priv.PublicKey().Bytes(), as, d.auth, salt)
	if err != nil {
		return nil, err
	}
	p, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, err
	}
	p = bytes.TrimRight(p, "\x00")
	return p[:len(p)-1], nil
}

// captureServer is a push service of our own on 127.0.0.1. It keeps the
// exact bytes of each request after TLS.
func captureServer(t *testing.T) (base string, client *http.Client, got chan []byte) {
	t.Helper()
	ts := httptest.NewTLSServer(nil) // only for its certificate
	cert, pool := ts.TLS.Certificates, ts.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	ts.Close()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: cert})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	got = make(chan []byte, 4)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				var raw bytes.Buffer
				r, err := http.ReadRequest(bufio.NewReaderSize(io.TeeReader(c, &raw), 16))
				if err != nil {
					return
				}
				_, _ = io.Copy(io.Discard, r.Body)
				got <- raw.Bytes()
				_, _ = io.WriteString(c, "HTTP/1.1 201 Created\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			}(c)
		}
	}()
	// The certificate of httptest is valid for example.com. The dialer
	// sends every name to the fake service, so nothing leaves the machine.
	addr := ln.Addr().String()
	return "https://push.example.com", &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	}}, got
}

// secrets are the strings that must not leave the tailnet.
var secrets = []string{"welt-a", "vm-beispiel", "beispielprojekt", "datenbank-dev", "beispiel.app", "req-1",
	"beispiel-agent", "Migration", "password", "wartet", "a38-freigabe", "tailnet-beispiel", "ts.net"}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// TestWebPushBytes measures what the daemon sends to a push service.
func TestWebPushBytes(t *testing.T) {
	base, client, got := captureServer(t)
	dev := newFakeDevice(t)
	vapid := newKey(t)
	p := WebPusher{Client: client, VAPID: vapid, Subject: "https://example.invalid/", Allowed: []string{".example.com"},
		Now: func() time.Time { return t0 }}
	notice := Notice("https://a38-freigabe.tailnet-beispiel.ts.net/")
	var sizes []int
	for i, msg := range [][]byte{notice, []byte(`{"web_push":8030}`)} {
		code, err := p.Send(context.Background(), dev.subscription(base+"/push/geraet-token"), msg, 118*time.Second)
		if err != nil || code != http.StatusCreated {
			t.Fatal(code, err)
		}
		raw := <-got
		head, body, _ := bytes.Cut(raw, []byte("\r\n\r\n"))
		sizes = append(sizes, len(body))
		for _, s := range secrets {
			if bytes.Contains(raw, []byte(s)) {
				t.Errorf("%q leaves the daemon in clear text", s)
			}
		}
		plain, err := dev.decrypt(body)
		if err != nil || !bytes.Equal(plain, msg) {
			t.Fatalf("device: %q, %v", plain, err)
		}
		if _, err := newFakeDevice(t).decrypt(body); err == nil {
			t.Fatal("another key decrypts the message")
		}
		if i > 0 {
			continue
		}
		t.Logf("measured: %d bytes in total, %d header, %d body (plaintext %d, padded to %d)", len(raw), len(head)+4, len(body), len(msg), NoticeSize)
		t.Logf("measured: plaintext on the device: %s", plain)
		for _, l := range strings.Split(string(head), "\r\n") {
			t.Logf("measured: %s", l)
		}
		checkVAPID(t, string(head), &vapid.PublicKey)
	}
	if sizes[0] != sizes[1] {
		t.Fatalf("the length shows the message: %v", sizes)
	}
	t.Logf("measured: two different messages, both %d bytes", sizes[0])
}

func checkVAPID(t *testing.T, head string, pub *ecdsa.PublicKey) {
	t.Helper()
	_, a, _ := strings.Cut(head, "vapid t=")
	tok, _, _ := strings.Cut(a, ",")
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("token: %q", tok)
	}
	d := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	sig := dec(t, parts[2])
	if !ecdsa.Verify(pub, d[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("VAPID token does not verify")
	}
	t.Logf("measured: token header %s claims %s", dec(t, parts[0]), dec(t, parts[1]))
}

// TestAPNSBytes measures the same for APNs over HTTP/2 with a fake service.
func TestAPNSBytes(t *testing.T) {
	var head http.Header
	var proto, path, body string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		head, proto, path, body = r.Header.Clone(), r.Proto, r.URL.Path, string(b)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	p := APNSPusher{Client: srv.Client(), Key: newKey(t), Base: srv.URL, KeyID: "KEYBEISPIEL", TeamID: "TEAMBEISPIEL",
		Topic: "invalid.example.passierschein", Now: func() time.Time { return t0 }}
	if code, err := p.Send(context.Background(), "geraet-token", 118*time.Second); err != nil || code != 200 {
		t.Fatal(code, err)
	}
	for _, s := range secrets {
		if strings.Contains(body+path, s) {
			t.Errorf("%q leaves the daemon", s)
		}
	}
	if body != APNSNotice {
		t.Fatalf("body %q", body)
	}
	t.Logf("measured: %s POST %s, body %d bytes in clear text: %s", proto, path, len(body), body)
	for k, v := range head {
		t.Logf("measured: %s: %s", k, v[0])
	}
}

func TestCheckEndpoint(t *testing.T) {
	apple := []string{".push.apple.com"}
	for raw, ok := range map[string]bool{
		"https://web.push.apple.com/abc":               true,
		"http://web.push.apple.com/abc":                false,
		"https://push.apple.com.boese.example/abc":     false,
		"https://boese-push.apple.com/abc":             false,
		"https://127.0.0.1/abc":                        false,
		"https://web.push.apple.com@boese.example/a":   false,
		"https://benutzer@web.push.apple.com/a":        false,
		"https://a38-freigabe.tailnet-beispiel.ts.net": false,
	} {
		if _, err := CheckEndpoint(raw, apple); (err == nil) != ok {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

// TestPushErrorHidesEndpoint: the endpoint is a bearer secret.
func TestPushErrorHidesEndpoint(t *testing.T) {
	c := &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) { return nil, errors.New("no route") })}
	p := WebPusher{Client: c, VAPID: newKey(t), Allowed: []string{".example.com"}, Now: time.Now}
	_, err := p.Send(context.Background(), newFakeDevice(t).subscription("https://push.example.com/geheimer-pfad"), Notice("https://x.invalid/"), time.Minute)
	if err == nil || strings.Contains(err.Error(), "geheimer-pfad") {
		t.Fatalf("error: %v", err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestAppOverHTTP checks the embedded app, its headers and the subscription.
func TestAppOverHTTP(t *testing.T) {
	peer := error(nil)
	a := &App{WhoIs: func(*http.Request) (string, error) { return "geraet-beispiel", peer },
		VAPIDPublic: mustBytes(t, newKey(t)), Allowed: []string{".push.apple.com"}, Waiting: func() []View { return []View{testView("req-1")} }}
	srv := httptest.NewUnstartedServer(a.Handler())
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.Start()
	defer srv.Close()
	total := 0
	for path, ct := range map[string]string{"/": "text/html", "/app.js": "text/javascript", "/sw.js": "text/javascript",
		"/app.css": "text/css", "/icon.svg": "image/svg+xml", "/manifest.webmanifest": "application/manifest+json"} {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		total += len(b)
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), ct) || r.Header.Get("Content-Security-Policy") != CSP || r.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", path, r.StatusCode, r.Header)
		}
		if path == "/manifest.webmanifest" {
			var m map[string]any
			if err := json.Unmarshal(b, &m); err != nil || m["display"] != "standalone" {
				t.Errorf("manifest: %v %v", m, err)
			}
		}
	}
	t.Logf("measured: embedded app %d bytes", total)

	post := func(site, endpoint string) int {
		b, _ := json.Marshal(newFakeDevice(t).subscription(endpoint))
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/push/subscription", bytes.NewReader(b))
		req.Header.Set("Sec-Fetch-Site", site)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	good := (&url.URL{Scheme: "https", Host: "web.push.apple.com", Path: "/abc"}).String()
	if c := post("same-origin", "https://127.0.0.1/admin"); c != 400 {
		t.Errorf("foreign endpoint: %d", c)
	}
	if c := post("cross-site", good); c != 403 {
		t.Errorf("cross-site: %d", c)
	}
	if c := post("same-origin", good); c != 204 {
		t.Errorf("subscription: %d", c)
	}
	if s, ok := a.Subscription("geraet-beispiel"); !ok || s.Endpoint != good {
		t.Errorf("stored: %v %v", s, ok)
	}
	peer = errors.New("not in the device list")
	if r, err := http.Get(srv.URL + "/"); err != nil || r.StatusCode != 403 {
		t.Errorf("foreign peer: %v %v", r, err)
	}
}
