package broker

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/fakeui"
	"github.com/seletz/passierschein/internal/approval/queue"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/device/devicetest"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
	"github.com/seletz/passierschein/internal/token"
)

// deviceHarness is a broker with the queue, the desk and devices in
// software.
type deviceHarness struct {
	*harness
	desk *device.Desk
}

func withDevices(t *testing.T, devices []*devicetest.Device, opts ...harnessOption) *deviceHarness {
	t.Helper()
	return withNotifier(t, nil, devices, opts...)
}

// withNotifier is withDevices with a push service. Each device has a token.
func withNotifier(t *testing.T, n device.Notifier, devices []*devicetest.Device, opts ...harnessOption) *deviceHarness {
	t.Helper()
	h := &deviceHarness{}
	var q *queue.Queue
	opts = append(opts, withMode(approval.ModeApp), withUI(func(rec *fakeui.Recorder, clk *clock.Fake) approval.UI {
		q = queue.New(rec, clk, 0)
		return q
	}))
	h.harness = newHarness(t, opts...)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o := device.Options{Key: key, Store: config.NewFile("", nil), Clock: h.clk,
		URL: func(context.Context) string { return "" }, Record: h.b.RecordDevice, EndGrants: h.b.EndDeviceGrants}
	tokens := map[string]string{}
	for i, d := range devices {
		o.Devices = append(o.Devices, d.Entry("geraet-"+string(rune('a'+i))))
		tokens[d.Fingerprint()] = "aaaa0001aaaa"
	}
	if n != nil {
		o.Notifier, o.Waiting, o.PushTokens = n, h.b.Waiting, filepath.Join(t.TempDir(), "push-tokens.json")
		if err := device.SavePushTokens(o.PushTokens, tokens); err != nil {
			t.Fatal(err)
		}
	}
	if h.desk, err = device.New(o); err != nil {
		t.Fatal(err)
	}
	q.SetDevices(h.desk)
	h.b.SetDevices(h.desk.HasDevice)
	return h
}

// ask starts a request and waits until the Mac shows it.
func (h *deviceHarness) ask(s session.Session, texts ...string) <-chan result {
	h.t.Helper()
	n := len(h.rec.Requests())
	ch := h.async(context.Background(), s, newRequest(h.t, texts...))
	h.waitTimers(1)
	h.clk.Advance(h.cfg.Bundle.Window)
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) > n })
	return ch
}

// fetch returns the waiting request for the device.
func (h *deviceHarness) fetch(d *devicetest.Device) (device.Signed, error) {
	h.t.Helper()
	c, err := h.desk.Challenge(d.NodeID)
	if err != nil {
		h.t.Fatal(err)
	}
	return h.desk.Pending(d.NodeID, d.Fetch(c))
}

func (h *deviceHarness) view(d *devicetest.Device) device.Signed {
	h.t.Helper()
	s, err := h.fetch(d)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

func (h *deviceHarness) decide(d *devicetest.Device, view, decision device.Signed) error {
	_, err := h.desk.Decide(d.NodeID, d.Offer(view).RequestID, decision)
	return err
}

// macApproval is the answer of the human on the Mac.
func macApproval(req approval.Request) approval.Decision {
	d := approval.Decision{Version: approval.Version, Type: approval.TypeDecision, RequestID: req.RequestID, Outcome: approval.OutcomeApproved,
		TTLSeconds: req.Grant.TTLSeconds, Auth: &approval.AuthResult{Policy: "biometrics", OK: true}}
	for _, c := range req.Credentials {
		d.ApprovedCredentialIDs = append(d.ApprovedCredentialIDs, c.ID)
	}
	return d
}

func grantSeconds(gs []protocol.Grant) []int64 {
	var out []int64
	for _, g := range gs {
		out = append(out, g.RemainingSeconds)
	}
	return out
}

// T67 (steps 1 to 4), T78 (step 1), T81 (steps 1, 4 and 6), UC22: the device
// approves one of two entries with a shorter lifetime. The popup closes, the
// agent gets one value, and the audit log names the device.
func TestDeviceApproval(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyBlock())
	ch := h.ask(sess("s-1", "beispielprojekt"), refUser, refPass)
	view := h.view(phone)
	h.clk.Advance(device.MinDelay)
	o := phone.Offer(view)
	if len(o.Facts.Credentials) != 2 {
		t.Fatalf("offer = %+v", o.Facts)
	}
	id := ""
	for _, c := range o.Facts.Credentials {
		if c.Field == "password" {
			id = c.ID
		}
	}
	if err := h.decide(phone, view, phone.Approve(view, 900, id)); err != nil {
		t.Fatal(err)
	}
	r := h.wait(ch)
	if r.err != nil {
		t.Fatal(r.err)
	}
	if v := values(r.creds); len(v) != 1 || v[refPass] == "" {
		t.Errorf("%d values", len(v))
	}
	if c := entryCodes(r.creds); c[refUser] != protocol.CodeDenied {
		t.Errorf("codes = %v", c)
	}
	if g := h.grants(); len(g) != 1 || len(g[0].References) != 1 || grantSeconds(g)[0] > 900 {
		t.Errorf("grants = %+v", g)
	}
	ev := h.eventsOf(audit.EventDecision)
	if len(ev) != 1 || ev[0].Device == nil || ev[0].Device.DecidedVia != audit.DecidedDevice || ev[0].Device.Name != "geraet-a" || ev[0].Device.KeyFingerprint != phone.Fingerprint() {
		t.Fatalf("decision in the audit log = %+v", ev)
	}
	if err := device.Verify(phone.Key, device.DomainApproval, device.Signed{Payload: []byte(ev[0].Device.Binding), Signature: ev[0].Device.Signature}); err != nil {
		t.Errorf("the stored signature: %v", err)
	}
	for _, value := range values(r.creds) {
		if strings.Contains(string(view.Payload), value) || strings.Contains(h.logs.String(), value) || strings.Contains(mustJSON(t, h.events()), value) {
			t.Error("a value left the delivery")
		}
	}
	if v, err := h.inner.Verify(context.Background()); err != nil || !v.OK {
		t.Errorf("Verify() = %+v, %v", v, err)
	}
}

// T79 (steps 1 and 3), UC23: a rejection on the device ends the request with
// denied. A fetch alone is no decision.
func TestDeviceDeny(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyBlock(), fakeui.ReplyBlock())
	ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
	view := h.view(phone)
	if err := h.decide(phone, view, phone.Deny(view)); err != nil {
		t.Fatal(err)
	}
	if r := h.wait(ch); r.code() != protocol.CodeDenied {
		t.Errorf("answer = %s", r.code())
	}
	ev := h.eventsOf(audit.EventDenial)
	if len(ev) != 1 || ev[0].Device == nil || ev[0].Device.Name != "geraet-a" || len(h.eventsOf(audit.EventDelivery)) != 0 {
		t.Errorf("events = %+v", ev)
	}

	ch = h.ask(sess("s-2", "beispielprojekt"), refPass)
	h.view(phone)
	h.clk.Advance(approval.DeviceTimeout)
	if r := h.wait(ch); r.code() != protocol.CodeTimeout {
		t.Errorf("answer = %s", r.code())
	}
	if len(h.grants()) != 0 {
		t.Error("a grant exists")
	}
}

// T78 (step 2), T81 (step 1): the Mac decides first. The device gets "already
// decided", and the audit log names the Mac.
func TestMacDecidesFirst(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	viewed := make(chan struct{})
	h.rec.Enqueue(fakeui.ReplyFunc(func(req approval.Request) approval.Decision {
		<-viewed
		return approval.Decision{Version: approval.Version, Type: approval.TypeDecision, RequestID: req.RequestID, Outcome: approval.OutcomeDenied}
	}))
	ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
	view := h.view(phone)
	h.clk.Advance(device.MinDelay)
	close(viewed)
	if r := h.wait(ch); r.code() != protocol.CodeDenied {
		t.Errorf("answer = %s", r.code())
	}
	if err := h.decide(phone, view, phone.Approve(view, 900, "c1")); !errors.Is(err, device.ErrDecided) {
		t.Errorf("late approval: %v", err)
	}
	ev := h.eventsOf(audit.EventDenial)
	if len(ev) != 1 || ev[0].Device == nil || ev[0].Device.DecidedVia != audit.DecidedMac || len(h.grants()) != 0 {
		t.Errorf("events = %+v, %d grants", ev, len(h.grants()))
	}
}

// T78 (step 3), D114: Mac and device decide at the same time. There is
// exactly one decision, and the device learns the truth about its own one.
func TestMacAndDeviceDecideTogether(t *testing.T) {
	phone := devicetest.New(t, "nA")
	for range 20 {
		h := withDevices(t, []*devicetest.Device{phone})
		both := make(chan struct{})
		h.rec.Enqueue(fakeui.ReplyFunc(func(req approval.Request) approval.Decision {
			<-both
			return approval.Decision{Version: approval.Version, Type: approval.TypeDecision, RequestID: req.RequestID, Outcome: approval.OutcomeDenied}
		}))
		ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
		view := h.view(phone)
		h.clk.Advance(device.MinDelay)
		yes := phone.Approve(view, 900, "c1")
		close(both)
		err := h.decide(phone, view, yes)
		r := h.wait(ch)
		approved := r.err == nil
		if approved != (err == nil) {
			t.Fatalf("the device gets %v, the agent %s", err, r.code())
		}
		if n := len(h.eventsOf(audit.EventDecision)) + len(h.eventsOf(audit.EventDenial)); n != 1 {
			t.Fatalf("%d decisions in the audit log", n)
		}
		if approved != (len(h.grants()) == 1) {
			t.Fatalf("approved = %v, %d grants", approved, len(h.grants()))
		}
	}
}

// T72 (steps 2, 4 and 5), D113: the deadline ends the request for the Mac and
// the device, also if the Mac answers after a sleep.
func TestDeviceDeadline(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyBlock())
	ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
	view := h.view(phone)
	h.clk.Advance(approval.DeviceTimeout + time.Second)
	if r := h.wait(ch); r.code() != protocol.CodeTimeout {
		t.Errorf("answer = %s", r.code())
	}
	if err := h.decide(phone, view, phone.Approve(view, 900, "c1")); !errors.Is(err, device.ErrExpired) {
		t.Errorf("late approval: %v", err)
	}

	h.rec.Enqueue(fakeui.ReplyFunc(func(req approval.Request) approval.Decision {
		h.clk.Advance(approval.DeviceTimeout + time.Second)
		return macApproval(req)
	}))
	if r := h.wait(h.ask(sess("s-2", "beispielprojekt"), refPass)); r.code() != protocol.CodeTimeout || len(h.grants()) != 0 {
		t.Errorf("answer = %s, %d grants", r.code(), len(h.grants()))
	}
	if h.rec.Requests()[0].TimeoutSeconds != int(approval.DeviceTimeout/time.Second) {
		t.Errorf("TimeoutSeconds = %d", h.rec.Requests()[0].TimeoutSeconds)
	}
}

// UC22, D65: a device approves a command of dev. The grant belongs to the
// device.
func TestDeviceApprovesCommand(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyBlock())
	done := make(chan execResult, 1)
	go func() {
		done <- h.exec(sess("s-1", "beispielprojekt"), execReq(t, "/usr/bin/psql", []string{"-h", "datenbank-dev"}, "PGPASSWORD", refPass))
	}()
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) == 1 })
	view := h.view(phone)
	o := phone.Offer(view)
	if o.Facts.Command == nil || o.Facts.Command.Program != "/usr/bin/psql" {
		t.Errorf("offer = %+v", o.Facts)
	}
	h.clk.Advance(device.MinDelay)
	if err := h.decide(phone, view, phone.Approve(view, o.Facts.Lifetimes[0], o.Facts.Credentials[0].ID)); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.err != nil {
			t.Error(r.err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request did not end")
	}
	if ev := h.eventsOf(audit.EventDecision); len(ev) != 1 || ev[0].Device == nil || ev[0].Device.Name != "geraet-a" {
		t.Errorf("decisions = %+v", ev)
	}
	if n := h.b.EndDeviceGrants("other"); n != 0 {
		t.Errorf("another device ends %d grants", n)
	}
	if n := h.b.EndDeviceGrants(phone.Fingerprint()); n != 1 {
		t.Errorf("%d grants of the device", n)
	}
}

// sentNotices is a faked push service.
type sentNotices chan device.Notice

func (c sentNotices) Notify(_ context.Context, _ token.Token, n device.Notice) error {
	c <- n
	return nil
}

// T73 (steps 1 and 2), D135: the notice counts the open request and each one in
// the queue, also a command. A request that leaves the queue does not count.
func TestNoticeCountsWaitingRequests(t *testing.T) {
	phone := devicetest.New(t, "nA")
	sent := make(sentNotices, 10)
	h := withNotifier(t, sent, []*devicetest.Device{phone}, withConfig(worldsYAML("")))
	h.rec.Enqueue(fakeui.ReplyBlock(), fakeui.ReplyBlock(), fakeui.ReplyBlock())
	notice := func(waiting int, name string) {
		t.Helper()
		h.waitTimers(2) // the deadline and the notice
		h.clk.Advance(device.NoticeDelay)
		select {
		case n := <-sent:
			if n.Waiting != waiting || n.Name != name {
				t.Errorf("notice = %+v, want %d and %q", n, waiting, name)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("no notice")
		}
	}
	waiting := func(n int) {
		t.Helper()
		h.waitFor("the queue", func() bool { return h.b.Waiting() == n })
	}
	command := func(ctx context.Context, id string) <-chan execResult {
		req := execReq(t, "/usr/bin/psql", nil, "PGPASSWORD", refPass)
		req.ID = "x-" + id
		ch := make(chan execResult, 1)
		go func() {
			c, e := h.b.RequestExec(ctx, sess(id, "beispielprojekt"), req)
			ch <- execResult{c, e}
		}()
		return ch
	}
	deny := func(popup int) {
		t.Helper()
		h.waitFor("the popup", func() bool { return len(h.rec.Requests()) == popup })
		view := h.view(phone)
		if err := h.decide(phone, view, phone.Deny(view)); err != nil {
			t.Fatal(err)
		}
	}

	waiting(0)
	first := h.ask(vmSess("s-1"), refPass)
	waiting(1)
	notice(1, "welt-a")
	second := command(context.Background(), "s-2")
	waiting(2)
	third := command(context.Background(), "s-3")
	waiting(3)
	ctx, cancel := context.WithCancel(context.Background())
	gone := command(ctx, "s-4")
	waiting(4)
	cancel()
	h.end(gone)
	waiting(3)

	deny(1)
	if r := h.wait(first); r.code() != protocol.CodeDenied {
		t.Errorf("first answer = %s", r.code())
	}
	h.waitFor("the second popup", func() bool { return len(h.rec.Requests()) == 2 })
	notice(2, "beispielprojekt")
	deny(2)
	deny(3)
	h.end(second)
	h.end(third)
	waiting(0)
}

// UC23, D119: a device rejects a command.
func TestDeviceDeniesCommand(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyBlock())
	done := make(chan execResult, 1)
	go func() {
		done <- h.exec(sess("s-1", "beispielprojekt"), execReq(t, "/usr/bin/psql", nil, "PGPASSWORD", refPass))
	}()
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) == 1 })
	view := h.view(phone)
	if err := h.decide(phone, view, phone.Deny(view)); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.code() != protocol.CodeDenied {
			t.Errorf("answer = %s", r.code())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request did not end")
	}
	if ev := h.eventsOf(audit.EventDenial); len(ev) != 1 || ev[0].Device == nil || ev[0].Device.Name != "geraet-a" {
		t.Errorf("denials = %+v", ev)
	}
}

// T77 (step 5), D105: requests from two worlds wait one after the other. One
// device decides both.
func TestDeviceDecidesTwoWorlds(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone}, withConfig(worldsYAML("")+"  - name: welt-b\n    projects: [beispielprojekt]\n"))
	h.rec.Enqueue(fakeui.ReplyBlock(), fakeui.ReplyBlock())
	inWorld := func(id, world string) session.Session {
		return session.Session{Name: "beispiel", Facts: session.Facts{SessionID: session.ID(id), Origin: session.OriginVM, Project: "beispielprojekt",
			World: world, NodeID: "nVM" + id, VMName: "vm-beispiel", Tags: []string{"tag:agent"}}}
	}
	first := h.ask(inWorld("s-1", "welt-a"), refPass)
	second := h.async(context.Background(), inWorld("s-2", "welt-b"), newRequest(t, refUser))
	h.waitTimers(2)
	h.clk.Advance(h.cfg.Bundle.Window)
	for i, ch := range []<-chan result{first, second} {
		h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) == i+1 })
		view := h.view(phone)
		h.clk.Advance(device.MinDelay)
		if err := h.decide(phone, view, phone.Approve(view, 900, "c1")); err != nil {
			t.Fatal(err)
		}
		if r := h.wait(ch); r.err != nil {
			t.Fatal(r.err)
		}
	}
	ev := h.eventsOf(audit.EventDecision)
	if len(ev) != 2 || ev[0].Verified.World != "welt-a" || ev[1].Verified.World != "welt-b" {
		t.Fatalf("decisions = %+v", ev)
	}
	for _, e := range ev {
		if e.Device == nil || e.Device.Name != "geraet-a" {
			t.Errorf("device = %+v", e.Device)
		}
	}
}

// start runs a command and waits until the Mac and the device show it.
func (h *deviceHarness) start(s session.Session, req *protocol.RequestExec) <-chan execResult {
	h.t.Helper()
	n := len(h.rec.Requests())
	h.rec.Enqueue(fakeui.ReplyBlock())
	done := make(chan execResult, 1)
	go func() { done <- h.exec(s, req) }()
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) > n })
	return done
}

func (h *deviceHarness) end(done <-chan execResult) execResult {
	h.t.Helper()
	select {
	case r := <-done:
		return r
	case <-time.After(10 * time.Second):
		h.t.Fatal("the request did not end")
		return execResult{}
	}
}

// T76 (steps 2, 3, 4 and 6), T90 (the facts for the card), D115, D136: a
// device approves a command of test and prod with the rules of the Mac. The
// offer names the environment and the complete command.
func TestDeviceKeepsRulesOfEnvironment(t *testing.T) {
	long := []string{"-h", "datenbank", "-c", strings.Repeat("select 1; ", 300)}
	for name, tt := range map[string]struct {
		env      []string
		want     config.Environment
		binding  approval.Binding
		lifetime int64
	}{
		"test":         {[]string{"PGPASSWORD", refTest}, config.EnvTest, approval.BindingProgram, 1800},
		"prod":         {[]string{"PGPASSWORD", refProd}, config.EnvProd, approval.BindingCommand, 0},
		"dev and prod": {[]string{"PGUSER", refPass, "PGPASSWORD", refProd}, config.EnvProd, approval.BindingCommand, 0},
	} {
		t.Run(name, func(t *testing.T) {
			phone := devicetest.New(t, "nA")
			h := withDevices(t, []*devicetest.Device{phone}, withConfig(prodOn))
			s := sess("s-1", "beispielprojekt")
			done := h.start(s, execReq(t, "/usr/bin/psql", long, tt.env...))
			view := h.view(phone)
			f := phone.Offer(view).Facts
			var ids []string
			for _, c := range f.Credentials {
				ids = append(ids, c.ID)
			}
			if c := f.Command; f.Environment != tt.want || c.Program != "/usr/bin/psql" || !slices.Equal(c.Args, long) || c.Directory != projectDir || c.Binding != tt.binding {
				t.Errorf("offer = %s, %+v", f.Environment, c)
			}
			if (len(f.Lifetimes) == 0) != (tt.lifetime == 0) || len(ids) != len(tt.env)/2 {
				t.Errorf("lifetimes %v, %d entries", f.Lifetimes, len(ids))
			}
			// The device cannot get a longer or another lifetime.
			h.clk.Advance(device.MinDelay)
			if err := h.decide(phone, view, phone.Approve(view, 4*3600, ids...)); err == nil {
				t.Error("a device gives a lifetime that was not offered")
			}
			if len(h.grants()) != 0 || h.be.Reads() != 0 {
				t.Error("the rejected approval has an effect")
			}
			view = h.view(phone)
			h.clk.Advance(device.MinDelay)
			if err := h.decide(phone, view, phone.Approve(view, tt.lifetime, ids...)); err != nil {
				t.Fatal(err)
			}
			if r := h.end(done); r.err != nil {
				t.Fatal(r.err)
			}
			gs := h.grants()
			if tt.lifetime > 0 {
				if len(gs) != 1 {
					t.Errorf("%d grants, want 1", len(gs))
				}
				return
			}
			if len(gs) != 0 {
				t.Error("a grant for prod stays")
			}
			// Step 3: the same command needs a new approval.
			again := h.start(s, execReq(t, "/usr/bin/psql", long, tt.env...))
			if err := h.decide(phone, h.view(phone), phone.Deny(h.view(phone))); err != nil {
				t.Fatal(err)
			}
			if r := h.end(again); r.code() != protocol.CodeDenied {
				t.Errorf("second command: %s", r.code())
			}
		})
	}
}

// T76 (steps 5, 7 and 8), D115, D136: what the daemon refuses before the
// approval reaches neither the Mac nor a device. So each request on a device
// has a project (D28).
func TestDeviceSeesNoRefusedRequest(t *testing.T) {
	prod := func(h *deviceHarness) protocol.Code {
		return h.exec(sess("s-1", "beispielprojekt"), execReq(h.t, "/usr/bin/psql", nil, "PGPASSWORD", refProd)).code()
	}
	for name, tt := range map[string]struct {
		config string
		run    func(h *deviceHarness) protocol.Code
		want   protocol.Code
	}{
		"prod is off": {"", prod, protocol.CodeNotAllowed},
		"a world without test": {worldsYAML(""), func(h *deviceHarness) protocol.Code {
			return h.exec(vmSess("s-1"), execReq(h.t, "/usr/bin/psql", nil, "PGPASSWORD", refTest)).code()
		}, protocol.CodeNotAllowed},
		"request_credentials for test": {"", func(h *deviceHarness) protocol.Code {
			return h.do(sess("s-1", "beispielprojekt"), refTest).code()
		}, protocol.CodeExecRequired},
		"a VM of an unknown world": {worldsYAML(""), func(h *deviceHarness) protocol.Code {
			vm := vmSess("s-1")
			vm.Facts.World = "welt-x"
			return h.do(vm, refPass).code()
		}, protocol.CodeNotAllowed},
		"a directory without a project": {"", func(h *deviceHarness) protocol.Code {
			return h.do(sess("s-1", ""), refPass).code()
		}, protocol.CodeNotAllowed},
	} {
		t.Run(name, func(t *testing.T) {
			phone := devicetest.New(t, "nA")
			h := withDevices(t, []*devicetest.Device{phone}, withConfig(tt.config))
			if got := tt.run(h); got != tt.want {
				t.Errorf("answer = %s, want %s", got, tt.want)
			}
			if _, err := h.fetch(phone); !errors.Is(err, device.ErrNothing) || h.approvals() != 0 {
				t.Errorf("the device gets a request: %v; %d popups", err, h.approvals())
			}
		})
	}
}

// T72 (step 5), T80, D113: until G63 and G36 have an answer, a request has two
// minutes with and without a device. After that, the answer A5 applies: five
// minutes with a device; then only [approval.DeviceTimeout] changes.
func TestDeadlineNeedsDevice(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyDeny(), fakeui.ReplyDeny())
	h.wait(h.ask(sess("s-1", "beispielprojekt"), refPass))
	if _, err := h.desk.Remove("geraet-a"); err != nil {
		t.Fatal(err)
	}
	h.wait(h.ask(sess("s-2", "beispielprojekt"), refPass))
	if r := h.rec.Requests(); r[0].TimeoutSeconds != 120 || r[1].TimeoutSeconds != 120 {
		t.Errorf("deadlines = %d, %d", r[0].TimeoutSeconds, r[1].TimeoutSeconds)
	}
}

// T80, UC24, D120: the removal of a device ends its grant only, its open view
// is worthless, and the old entries still name it.
func TestRemovedDeviceEndsGrants(t *testing.T) {
	a, b := devicetest.New(t, "nA"), devicetest.New(t, "nB")
	h := withDevices(t, []*devicetest.Device{a, b})
	h.rec.Enqueue(fakeui.ReplyBlock(), fakeui.ReplyFunc(macApproval), fakeui.ReplyBlock())
	ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
	view := h.view(a)
	h.clk.Advance(device.MinDelay)
	if err := h.decide(a, view, a.Approve(view, 14400, "c1")); err != nil {
		t.Fatal(err)
	}
	if r := h.wait(ch); r.err != nil {
		t.Fatal(r.err)
	}
	if r := h.wait(h.ask(sess("s-2", "beispielprojekt"), refUser)); r.err != nil {
		t.Fatal(r.err)
	}
	ch = h.ask(sess("s-3", "beispielprojekt"), refObj)
	view = h.view(a)
	h.clk.Advance(device.MinDelay)

	res, err := h.desk.Remove("geraet-a")
	if err != nil || res.EndedGrants != 1 {
		t.Errorf("Remove() = %+v, %v", res, err)
	}
	if g := h.grants(); len(g) != 1 || g[0].References[0].String() != refUser {
		t.Errorf("grants = %+v", g)
	}
	if err := h.decide(a, view, a.Approve(view, 900, "c1")); !errors.Is(err, device.ErrRejected) {
		t.Errorf("decision of the removed device: %v", err)
	}
	view = h.view(b)
	if err := h.decide(b, view, b.Deny(view)); err != nil {
		t.Errorf("device B: %v", err)
	}
	h.wait(ch)
	if ev := h.eventsOf(audit.EventDecision); len(ev) != 2 || ev[0].Device.Name != "geraet-a" || ev[1].Device.DecidedVia != audit.DecidedMac {
		t.Errorf("decisions = %+v", ev)
	}
	if len(h.eventsOf(audit.EventRevocation)) != 1 || len(h.eventsOf(audit.EventDeviceRemoved)) != 1 {
		t.Error("the removal is not in the audit log")
	}
}

// D120: a device that is removed between its decision and the grant gets no
// grant.
func TestNoGrantForRemovedDevice(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.b.SetDevices(func(string) bool { return false })
	h.rec.Enqueue(fakeui.ReplyBlock())
	ch := h.ask(sess("s-1", "beispielprojekt"), refPass)
	view := h.view(phone)
	h.clk.Advance(device.MinDelay)
	if err := h.decide(phone, view, phone.Approve(view, 900, "c1")); err != nil {
		t.Fatal(err)
	}
	if r := h.wait(ch); r.code() != protocol.CodeDenied || len(h.grants()) != 0 || len(h.eventsOf(audit.EventDelivery)) != 0 {
		t.Errorf("answer = %s, %d grants", r.code(), len(h.grants()))
	}
}

// D120, T80: the same for a command. It gets no grant and no value.
func TestNoCommandForRemovedDevice(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.b.SetDevices(func(string) bool { return false })
	h.rec.Enqueue(fakeui.ReplyBlock())
	done := make(chan execResult, 1)
	go func() {
		done <- h.exec(sess("s-1", "beispielprojekt"), execReq(t, "/usr/bin/psql", nil, "PGPASSWORD", refPass))
	}()
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) == 1 })
	view := h.view(phone)
	o := phone.Offer(view)
	h.clk.Advance(device.MinDelay)
	if err := h.decide(phone, view, phone.Approve(view, o.Facts.Lifetimes[0], o.Facts.Credentials[0].ID)); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.code() != protocol.CodeDenied || len(h.grants()) != 0 || len(h.eventsOf(audit.EventGrant))+len(h.eventsOf(audit.EventDelivery)) != 0 {
			t.Errorf("answer = %s, %d grants", r.code(), len(h.grants()))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request did not end")
	}
	if ev := h.eventsOf(audit.EventDenial); len(ev) != 1 || ev[0].Device == nil || ev[0].Device.Name != "geraet-a" {
		t.Errorf("denials = %+v", ev)
	}
}

// T80, D120: the human removes the device while the backend reads the value of
// a grant for one delivery. The store does not hold this grant, so the removal
// does not end it. The agent gets no value all the same.
func TestRemovedDuringSingleDelivery(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone}, withLifetime(""), withConfig("environments:\n  dev:\n    grant_lifetime: 0s\n"))
	slow := newSlow(h.be)
	slow.onRead = true
	h.b.be = slow
	h.rec.Enqueue(fakeui.ReplyBlock())
	done := make(chan execResult, 1)
	go func() {
		done <- h.exec(sess("s-1", "beispielprojekt"), execReq(t, "/usr/bin/psql", nil, "PGPASSWORD", refPass))
	}()
	h.waitFor("the popup on the Mac", func() bool { return len(h.rec.Requests()) == 1 })
	view := h.view(phone)
	h.clk.Advance(device.MinDelay)
	if err := h.decide(phone, view, phone.Approve(view, 0, phone.Offer(view).Facts.Credentials[0].ID)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-slow.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the backend reads no value")
	}
	if _, err := h.desk.Remove("geraet-a"); err != nil {
		t.Fatal(err)
	}
	close(slow.release)
	select {
	case r := <-done:
		if r.code() != protocol.CodeDenied {
			t.Errorf("answer = %q, want %s", r.code(), protocol.CodeDenied)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request did not end")
	}
	if n := len(h.eventsOf(audit.EventDelivery)); n != 0 {
		t.Errorf("%d deliveries after the removal", n)
	}
	if n := len(h.eventsOf(audit.EventExpiry)); n != 1 {
		t.Errorf("%d ends of the grant in the audit log, want 1", n)
	}
}

// D109: a UI cannot claim the decision of a device.
func TestUICannotClaimDevice(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyFunc(func(req approval.Request) approval.Decision {
		return approval.Decision{Version: approval.Version, Type: approval.TypeDecision, RequestID: req.RequestID, Outcome: approval.OutcomeApproved,
			ApprovedCredentialIDs: []string{"c1"}, TTLSeconds: 900, Auth: &approval.AuthResult{Policy: approval.PolicyDevice, OK: true},
			Device: &audit.Device{DecidedVia: audit.DecidedDevice, Name: "geraet-a", KeyFingerprint: phone.Fingerprint()}}
	}))
	if r := h.wait(h.ask(sess("s-1", "beispielprojekt"), refPass)); r.code() != protocol.CodeUIFailed || len(h.grants()) != 0 {
		t.Errorf("answer = %s", r.code())
	}
}

// D114: without a usable UI on the Mac the request ends, also if a device
// waits.
func TestUIFailureEndsDeviceRequest(t *testing.T) {
	phone := devicetest.New(t, "nA")
	h := withDevices(t, []*devicetest.Device{phone})
	h.rec.Enqueue(fakeui.ReplyFail(errors.New("test")))
	if r := h.wait(h.ask(sess("s-1", "beispielprojekt"), refPass)); r.code() != protocol.CodeUIFailed {
		t.Errorf("answer = %s", r.code())
	}
	if _, err := h.fetch(phone); !errors.Is(err, device.ErrNothing) {
		t.Errorf("Pending() = %v", err)
	}
}

// T80, D120, D136: the device approves a command of test or prod, and the
// human removes it before the grant or while the backend reads the value. The
// agent gets no value, and the audit log names no delivery. Each grant of the
// audit log has an end.
func TestRemovedDeviceGetsNoCommand(t *testing.T) {
	for name, tt := range map[string]struct {
		ref      string
		lifetime int64
		during   bool // remove the device while the backend reads
	}{
		"prod before the grant":    {refProd, 0, false},
		"prod during the delivery": {refProd, 0, true},
		"test before the grant":    {refTest, 1800, false},
		"test during the delivery": {refTest, 1800, true},
	} {
		t.Run(name, func(t *testing.T) {
			phone := devicetest.New(t, "nA")
			h := withDevices(t, []*devicetest.Device{phone}, withConfig(prodOn))
			slow := newSlow(h.be)
			slow.onRead = true
			h.b.be = slow
			if !tt.during {
				h.b.SetDevices(func(string) bool { return false })
			}
			done := h.start(sess("s-1", "beispielprojekt"), execReq(t, "/usr/bin/psql", []string{"-l"}, "PGPASSWORD", tt.ref))
			view := h.view(phone)
			h.clk.Advance(device.MinDelay)
			if err := h.decide(phone, view, phone.Approve(view, tt.lifetime, "c1")); err != nil {
				t.Fatal(err)
			}
			want := 0
			if tt.during {
				want = 1
				select {
				case <-slow.entered:
				case <-time.After(10 * time.Second):
					t.Fatal("the backend reads no value")
				}
				if _, err := h.desk.Remove("geraet-a"); err != nil {
					t.Fatal(err)
				}
			}
			close(slow.release)
			if r := h.end(done); r.code() != protocol.CodeDenied {
				t.Errorf("answer = %s, want %s", r.code(), protocol.CodeDenied)
			}
			if n := len(h.eventsOf(audit.EventDelivery)); n != 0 || len(h.grants()) != 0 {
				t.Errorf("%d deliveries and %d grants after the removal", n, len(h.grants()))
			}
			grants := len(h.eventsOf(audit.EventGrant))
			ends := len(h.eventsOf(audit.EventExpiry)) + len(h.eventsOf(audit.EventRevocation))
			if grants != want || ends != want {
				t.Errorf("%d grants and %d ends in the audit log, want %d", grants, ends, want)
			}
		})
	}
}
