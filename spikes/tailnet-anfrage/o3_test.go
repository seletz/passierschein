package tailnetspike

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type o3Keys struct {
	daemon   ed25519.PrivateKey
	vm       ed25519.PrivateKey
	pa       ed25519.PrivateKey
	enrolled map[string]EnrolledVM
}

func newO3Keys(t *testing.T) o3Keys {
	t.Helper()
	gen := func() ed25519.PrivateKey {
		_, k, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	k := o3Keys{daemon: gen(), vm: gen(), pa: gen()}
	vmPub := k.vm.Public().(ed25519.PublicKey)
	k.enrolled = map[string]EnrolledVM{KeyID(vmPub): {World: "welt-a", Project: "beispielprojekt", Env: "dev", VMName: "vm-beispiel (welt-a)", Pub: vmPub}}
	return k
}

// TestO3StreamRelayOverTailnet: the VM dials the pa node in welt-a; pa
// forwards bytes to a Unix socket of the daemon. TLS 1.3 with pinned keys
// runs end to end.
func TestO3StreamRelayOverTailnet(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	w := startWorld(t, "welt-a", "")
	paNode := w.node(t, ctx, "pa", nodeOpts{tags: []string{"tag:pa"}})
	vm := w.node(t, ctx, "vm-beispiel", nodeOpts{tags: []string{"tag:agent"}})
	keys := newO3Keys(t)

	var amu sync.Mutex
	var ap []ApprovalRequest
	d := newDaemon(&ap, &amu)
	scfg, err := DaemonServerConfig(keys.daemon, keys.enrolled)
	if err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(shortTempDir(t), "a38-relay.sock")
	dln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer dln.Close()
	srvErr := make(chan error, 8)
	go func() {
		for {
			c, err := dln.Accept()
			if err != nil {
				return
			}
			go func() { srvErr <- ServeStream(d, c, scfg, keys.enrolled) }()
		}
	}()

	// pa: listens in the tailnet, forwards to the daemon socket.
	pln, err := paNode.Listen("tcp", ":443")
	if err != nil {
		t.Fatal(err)
	}
	defer pln.Close()
	relays := make(chan *Relay, 8)
	mode := RelayPassive
	var flipAt int
	var modeMu sync.Mutex
	go func() {
		for {
			c, err := pln.Accept()
			if err != nil {
				return
			}
			dc, err := net.Dial("unix", sock)
			if err != nil {
				c.Close()
				continue
			}
			modeMu.Lock()
			r := &Relay{Mode: mode, FlipAt: flipAt}
			modeMu.Unlock()
			relays <- r
			go func() { r.Pipe(c, dc); c.Close(); dc.Close() }()
		}
	}()
	paIP, _ := paNode.TailscaleIPs()
	paAddr := net.JoinHostPort(paIP.String(), "443")

	dial := func() (*tls.Conn, error) {
		raw, err := vm.Dial(ctx, "tcp", paAddr)
		if err != nil {
			return nil, err
		}
		ccfg, err := VMClientConfig(keys.vm, keys.daemon.Public().(ed25519.PublicKey))
		if err != nil {
			return nil, err
		}
		tc := tls.Client(raw, ccfg)
		_ = tc.SetDeadline(time.Now().Add(10 * time.Second))
		return tc, tc.Handshake()
	}

	// 1. Passive relay: delivery works, relay sees no value and no reference.
	tc, err := dial()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := RoundTrip(tc, Request{Type: "request_credentials", Refs: []string{refDev}, SessionName: "beispiel-agent", Task: "t", Reason: "r"})
	tc.Close()
	if err != nil || resp.Code != "ok" || resp.Values[refDev] != valueDev {
		t.Fatalf("passive: %v %q", err, resp.Code)
	}
	r := <-relays
	time.Sleep(100 * time.Millisecond)
	r.mu.Lock()
	seen := append(r.FromVM.Bytes(), r.ToVM.Bytes()...)
	r.mu.Unlock()
	for _, s := range []string{valueDev, refDev, "datenbank-dev", "beispiel-agent"} {
		if bytes.Contains(seen, []byte(s)) {
			t.Fatalf("relay saw %q in clear", s)
		}
	}
	t.Logf("measured: passive relay forwarded %d bytes, no value, reference or session name in clear", len(seen))
	for _, e := range d.Audit() {
		if e.Event == "delivery" {
			t.Logf("measured: daemon identity on relay way: %s", mustJSON(e))
		}
	}

	// 2. Relay flips one bit after the handshake: no delivery.
	before := countDeliveries(d)
	modeMu.Lock()
	mode, flipAt = RelayFlip, 1<<30 // set after handshake below
	modeMu.Unlock()
	tc, err = dial()
	if err != nil {
		t.Fatal(err)
	}
	r = <-relays
	r.mu.Lock()
	r.FlipAt = r.FromVM.Len() + 10
	r.mu.Unlock()
	resp, err = RoundTrip(tc, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
	tc.Close()
	t.Logf("measured: bit flip by relay: vm err=%v code=%q", err, resp.Code)
	if err == nil && resp.Code == "ok" {
		t.Fatal("tampered request delivered")
	}
	if countDeliveries(d) != before {
		t.Fatal("delivery after tampering")
	}

	// 3. Relay as man in the middle: pa terminates TLS with its own key.
	// pa terminates TLS itself toward the VM:
	paCfg, _ := DaemonServerConfig(keys.pa, keys.enrolled)
	a, b := net.Pipe()
	go func() { _ = tls.Server(a, paCfg).Handshake(); a.Close() }()
	good, _ := VMClientConfig(keys.vm, keys.daemon.Public().(ed25519.PublicKey))
	err = tls.Client(b, good).Handshake()
	t.Logf("measured: pa terminates TLS with own key: vm handshake err=%v", err)
	if err == nil {
		t.Fatal("vm accepted pa key")
	}

	// 4. pa connects to the daemon with its own key (forged VM): rejected.
	dc, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	forged, _ := VMClientConfig(keys.pa, keys.daemon.Public().(ed25519.PublicKey))
	ftc := tls.Client(dc, forged)
	_ = ftc.SetDeadline(time.Now().Add(5 * time.Second))
	err = ftc.Handshake()
	if err == nil {
		_, err = RoundTrip(ftc, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
	}
	ftc.Close()
	t.Logf("measured: pa with own key toward daemon: err=%v", err)
	if err == nil {
		t.Fatal("daemon accepted pa key")
	}
}

func countDeliveries(d *Daemon) int {
	n := 0
	for _, e := range d.Audit() {
		if e.Event == "delivery" {
			n++
		}
	}
	return n
}

// inbox models the store-and-poll intake of pa: POST stores an opaque
// envelope, the other side polls. pa can read, change, drop, repeat.
type inbox struct {
	mu   sync.Mutex
	reqs []Envelope
	resp map[string]Envelope // by poll handle
}

// TestO3EnvelopeOverInbox: sealed and signed messages through a
// store-and-poll relay that reads, changes, replays and forges.
func TestO3EnvelopeOverInbox(t *testing.T) {
	keys := newO3Keys(t)
	dk, err := NewDaemonKeys()
	if err != nil {
		t.Fatal(err)
	}
	dk.Sign = keys.daemon
	var amu sync.Mutex
	var ap []ApprovalRequest
	ed := &EnvelopeDaemon{Keys: dk, Enrolled: keys.enrolled, MaxAge: 2 * time.Minute, Core: newDaemon(&ap, &amu)}
	vmKeys := VMKeys{Sign: keys.vm}
	dSign := keys.daemon.Public().(ed25519.PublicKey)
	now := time.Now()
	req := Request{Type: "request_credentials", Refs: []string{refDev}, SessionName: "beispiel-agent", Task: "t", Reason: "r"}

	// 1. Normal way: pa stores the envelope, the daemon polls and answers.
	env, pend, err := SealRequest(vmKeys, dk.Box.PublicKey(), dSign, req, now)
	if err != nil {
		t.Fatal(err)
	}
	ib := &inbox{resp: map[string]Envelope{}}
	ib.reqs = append(ib.reqs, env)
	stored, _ := json.Marshal(ib.reqs)
	for _, s := range []string{refDev, "datenbank-dev", "beispiel-agent"} {
		if strings.Contains(string(stored), s) {
			t.Fatalf("pa store has %q in clear", s)
		}
	}
	out, err := ed.Handle(ib.reqs[0], now)
	if err != nil {
		t.Fatal(err)
	}
	outJSON, _ := json.Marshal(out)
	if strings.Contains(string(outJSON), valueDev) {
		t.Fatal("value in clear in response envelope")
	}
	resp, err := pend.OpenResponse(out)
	if err != nil || resp.Values[refDev] != valueDev {
		t.Fatalf("open: %v", err)
	}
	t.Logf("measured: request envelope %d bytes, response envelope %d bytes; pa store has no reference, session name or value in clear", len(stored), len(outJSON))

	// 2. Replay by pa: rejected.
	if _, err := ed.Handle(env, now.Add(time.Second)); !errors.Is(err, ErrReplay) {
		t.Fatalf("replay: %v", err)
	}
	// 3. Changed ciphertext: rejected.
	env2, _, _ := SealRequest(vmKeys, dk.Box.PublicKey(), dSign, req, now)
	bad := env2
	bad.Ciphertext = bytes.Clone(env2.Ciphertext)
	bad.Ciphertext[len(bad.Ciphertext)-1] ^= 1
	if _, err := ed.Handle(bad, now); !errors.Is(err, ErrBadSig) {
		t.Fatalf("tamper: %v", err)
	}
	// 4. pa forges a request with its own key, or claims the VM key id.
	paEnv, _, _ := SealRequest(VMKeys{Sign: keys.pa}, dk.Box.PublicKey(), dSign, req, now)
	if _, err := ed.Handle(paEnv, now); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("pa own key: %v", err)
	}
	paEnv.KeyID = env.KeyID
	if _, err := ed.Handle(paEnv, now); !errors.Is(err, ErrBadSig) {
		t.Fatalf("pa claims vm key id: %v", err)
	}
	// 5. Old envelope (pa holds it back): rejected.
	env3, _, _ := SealRequest(vmKeys, dk.Box.PublicKey(), dSign, req, now.Add(-10*time.Minute))
	if _, err := ed.Handle(env3, now); !errors.Is(err, ErrTooOld) {
		t.Fatalf("old: %v", err)
	}
	// 6. pa changes the response: the VM rejects it.
	env4, pend4, _ := SealRequest(vmKeys, dk.Box.PublicKey(), dSign, req, now)
	out4, err := ed.Handle(env4, now)
	if err != nil {
		t.Fatal(err)
	}
	out4.Ciphertext[len(out4.Ciphertext)-1] ^= 1
	if _, err := pend4.OpenResponse(out4); err == nil {
		t.Fatal("tampered response accepted")
	}
	// 7. pa gives the VM the answer to another request: rejected.
	env5, pend5, _ := SealRequest(vmKeys, dk.Box.PublicKey(), dSign, req, now)
	_ = env5
	if _, err := pend5.OpenResponse(out); err == nil {
		t.Fatal("answer of another request accepted")
	}
	t.Logf("measured: replay, changed request, forged key, claimed key id, old request, changed response, swapped response: all rejected")
	t.Logf("measured: audit entries %d, deliveries %d", len(ed.Core.Audit()), countDeliveries(ed.Core))
}
