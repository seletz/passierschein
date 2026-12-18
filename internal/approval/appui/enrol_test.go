package appui_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/device/devicetest"
	"github.com/seletz/passierschein/internal/token"
)

// marker stands for the auth key. No error text may hold it.
const marker = "beispiel-auth-key-marker"

// T75 (part): each irregular answer of the app confirms no step, and no error
// holds the auth key.
func TestEnrolmentAnswers(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		ok    bool
	}{
		{"approved", nil, true},
		{"denied", []string{"-outcome", "denied", "-exit", "10"}, false},
		{"timeout", []string{"-outcome", "timeout", "-exit", "11"}, false},
		{"denied with exit 0", []string{"-outcome", "denied"}, false},
		{"approved with exit 10", []string{"-exit", "10"}, false},
		{"approved with exit 70", []string{"-exit", "70"}, false},
		{"no authentication", []string{"-auth", "none"}, false},
		{"failed authentication", []string{"-auth", "failed"}, false},
		{"skipped authentication", []string{"-auth", "skipped"}, false},
		{"unknown policy", []string{"-auth", "unknown"}, false},
		{"answer for another step", []string{"-rid", "enrol-other"}, false},
		{"two answers", []string{"-twice"}, false},
		{"no JSON", []string{"-raw", marker}, false},
		{"a decision", []string{"-raw", `'{"version":1,"type":"approval_decision","outcome":"approved"}'`}, false},
		{"signal", []string{"-signal"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui := newUI(t, app(t, shortDir(t), 0o700, append(tt.flags, "-key", marker)...), clock.System{}).Enrolment()
			o, err := ui.Open(t.Context())
			n, nerr := ui.Confirm(t.Context(), device.Candidate{Fingerprint: "00", Left: time.Minute})
			if (err == nil) != tt.ok || (nerr == nil) != tt.ok {
				t.Fatalf("Open() = %v, Confirm() = %v, want ok %t", err, nerr, tt.ok)
			}
			if tt.ok && (o.AuthKey.Reveal() != marker || !o.Auth.OK || n.Name != "geraet-beispiel" || !n.Auth.OK) {
				t.Errorf("the answer lost a field: name %q", n.Name)
			}
			if strings.Contains(fmt.Sprint(err, nerr), marker) {
				t.Error("an error holds the auth key")
			}
		})
	}
	t.Run("no auth key", func(t *testing.T) {
		ui := newUI(t, app(t, shortDir(t), 0o700, "-key", "''"), clock.System{}).Enrolment()
		if _, err := ui.Open(t.Context()); err == nil {
			t.Error("Open() accepts an answer without an auth key")
		}
	})
}

// T75 (part): the app shows the QR code until the daemon has an answer; the
// human can end it before.
func TestEnrolmentShow(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	dir := shortDir(t)
	rec := filepath.Join(dir, "in.json")
	done := make(chan error, 1)
	ui := newUI(t, app(t, dir, 0o700, "-record", rec), clock.System{}).Enrolment()
	go func() { done <- ui.Show(ctx, token.New("qr-text")) }()
	if got := step(t, rec, approval.StepShow); got.QR != "qr-text" || got.TimeoutSeconds != 300 {
		t.Errorf("the app got another QR code or time: %d s", got.TimeoutSeconds)
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Show() = %v", err)
	}
	for _, flags := range [][]string{{"-outcome", "denied", "-exit", "10"}, {"-outcome", "approved"}} {
		ui := newUI(t, app(t, shortDir(t), 0o700, flags...), clock.System{}).Enrolment()
		if err := ui.Show(t.Context(), token.New("qr-text")); err == nil {
			t.Errorf("Show() with %v = nil", flags)
		}
	}
}

// step waits until the app got the message of the step.
func step(t *testing.T, rec string, want approval.EnrolmentStep) approval.EnrolmentRequest {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		data, _ := os.ReadFile(rec)
		for line := range strings.Lines(string(data)) {
			var r approval.EnrolmentRequest
			if json.Unmarshal([]byte(line), &r) == nil && r.Step == want {
				return r
			}
		}
	}
	t.Fatalf("the app got no message for the step %s", want)
	return approval.EnrolmentRequest{}
}

type memStore struct{ devices []config.Device }

func (s *memStore) AddDevice(d config.Device) error { s.devices = append(s.devices, d); return nil }
func (s *memStore) RemoveDevice(string) error       { return nil }

// T75 (steps 1, 6 and 7): a device comes into the list only with Touch ID at
// both steps of the app. The real desk runs the app as a process.
func TestEnrolmentWithDesk(t *testing.T) {
	for _, tt := range []struct {
		name      string
		flags     []string
		shown, ok bool
	}{
		{"complete", nil, true, true},
		{"open without Touch ID", []string{"-enrol-auth", "open=skipped"}, false, false},
		{"confirm without Touch ID", []string{"-enrol-auth", "confirm=skipped"}, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := shortDir(t)
			rec, store := filepath.Join(dir, "in.json"), &memStore{}
			key, err := device.LoadKey(device.FileKeyStore{Path: filepath.Join(dir, "signing-key")})
			if err != nil {
				t.Fatal(err)
			}
			first, phone := devicetest.New(t, "nTablet"), devicetest.New(t, "nGeraet")
			desk, err := device.New(device.Options{
				Key: key, Devices: []config.Device{first.Entry("tablet-beispiel")}, Store: store,
				UI:     newUI(t, app(t, dir, 0o700, append(tt.flags, "-record", rec)...), clock.System{}).Enrolment(),
				Record: func(audit.Event) error { return nil },
				URL:    func(context.Context) string { return "http://100.64.0.2:8439" },
			})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { _, err := desk.RunEnrolment(t.Context()); done <- err }()
			if tt.shown {
				var qr struct{ Code string }
				if err := json.Unmarshal([]byte(step(t, rec, approval.StepShow).QR), &qr); err != nil {
					t.Fatal(err)
				}
				proof, err := device.EnrolProof(qr.Code, phone.Key, phone.PlainKey)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := desk.Enrol(device.Node{ID: "nGeraet", Name: "a38-geraet"}, device.EnrolRequest{Key: phone.Key, PlainKey: phone.PlainKey, Proof: proof}); err != nil {
					t.Fatal(err)
				}
				c := step(t, rec, approval.StepConfirm)
				if c.Fingerprint != phone.Fingerprint() || c.ClaimedName != "a38-geraet" || len(c.TakenNames) != 1 || c.TimeoutSeconds < 200 || c.TimeoutSeconds > 300 {
					t.Errorf("the app got %+v for another device", c.Step)
				}
			}
			if err := <-done; (err == nil) != tt.ok || desk.Listed("nGeraet") != tt.ok || len(store.devices) == 1 != tt.ok {
				t.Errorf("RunEnrolment() = %v, devices in the store: %d", err, len(store.devices))
			}
		})
	}
}

// A message with a secret never shows it in a log line.
func TestEnrolmentTypesHideSecrets(t *testing.T) {
	r, a := approval.EnrolmentRequest{Step: approval.StepShow, QR: marker}, approval.EnrolmentAnswer{AuthKey: marker}
	if s := fmt.Sprintf("%v %+v %#v %s %v %+v %#v %s", r, r, r, r, a, a, a, a); strings.Contains(s, marker) {
		t.Error("a format shows the secret")
	}
}
