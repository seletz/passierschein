package queue_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"path/filepath"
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
	"github.com/seletz/passierschein/internal/token"
)

// sleepyClock is the clock of a Mac that slept: the time of the day moves,
// but no timer fires.
type sleepyClock struct{ *clock.Fake }

type deadTimer struct{}

func (deadTimer) C() <-chan time.Time { return nil }
func (deadTimer) Stop() bool          { return true }

func (sleepyClock) NewTimer(time.Duration) clock.Timer { return deadTimer{} }

func devRequest(id string) approval.Request {
	return approval.Request{Version: approval.Version, Type: approval.TypeRequest, RequestID: id, Grant: approval.GrantProposal{TTLSeconds: 900},
		Credentials: []approval.Credential{{ID: "c1", Vault: "beispiel.app.k8s-dev", Title: "datenbank-dev", Field: "password", Environment: config.EnvDev}}}
}

func newDesk(t *testing.T, clk clock.Clock, phone *devicetest.Device, change ...func(*device.Options)) *device.Desk {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o := device.Options{Key: key, Devices: []config.Device{phone.Entry("geraet-a")},
		Store: config.NewFile("", nil), URL: func(context.Context) string { return "" }, Record: func(audit.Event) error { return nil }, Clock: clk}
	for _, c := range change {
		c(&o)
	}
	d, err := device.New(o)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// D113, D114, T72 (step 4): how a request ends on the Mac, and what a device
// hears that decides after it.
func TestQueueEndOnMac(t *testing.T) {
	approve := fakeui.ReplyApprove(900, "c1")
	for _, tt := range []struct {
		name    string
		sleep   bool
		reply   fakeui.Reply
		outcome approval.Outcome // empty: an error
		place   audit.DecidedVia
		device  error
	}{
		{"approved", false, approve, approval.OutcomeApproved, audit.DecidedMac, device.ErrDecided},
		{"denied", false, fakeui.ReplyDeny(), approval.OutcomeDenied, audit.DecidedMac, device.ErrDecided},
		{"timeout of the UI", false, fakeui.ReplyTimeout(), approval.OutcomeTimeout, "", device.ErrExpired},
		{"approved after a sleep", true, approve, approval.OutcomeTimeout, "", device.ErrExpired},
		{"the UI fails", false, fakeui.ReplyFail(errors.New("test")), "", "", device.ErrExpired},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clk := sleepyClock{clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))}
			phone := devicetest.New(t, "nA")
			desk := newDesk(t, clk, phone)
			var view device.Signed
			q := queue.New(fakeui.NewRecorder(func(ctx context.Context, req approval.Request) (approval.Decision, error) {
				c, err := desk.Challenge("nA")
				if err != nil {
					t.Error(err)
				}
				if view, err = desk.Pending("nA", phone.Fetch(c)); err != nil {
					t.Error(err)
				}
				if tt.sleep {
					clk.Advance(approval.DeviceTimeout + time.Second)
				}
				return tt.reply(ctx, req)
			}), clk, 0)
			q.SetDevices(desk)
			d, err := q.Approve(context.Background(), devRequest("r1"))
			if (err != nil) != (tt.outcome == "") || d.Outcome != tt.outcome {
				t.Fatalf("Approve() = %+v, %v", d, err)
			}
			if place := d.Device; (place == nil) != (tt.place == "") || (place != nil && place.DecidedVia != tt.place) {
				t.Errorf("place = %+v", place)
			}
			if _, err := desk.Decide("nA", "r1", phone.Deny(view)); !errors.Is(err, tt.device) {
				t.Errorf("late decision of the device: %v, want %v", err, tt.device)
			}
		})
	}
}

// T72 (step 5), T80, D113: the deadline of a request with a device does not
// follow the timeout of the Mac. Without a device, the timeout of the Mac
// counts again.
func TestQueueDeadlineWithDevice(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	desk := newDesk(t, clk, devicetest.New(t, "nA"))
	rec := fakeui.NewRecorder(fakeui.ReplyDeny())
	q := queue.New(rec, clk, 30*time.Second)
	q.SetDevices(desk)
	ask := func(want time.Duration) {
		t.Helper()
		rec.Enqueue(fakeui.ReplyDeny())
		if _, err := q.Approve(context.Background(), devRequest("r1")); err != nil {
			t.Fatal(err)
		}
		r := rec.Requests()
		if got := r[len(r)-1].TimeoutSeconds; got != int(want/time.Second) {
			t.Errorf("TimeoutSeconds = %d, want %v", got, want)
		}
	}
	ask(approval.DeviceTimeout)
	if _, err := desk.Remove("geraet-a"); err != nil {
		t.Fatal(err)
	}
	ask(30 * time.Second)
}

// lateClock has a timer that fires at the moment when the queue looks at it.
// atFire runs just before.
type lateClock struct {
	*clock.Fake
	atFire func()
}

type lateTimer struct{ c lateClock }

func (t lateTimer) C() <-chan time.Time {
	t.c.atFire()
	ch := make(chan time.Time, 1)
	ch <- t.c.Now()
	return ch
}
func (lateTimer) Stop() bool { return false }

func (c lateClock) NewTimer(time.Duration) clock.Timer { return lateTimer{c} }

// D113, D114, T72: a device decides in time, and the timer of the queue fires
// at the same moment. The answer to the device and the result are the same
// decision. The select takes one of the two at random, so the test repeats it.
func TestQueueDeviceAtDeadline(t *testing.T) {
	for range 30 {
		fake := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
		phone := devicetest.New(t, "nA")
		desk := newDesk(t, fake, phone)
		clk := lateClock{Fake: fake, atFire: func() {
			c, err := desk.Challenge("nA")
			if err != nil {
				t.Fatal(err)
			}
			view, err := desk.Pending("nA", phone.Fetch(c))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := desk.Decide("nA", "r1", phone.Deny(view)); err != nil {
				t.Fatal(err)
			}
		}}
		q := queue.New(fakeui.NewRecorder(fakeui.ReplyBlock()), clk, 0)
		q.SetDevices(desk)
		d, err := q.Approve(context.Background(), devRequest("r1"))
		if err != nil || d.Outcome != approval.OutcomeDenied || d.Device == nil || d.Device.DecidedVia != audit.DecidedDevice {
			t.Fatalf("Approve() = %+v, %v, but the device decided", d, err)
		}
	}
}

// D109, D119: without devices a decision names no place, also if the UI
// claims one.
func TestQueueWithoutDevices(t *testing.T) {
	q := queue.New(fakeui.NewRecorder(func(context.Context, approval.Request) (approval.Decision, error) {
		return approval.Decision{Outcome: approval.OutcomeApproved, Device: &audit.Device{DecidedVia: audit.DecidedDevice}}, nil
	}), clock.NewFake(time.Unix(0, 0)), 0)
	if d, err := q.Approve(context.Background(), devRequest("r1")); err != nil || d.Device != nil {
		t.Errorf("Approve() = %+v, %v", d, err)
	}
}

// notices is a faked push service.
type notices chan time.Time

func (n notices) Notify(_ context.Context, _ token.Token, notice device.Notice) error {
	n <- notice.Expires
	return nil
}

// T74 (step 4), D112, D119: a bundle that waits behind another one sends no
// notice before its turn. The decision on the Mac names the notice.
func TestQueueNotice(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	phone, sent := devicetest.New(t, "nA"), make(notices, 4)
	path := filepath.Join(t.TempDir(), "push-tokens.json")
	if err := device.SavePushTokens(path, map[string]string{phone.Fingerprint(): "a38a38a38a38"}); err != nil {
		t.Fatal(err)
	}
	var ticket *device.Ticket
	desk := newDesk(t, clk, phone, func(o *device.Options) {
		o.Notifier, o.Locked, o.PushTokens = sent, func() bool { return true }, path
	})
	shown, answer := make(chan struct{}, 2), make(chan struct{}, 2)
	reply := func(ctx context.Context, req approval.Request) (approval.Decision, error) {
		shown <- struct{}{}
		<-answer
		for deadline := time.Now().Add(10 * time.Second); ticket.NoticeSentAt() == 0 && time.Now().Before(deadline); {
			time.Sleep(time.Millisecond)
		}
		return fakeui.ReplyApprove(900, "c1")(ctx, req)
	}
	q := queue.New(fakeui.NewRecorder(reply, reply), clk, 0)
	q.SetDevices(recordTicket{desk, &ticket})
	done := make(chan approval.Decision, 2)
	for _, id := range []string{"r1", "r2"} {
		go func() {
			d, err := q.Approve(context.Background(), devRequest(id))
			if err != nil {
				t.Error(err)
			}
			done <- d
		}()
	}
	for range 2 {
		recv(t, shown)
		recv(t, (<-chan time.Time)(sent))
		select {
		case <-sent:
			t.Fatal("the waiting bundle sends a notice")
		case <-time.After(50 * time.Millisecond):
		}
		answer <- struct{}{}
		if d := recv(t, done); d.Device == nil || d.Device.DecidedVia != audit.DecidedMac || d.Device.NoticeSentAt != clk.Now().UnixNano() {
			t.Errorf("place = %+v", d.Device)
		}
	}
}

// recv waits for a value, but not forever.
func recv[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatal("no value arrived in time")
		panic("unreachable")
	}
}

// recordTicket keeps the last ticket for the test.
type recordTicket struct {
	*device.Desk
	last **device.Ticket
}

func (r recordTicket) Open(req approval.Request, deadline time.Time) *device.Ticket {
	*r.last = r.Desk.Open(req, deadline)
	return *r.last
}
