package device

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/session"
	"github.com/seletz/passierschein/internal/token"
)

// tokenA and tokenB are invented device tokens.
const (
	tokenA = "aaaa0001aaaa"
	tokenB = "bbbb0002bbbb"
)

// notices is a faked push service.
type notices struct {
	sent chan string
	err  error

	mu   sync.Mutex
	last Notice
}

func (n *notices) Notify(_ context.Context, to token.Token, notice Notice) error {
	n.mu.Lock()
	n.last = notice
	n.mu.Unlock()
	n.sent <- to.Reveal()
	return n.err
}

func (n *notices) content() Notice {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.last
}

// settled waits until no timer of a notice runs.
func (h *harness) settled() {
	h.t.Helper()
	for deadline := time.Now().Add(testTimeout); h.clk.Pending() != 0; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatal("a timer still runs")
		}
	}
}

func (h *harness) waitTimer() {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	if err := h.clk.BlockUntil(ctx, 1); err != nil {
		h.t.Fatal(err)
	}
}

func noticeDesk(t *testing.T, locked func() bool, devices map[string]*softDevice) (*harness, *notices) {
	t.Helper()
	n := &notices{sent: make(chan string, 10)}
	return newHarness(t, func(o *Options) {
		o.Notifier, o.Locked = n, locked
		o.PushTokens = filepath.Join(t.TempDir(), "push-tokens.json")
		tokens := map[string]string{}
		for text, d := range devices {
			o.Devices = append(o.Devices, d.entry("geraet-"+text[:1]))
			tokens[DeviceFingerprint(d.pub, d.ppub)] = text
		}
		if err := SavePushTokens(o.PushTokens, tokens); err != nil {
			t.Fatal(err)
		}
	}), n
}

// wantSent waits for count notices and checks that there are no more. Close
// the ticket before, so that nothing follows.
func (n *notices) want(t *testing.T, count int) []string {
	t.Helper()
	var out []string
	for range count {
		out = append(out, recv(t, n.sent))
	}
	select {
	case <-n.sent:
		t.Errorf("more than %d notices", count)
	case <-time.After(20 * time.Millisecond):
	}
	return out
}

// T74 (steps 1, 3 and 5), D112: a locked Mac sends at once, an unlocked or
// unknown one after 20 seconds. Each device gets exactly one notice.
func TestNoticeTime(t *testing.T) {
	for name, tt := range map[string]struct {
		locked func() bool
		wait   time.Duration
	}{
		"locked":   {func() bool { return true }, 0},
		"unlocked": {func() bool { return false }, 20 * time.Second},
		"unknown":  {nil, 20 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			h, n := noticeDesk(t, tt.locked, map[string]*softDevice{tokenA: newDevice(t, "nA"), tokenB: newDevice(t, "nB")})
			ticket := h.open(request("r1"))
			if tt.wait > 0 {
				h.waitTimer()
				h.clk.Advance(tt.wait - time.Second)
				n.want(t, 0)
				h.clk.Advance(time.Second)
			}
			if got := n.want(t, 2); got[0] == got[1] {
				t.Errorf("one device gets two notices: %v", got)
			}
			at := h.clk.Now().UnixNano()
			for deadline := time.Now().Add(testTimeout); ticket.NoticeSentAt() != at; time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("NoticeSentAt() = %d, want %d", ticket.NoticeSentAt(), at)
				}
			}
			h.clk.Advance(90 * time.Second)
			n.want(t, 0)
		})
	}
}

// T74 (step 2), T76, D112, D136: no notice after a decision, after the deadline
// and for a request that no device gets.
func TestNoNotice(t *testing.T) {
	a := newDevice(t, "nA")
	for name, end := range map[string]func(*harness, *Ticket){
		"decision on the Mac": func(_ *harness, t *Ticket) { t.Close(ErrDecided) },
		"decision of the device": func(h *harness, _ *Ticket) {
			_, b := h.view(a)
			if _, err := h.desk.Decide("nA", "r1", sign(h.t, a.plain, DomainReject, deny(b))); err != nil {
				h.t.Error(err)
			}
		},
		"next request": func(h *harness, _ *Ticket) {
			h.desk.Open(request("r2"), h.clk.Now().Add(time.Second)).Close(ErrDecided)
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, n := noticeDesk(t, nil, map[string]*softDevice{tokenA: a})
			ticket := h.open(request("r1"))
			h.waitTimer()
			h.clk.Advance(19 * time.Second)
			end(h, ticket)
			h.settled()
			h.clk.Advance(time.Minute)
			n.want(t, 0)
		})
	}
	// The human decides while the daemon looks at the lock of the Mac.
	closed := make(chan struct{})
	h, n := noticeDesk(t, func() bool { <-closed; return true }, map[string]*softDevice{tokenA: a})
	h.open(request("r1")).Close(ErrDecided)
	close(closed)
	n.want(t, 0)

	h, n = noticeDesk(t, func() bool { return true }, map[string]*softDevice{tokenA: a})
	r := request("r1")
	r.Credentials[0].Environment = config.EnvTest
	if h.desk.Open(r, h.clk.Now().Add(time.Minute)) != nil {
		t.Error("a device gets a request of test without a command")
	}
	h.desk.Open(request("r2"), h.clk.Now().Add(-time.Second))
	n.want(t, 0)
}

// T80, UC24, D120, G68: the enrolment stores the device token in the state of
// the daemon only, a restart keeps it, and the removal deletes it. No log and
// no event holds it.
func TestPushTokenLife(t *testing.T) {
	var log bytes.Buffer
	n := &notices{sent: make(chan string, 10)}
	var opts Options
	h := newHarness(t, func(o *Options) {
		o.Notifier, o.Locked = n, func() bool { return true }
		o.PushTokens = filepath.Join(t.TempDir(), "state", "push-tokens.json")
		o.Logger = slog.New(slog.NewTextHandler(&log, nil))
		opts = *o
	})
	file := func() string {
		b, err := os.ReadFile(opts.PushTokens)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	enrol := func(node, push string) {
		t.Helper()
		d := newDevice(t, node)
		done := h.enrol()
		r := d.request(t, recv(t, h.ui.qr).Code)
		r.PushToken = push
		if _, err := h.desk.Enrol(d.node, r); err != nil {
			t.Fatal(err)
		}
		recv(t, h.ui.asked)
		if e := recv(t, done); e.err != nil {
			t.Fatal(e.err)
		}
	}
	enrol("nA", tokenA)
	if fi, err := os.Stat(opts.PushTokens); err != nil || fi.Mode().Perm() != 0o600 || !strings.Contains(file(), tokenA) {
		t.Fatalf("file of the tokens: %v, %v", fi, err)
	}
	h.ui.name = "geraet-ohne"
	enrol("nB", "../../other/path-0000")
	if strings.Contains(file(), "other") {
		t.Error("the daemon stores a token that is not valid")
	}
	if contains(t, h.desk.Devices(), tokenA) || contains(t, h.events, tokenA) {
		t.Error("the configuration or the audit log holds the token")
	}

	opts.Devices = h.desk.Devices()
	fp := DeviceFingerprint(opts.Devices[0].Key, opts.Devices[0].PlainKey)
	if err := SavePushTokens(opts.PushTokens, map[string]string{fp: tokenA, "00ff": tokenB}); err != nil {
		t.Fatal(err)
	}
	again, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.pushTokens) != 1 {
		t.Error("the daemon keeps the token of a device that is not in the list")
	}
	again.Open(request("r1"), h.clk.Now().Add(time.Minute))
	if got := n.want(t, 1); got[0] != tokenA {
		t.Error("the restarted daemon uses another token")
	}

	if _, err := h.desk.Remove("geraet-beispiel"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(file(), tokenA) {
		t.Error("the file still holds the token of the removed device")
	}
	h.open(request("r2"))
	n.want(t, 0)
	if strings.Contains(log.String(), tokenA) || strings.Contains(log.String(), "other/path") {
		t.Error("the log holds a token")
	}
}

// G68: a broken file costs the notices only. The log does not show its
// content.
func TestPushTokensBroken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "push-tokens.json")
	if err := os.WriteFile(path, []byte(`{"x": `+tokenA), 0o600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	a := newDevice(t, "nA")
	h := newHarness(t, func(o *Options) {
		o.Devices, o.PushTokens = []config.Device{a.entry("geraet-a")}, path
		o.Logger = slog.New(slog.NewTextHandler(&log, nil))
	})
	if h.open(request("r1")); !strings.Contains(log.String(), "no device gets a notice") || strings.Contains(log.String(), tokenA) {
		t.Errorf("log = %s", log.String())
	}
}

// T73 (steps 1, 2 and 4), D111, D135: the notice names the world of a request
// from a VM, else the project, and the number of the waiting requests at the
// time of sending. The name has no control character and at most 64 characters.
func TestNoticeContent(t *testing.T) {
	local := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt", Cwd: "/srv/beispiel"}
	vm := session.Facts{SessionID: "s-1", Origin: session.OriginVM, Project: "beispielprojekt", World: "welt-a", VMName: "vm-beispiel"}
	named := func(name string) session.Facts { f := local; f.Project = name; return f }
	noWorld := vm
	noWorld.World = ""
	for name, tt := range map[string]struct {
		facts   session.Facts
		waiting func() int
		want    string
		count   int
	}{
		"from a world":            {vm, func() int { return 1 }, "welt-a", 1},
		"local, two more wait":    {local, func() int { return 3 }, "beispielprojekt", 3},
		"no count":                {local, nil, "beispielprojekt", 1},
		"the own request counts":  {local, func() int { return 0 }, "beispielprojekt", 1},
		"control characters":      {named("bei\x00spiel\n\u202eprojekt\u2028"), nil, "beispielprojekt", 1},
		"64 characters":           {named(strings.Repeat("ä", 64)), nil, strings.Repeat("ä", 64), 1},
		"more than 64 characters": {named("\n" + strings.Repeat("ä", 80)), nil, strings.Repeat("ä", 64), 1},
		"a VM without its world":  {noWorld, nil, "", 1},
	} {
		t.Run(name, func(t *testing.T) {
			n := &notices{sent: make(chan string, 10)}
			a := newDevice(t, "nA")
			h := newHarness(t, func(o *Options) {
				o.Notifier, o.Waiting, o.Devices = n, tt.waiting, []config.Device{a.entry("geraet-a")}
				o.PushTokens = filepath.Join(t.TempDir(), "push-tokens.json")
				if err := SavePushTokens(o.PushTokens, map[string]string{DeviceFingerprint(a.pub, a.ppub): tokenA}); err != nil {
					t.Fatal(err)
				}
			})
			r := request("r1")
			r.Verified = tt.facts
			ticket := h.open(r)
			h.waitTimer()
			h.clk.Advance(NoticeDelay)
			n.want(t, 1)
			if got := n.content(); got.Name != tt.want || got.Waiting != tt.count || !got.Expires.Equal(ticket.deadline) {
				t.Errorf("notice = %+v, want %q and %d", got, tt.want, tt.count)
			}
		})
	}
}

// D119: the decision of a device names the time of its notice.
func TestDecisionNamesNotice(t *testing.T) {
	a := newDevice(t, "nA")
	h, n := noticeDesk(t, func() bool { return true }, map[string]*softDevice{tokenA: a})
	ticket := h.open(request("r1"))
	n.want(t, 1)
	at := h.clk.Now().UnixNano()
	_, b := h.view(a)
	h.clk.Advance(MinDelay)
	if _, err := h.desk.Decide("nA", "r1", sign(t, a.plain, DomainReject, deny(b))); err != nil {
		t.Fatal(err)
	}
	if d := recv(t, ticket.Decided()).Device; d.NoticeSentAt != at || d.DecidedVia != audit.DecidedDevice {
		t.Errorf("device = %+v, want the notice at %d", d, at)
	}
}
