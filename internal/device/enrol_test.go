package device

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/config"
)

// T75 (steps 7 and 10), T71 (step 4), UC21: the whole enrolment. The device
// is not in the list before the human confirms the fingerprint.
func TestEnrolment(t *testing.T) {
	h := newHarness(t)
	h.ui.answer = make(chan struct{})
	done := h.enrol()
	qr := recv(t, h.ui.qr)
	if qr.URL != "http://100.64.0.2:8439" || qr.AuthKey != authKey || qr.Fingerprint != Fingerprint(h.desk.daemonKey) || len(qr.Code) != 26 {
		t.Errorf("QR code = %+v", qr)
	}
	dev := newDevice(t, deviceNode)
	req := dev.request(t, qr.Code)
	if contains(t, req, qr.Code) {
		t.Error("the message of the device holds the code")
	}
	s, err := h.desk.Enrol(dev.node, req)
	if err != nil {
		t.Fatal(err)
	}
	var r Receipt
	if err := strictJSON(s.Payload, &r); err != nil || Fingerprint(r.DaemonKey) != qr.Fingerprint || Verify(r.DaemonKey, DomainEnrol, s) != nil {
		t.Errorf("the receipt is not from the daemon of the QR code: %+v, %v", r, err)
	}
	want := Candidate{Fingerprint: r.Device, ClaimedName: dev.node.Name, Left: EnrolLifetime}
	if c := recv(t, h.ui.asked); !reflect.DeepEqual(c, want) || r.Device != DeviceFingerprint(dev.pub, dev.ppub) || r.Key != Fingerprint(dev.pub) || r.PlainKey != Fingerprint(dev.ppub) {
		t.Errorf("candidate = %+v, receipt = %+v", c, r)
	}
	if h.desk.Listed(deviceNode) {
		t.Error("the device is in the list before the confirmation")
	}
	h.ui.answer <- struct{}{}
	res := recv(t, done)
	if res.err != nil || !reflect.DeepEqual(res.dev, dev.entry("geraet-beispiel")) {
		t.Fatalf("RunEnrolment() = %+v, %v", res.dev, res.err)
	}
	if !h.desk.Listed(deviceNode) || len(h.store.devices) != 1 {
		t.Error("the confirmed device is not in the list")
	}
	if got, want := h.types(), []audit.EventType{audit.EventEnrolmentOpened, audit.EventDeviceRegistered, audit.EventDeviceConfirmed}; !reflect.DeepEqual(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
	// T87 (step 4): the auth key and the code are in no event and not in
	// the list.
	for _, secret := range []string{authKey, qr.Code} {
		if contains(t, h.events, secret) || contains(t, h.store.devices, secret) {
			t.Error("a secret of the QR code is left")
		}
	}
}

// T75 (step 1): without Touch ID no window opens.
func TestEnrolmentNeedsTouchIDToOpen(t *testing.T) {
	for _, auth := range []approval.AuthResult{{}, {Policy: "biometrics"}, {Policy: "skipped", OK: true}, {OK: true}} {
		h := newHarness(t)
		h.ui.open = auth
		if _, err := h.desk.RunEnrolment(context.Background()); !errors.Is(err, ErrNotConfirmed) || strings.Contains(err.Error(), checkNodes) {
			t.Errorf("%+v: RunEnrolment() = %v", auth, err)
		}
		if h.desk.EnrolOpen() || len(h.types()) != 0 {
			t.Errorf("%+v: a window is open", auth)
		}
	}
}

// T75 (step 6): without the second Touch ID the device stays unconfirmed,
// and the daemon forgets it.
func TestEnrolmentNeedsTouchIDToConfirm(t *testing.T) {
	h := newHarness(t)
	h.ui.confirm = approval.AuthResult{Policy: "skipped", OK: true}
	done := h.enrol()
	dev := newDevice(t, deviceNode)
	if _, err := h.desk.Enrol(dev.node, dev.request(t, recv(t, h.ui.qr).Code)); err != nil {
		t.Fatal(err)
	}
	// RI28: the QR code was visible, so a foreign node can be in the tailnet.
	if res := recv(t, done); !errors.Is(res.err, ErrNotConfirmed) || !strings.Contains(res.err.Error(), checkNodes) {
		t.Errorf("RunEnrolment() = %v", res.err)
	}
	if h.desk.Listed(deviceNode) || len(h.store.devices) != 0 {
		t.Error("the device is in the list")
	}
}

// T75 (steps 2, 3, 8 and 9), D108, D128: a message without the right proof
// enrols no device. It does not close the window: else each node of the
// tailnet could end the enrolment of the owner (G82). A message with the right
// proof uses up the code, also with keys that are not valid.
func TestEnrolRejects(t *testing.T) {
	h := newHarness(t)
	dev := newDevice(t, deviceNode)
	if _, err := h.desk.Enrol(dev.node, dev.request(t, "AAAA")); !errors.Is(err, ErrEnrolClosed) {
		t.Errorf("without a window: %v", err)
	}
	other := newDevice(t, "nFremd1CNTRL")
	for _, tt := range []struct {
		name   string
		change func(t *testing.T, code string) EnrolRequest
		want   error
	}{
		{"wrong code", func(t *testing.T, _ string) EnrolRequest { return dev.request(t, "AAAAAAAAAAAAAAAAAAAAAAAAAA") }, ErrProof},
		{"no proof", func(*testing.T, string) EnrolRequest { return EnrolRequest{Key: dev.pub, PlainKey: dev.ppub} }, ErrProof},
		{"other key", func(t *testing.T, code string) EnrolRequest { r := dev.request(t, code); r.Key = other.pub; return r }, ErrProof},
		{"other plain key", func(t *testing.T, code string) EnrolRequest {
			r := dev.request(t, code)
			r.PlainKey = other.ppub
			return r
		}, ErrProof},
		{"keys exchanged", func(t *testing.T, code string) EnrolRequest {
			r := dev.request(t, code)
			r.Key, r.PlainKey = r.PlainKey, r.Key
			return r
		}, ErrProof},
		{"equal keys", func(t *testing.T, code string) EnrolRequest {
			p, _ := EnrolProof(code, dev.pub, dev.pub)
			return EnrolRequest{Key: dev.pub, PlainKey: dev.pub, Proof: p}
		}, ErrKeys},
		{"no key of P-256", func(t *testing.T, code string) EnrolRequest {
			k := append([]byte{4}, make([]byte, 64)...)
			p, _ := EnrolProof(code, dev.pub, k)
			return EnrolRequest{Key: dev.pub, PlainKey: k, Proof: p}
		}, ErrKeys},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			done := h.enrol()
			code := recv(t, h.ui.qr).Code
			if _, err := h.desk.Enrol(dev.node, tt.change(t, code)); !errors.Is(err, tt.want) {
				t.Errorf("Enrol() = %v, want %v", err, tt.want)
			}
			if tt.want == ErrProof {
				if !h.desk.EnrolOpen() || h.desk.Listed(deviceNode) {
					t.Error("the window is closed, or the device is in the list")
				}
				if _, err := h.desk.Enrol(dev.node, dev.request(t, code)); err != nil {
					t.Errorf("the right code after it: %v", err)
				}
				if res := recv(t, done); res.err != nil {
					t.Errorf("RunEnrolment() = %v", res.err)
				}
				return
			}
			if _, err := h.desk.Enrol(dev.node, dev.request(t, code)); !errors.Is(err, ErrEnrolClosed) {
				t.Errorf("the right code after it: %v, want a closed window", err)
			}
			if res := recv(t, done); !errors.Is(res.err, tt.want) || !strings.Contains(res.err.Error(), checkNodes) {
				t.Errorf("RunEnrolment() = %v", res.err)
			}
			if len(h.store.devices) != 0 || h.desk.Listed(deviceNode) {
				t.Error("a device is in the list")
			}
		})
	}
}

// T75 (step 4): a valid message works one time.
func TestEnrolOnce(t *testing.T) {
	h := newHarness(t)
	done := h.enrol()
	dev := newDevice(t, deviceNode)
	req := dev.request(t, recv(t, h.ui.qr).Code)
	if _, err := h.desk.Enrol(dev.node, req); err != nil {
		t.Fatal(err)
	}
	if _, err := h.desk.Enrol(Node{ID: "nFremd1CNTRL"}, req); !errors.Is(err, ErrEnrolClosed) {
		t.Errorf("second message: %v", err)
	}
	if res := recv(t, done); res.err != nil || len(h.store.devices) != 1 {
		t.Errorf("RunEnrolment() = %v, %d devices", res.err, len(h.store.devices))
	}
	// A known key or a known node never enrols again.
	for _, again := range []*softDevice{{node: Node{ID: "n2"}, pub: dev.ppub, ppub: newDevice(t, "x").ppub}, newDevice(t, deviceNode)} {
		done := h.enrol()
		if _, err := h.desk.Enrol(again.node, again.request(t, recv(t, h.ui.qr).Code)); !errors.Is(err, ErrKeys) {
			t.Errorf("known device: %v", err)
		}
		recv(t, done)
	}
}

// T75 (step 5), T87 (step 2): after five minutes the window is closed.
func TestEnrolExpires(t *testing.T) {
	h := newHarness(t)
	done := h.enrol()
	code := recv(t, h.ui.qr).Code
	dev := newDevice(t, deviceNode)
	h.clk.Advance(EnrolLifetime)
	if _, err := h.desk.Enrol(dev.node, dev.request(t, code)); !errors.Is(err, ErrEnrolClosed) {
		t.Errorf("Enrol() = %v", err)
	}
	if res := recv(t, done); !errors.Is(res.err, ErrEnrolExpired) || strings.Contains(res.err.Error(), authKey) {
		t.Errorf("RunEnrolment() = %v", res.err)
	}

	// The confirmation has the same limit.
	h = newHarness(t)
	h.ui.answer = make(chan struct{})
	done = h.enrol()
	if _, err := h.desk.Enrol(dev.node, dev.request(t, recv(t, h.ui.qr).Code)); err != nil {
		t.Fatal(err)
	}
	recv(t, h.ui.asked)
	h.clk.Advance(EnrolLifetime)
	if res := recv(t, done); !errors.Is(res.err, ErrEnrolExpired) || h.desk.Listed(deviceNode) {
		t.Errorf("late confirmation: %v", res.err)
	}
}

// D36, D91: without the audit log or the configuration file no device comes
// into the list.
func TestEnrolmentFailsClosed(t *testing.T) {
	h := newHarness(t)
	h.auditErr = errTest
	if _, err := h.desk.RunEnrolment(context.Background()); !errors.Is(err, errTest) {
		t.Errorf("without the audit log: %v", err)
	}
	for name, breakIt := range map[string]func(*harness){
		"audit": func(h *harness) { h.mu.Lock(); h.auditErr = errTest; h.mu.Unlock() },
		"store": func(h *harness) { h.store.err = errTest },
		"name":  func(h *harness) { h.ui.name = "a\nb" },
	} {
		h := newHarness(t)
		h.ui.answer = make(chan struct{})
		done := h.enrol()
		dev := newDevice(t, deviceNode)
		if _, err := h.desk.Enrol(dev.node, dev.request(t, recv(t, h.ui.qr).Code)); err != nil {
			t.Fatal(err)
		}
		recv(t, h.ui.asked)
		breakIt(h)
		h.ui.answer <- struct{}{}
		if res := recv(t, done); res.err == nil || h.desk.Listed(deviceNode) {
			t.Errorf("%s: RunEnrolment() = %v", name, res.err)
		}
	}
	if _, err := newHarness(t, func(o *Options) { o.UI = nil }).desk.RunEnrolment(context.Background()); !errors.Is(err, ErrNoEnrolUI) {
		t.Errorf("without a UI: %v", err)
	}
	if _, err := newHarness(t, func(o *Options) { o.URL = func(context.Context) string { return "" } }).desk.RunEnrolment(context.Background()); !errors.Is(err, ErrNoAddress) {
		t.Errorf("without an address: %v", err)
	}
}

// T80 (steps 3 and 5, part), D120: a removed device is out at once, also if
// the daemon cannot write the file or the audit log.
func TestRemove(t *testing.T) {
	for _, broken := range []bool{false, true} {
		a, b := newDevice(t, "nA"), newDevice(t, "nB")
		var ended []string
		h := newHarness(t, func(o *Options) {
			o.Devices = []config.Device{a.entry("geraet-a"), b.entry("geraet-b")}
			o.EndGrants = func(fp string) int { ended = append(ended, fp); return 2 }
		})
		h.store.devices = h.desk.Devices()
		if broken {
			h.store.err, h.auditErr = errTest, errTest
		}
		r, err := h.desk.Remove("geraet-a")
		if err != nil || r.EndedGrants != 2 || (r.StoreErr != nil) != broken {
			t.Errorf("Remove() = %+v, %v", r, err)
		}
		if h.desk.Listed("nA") || !h.desk.Listed("nB") {
			t.Error("the list is wrong after the removal")
		}
		if len(ended) != 1 || ended[0] != DeviceFingerprint(a.pub, a.ppub) {
			t.Errorf("ended grants of %v", ended)
		}
		if _, err := h.desk.Remove("geraet-a"); !errors.Is(err, ErrUnknownDevice) {
			t.Errorf("second Remove() = %v", err)
		}
	}
}

// T82 (steps 2 to 4), D109: a device without Touch ID is valid only with the
// fake backend.
func TestCheckStart(t *testing.T) {
	ok, faked := newDevice(t, "n1").entry("geraet-a"), newDevice(t, "n2").entry("geraet-b")
	faked.ConfirmedWith = config.ConfirmedNone
	if err := CheckStart(true, []config.Device{ok, faked}); err == nil || !strings.Contains(err.Error(), "geraet-b") {
		t.Errorf("real backend with a device without Touch ID: %v", err)
	}
	if err := CheckStart(true, []config.Device{ok}); err != nil {
		t.Errorf("real backend with a confirmed device: %v", err)
	}
	if err := CheckStart(false, []config.Device{ok, faked}); err != nil {
		t.Errorf("fake backend: %v", err)
	}
}

// D109: the fake UI marks its devices, also if it claims Touch ID. Its file
// goes away with the window.
func TestFakeEnrolUI(t *testing.T) {
	dir := t.TempDir()
	h := newHarness(t, func(o *Options) { o.UI, o.Faked = FakeEnrolUI{Dir: dir}, true })
	done := h.enrol()
	path := filepath.Join(dir, FakeEnrolFile)
	var qr qrContent
	deadline := time.Now().Add(testTimeout)
	for strictJSON(readFile(path), &qr) != nil {
		if time.Now().After(deadline) {
			t.Fatal("the file does not appear")
		}
		time.Sleep(time.Millisecond)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("file = %v, %v", fi, err)
	}
	dev := newDevice(t, deviceNode)
	if _, err := h.desk.Enrol(dev.node, dev.request(t, qr.Code)); err != nil {
		t.Fatal(err)
	}
	if res := recv(t, done); res.err != nil || res.dev.ConfirmedWith != config.ConfirmedNone {
		t.Errorf("RunEnrolment() = %+v, %v", res.dev, res.err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file is left: %v", err)
	}
	if with, ok := h.desk.confirmedWith(touchID); !ok || with != config.ConfirmedNone {
		t.Errorf("faked UI with Touch ID = %s", with)
	}
}

// D109: with the fake backend the app must still answer with Touch ID, but the
// list does not name it: the daemon does not know who answered.
func TestEnrolmentWithFakeBackend(t *testing.T) {
	for _, fake := range []bool{false, true} {
		h := newHarness(t, func(o *Options) { o.FakeBackend = fake })
		want := config.ConfirmedTouchID
		if fake {
			want = config.ConfirmedNone
		}
		if with, ok := h.desk.confirmedWith(touchID); !ok || with != want {
			t.Errorf("fake backend %v: Touch ID = %q, %v, want %q", fake, with, ok, want)
		}
		if _, ok := h.desk.confirmedWith(approval.AuthResult{Policy: "skipped", OK: true}); ok {
			t.Errorf("fake backend %v: an answer without Touch ID confirms", fake)
		}
	}
}

func readFile(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

// G68: the key survives a restart. A key that is not readable is an error
// and never a new key. No error holds the key.
func TestLoadKey(t *testing.T) {
	store := FileKeyStore{Path: filepath.Join(t.TempDir(), "state", "signing-key")}
	a, err := LoadKey(store)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadKey(store)
	if err != nil || !a.Equal(b) {
		t.Errorf("the second start has another key: %v", err)
	}
	if fi, err := os.Stat(store.Path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("file = %v, %v", fi, err)
	}
	for _, content := range []string{"kaputt-aber-geheim", "AAAA"} {
		if err := os.WriteFile(store.Path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadKey(store); err == nil || strings.Contains(err.Error(), content) {
			t.Errorf("LoadKey() = %v", err)
		}
	}
}

// T87: the log of the desk holds no secret of the enrolment.
func TestEnrolmentLog(t *testing.T) {
	var logs bytes.Buffer
	h := newHarness(t, func(o *Options) { o.Logger = slog.New(slog.NewTextHandler(&logs, nil)) })
	done := h.enrol()
	code := recv(t, h.ui.qr).Code
	dev := newDevice(t, deviceNode)
	_, _ = h.desk.Enrol(dev.node, dev.request(t, "AAAAAAAAAAAAAAAAAAAAAAAAAA"))
	proof, _ := EnrolProof(code, dev.pub, dev.pub)
	_, _ = h.desk.Enrol(dev.node, EnrolRequest{Key: dev.pub, PlainKey: dev.pub, Proof: proof})
	res := recv(t, done)
	if text := logs.String() + res.err.Error(); strings.Contains(text, authKey) || strings.Contains(text, code) {
		t.Error("the log or the error holds a secret")
	}
}
