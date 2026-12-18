package freigabespike

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const (
	testRPID   = "a38-freigabe.tailnet-beispiel.ts.net"
	testOrigin = "https://" + testRPID
	refPW      = "beispiel.app.k8s-dev/datenbank-dev/password"
	refUser    = "beispiel.app.k8s-dev/datenbank-dev/username"
)

func yes() bool { return true }
func no() bool  { return false }

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func testConfig() Config {
	return Config{RPID: testRPID, Origin: testOrigin, MinDelay: 1500 * time.Millisecond, ChallengeTTL: 60 * time.Second}
}
func facts() Facts {
	return Facts{World: "welt-a", VMName: "vm-beispiel", Project: "beispielprojekt", Env: "dev", Refs: []string{refUser, refPW}}
}
func claims() Claims { return Claims{SessionName: "beispiel-agent", Reason: "Migration testen"} }
func newTestDaemon(t *testing.T, cfg Config) (*Daemon, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	d, err := NewDaemon(cfg, c.now)
	if err != nil {
		t.Fatal(err)
	}
	return d, c
}

// enrol runs the enrolment: Touch ID at the Mac opens the window, the
// device registers, Touch ID at the Mac confirms the fingerprint.
func enrol(t *testing.T, d *Daemon, a *softAuth, confirm bool) string {
	t.Helper()
	code, err := d.OpenEnrolment(yes)
	if err != nil {
		t.Fatal(err)
	}
	creation, err := d.BeginEnrolment(code)
	if err != nil {
		t.Fatal(err)
	}
	fp, err := d.FinishEnrolment(a.register(creation, testOrigin), "geraet-beispiel")
	if err != nil {
		t.Fatal(err)
	}
	if confirm {
		if err := d.ConfirmCredential(fp, yes); err != nil {
			t.Fatal(err)
		}
	}
	return fp
}

// begin shows the view, waits past the delay and asks for a challenge.
func begin(t *testing.T, d *Daemon, c *clock, id, decision string, scope []string) Binding {
	t.Helper()
	v, err := d.ShowView(id)
	if err != nil {
		t.Fatal(err)
	}
	c.add(2 * time.Second)
	opts, b, err := d.BeginApproval(id, decision, scope, v.Hash())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opts.Response.Challenge, b.Challenge()) {
		t.Fatal("challenge in the options is not the challenge of the binding")
	}
	if opts.Response.UserVerification != "required" {
		t.Fatalf("user verification = %q", opts.Response.UserVerification)
	}
	return b
}

func TestApprovalAssertion(t *testing.T) {
	cases := []struct {
		name    string
		cfg     func(*Config)
		auth    func(*softAuth)
		run     func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte)
		wantErr error
		want    string
	}{
		{
			name: "valid approval passes",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			want: DecisionApprove,
		},
		{
			name: "valid denial passes",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionDeny, nil)
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			want: DecisionDeny,
		},
		{
			name: "replay of a used assertion fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				d.AddRequest("req-2", facts(), claims(), c.now().Add(2*time.Minute))
				b := begin(t, d, c, "req-2", DecisionApprove, []string{refPW})
				body := a.assert(b.Challenge(), testOrigin)
				if _, err := d.FinishApproval("req-2", body, "geraet-beispiel"); err != nil {
					t.Fatal(err)
				}
				return "req-2", body
			},
			wantErr: ErrNoPending,
		},
		{
			name: "replay against a new challenge of the same request fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				old := a.assert(b.Challenge(), testOrigin)
				begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", old
			},
			wantErr: ErrAssertion,
		},
		{
			name: "signature over a changed view hash fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				b.ViewHash = View{RequestID: "req-1", Facts: Facts{World: "welt-a", Env: "dev"}}.Hash()
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "signature over a larger scope fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				b.Scope = []string{refPW, refUser}
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "denial signature used for an approval fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				deny := begin(t, d, c, "req-1", DecisionDeny, nil)
				body := a.assert(deny.Challenge(), testOrigin)
				begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", body
			},
			wantErr: ErrAssertion,
		},
		{
			name: "wrong origin fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", a.assert(b.Challenge(), "https://boese.tailnet-beispiel.ts.net")
			},
			wantErr: ErrAssertion,
		},
		{
			name: "wrong relying party id in the authenticator data fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				a.rpID = "tailnet-beispiel.ts.net"
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "assertion without user verification fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				a.flags = flagUP
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "assertion for another request fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				d.AddRequest("req-2", facts(), claims(), c.now().Add(2*time.Minute))
				b1 := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				begin(t, d, c, "req-2", DecisionApprove, []string{refPW})
				return "req-2", a.assert(b1.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "expired challenge fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				c.add(61 * time.Second)
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrExpired,
		},
		{
			name: "decision before the minimum delay fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				v, _ := d.ShowView("req-1")
				_, b, err := d.BeginApproval("req-1", DecisionApprove, []string{refPW}, v.Hash())
				if err != nil {
					t.Fatal(err)
				}
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrTooFast,
		},
		{
			name: "counter that does not increase fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				d.AddRequest("req-2", facts(), claims(), c.now().Add(2*time.Minute))
				b := begin(t, d, c, "req-2", DecisionApprove, []string{refPW})
				if _, err := d.FinishApproval("req-2", a.assert(b.Challenge(), testOrigin), "geraet-beispiel"); err != nil {
					t.Fatal(err)
				}
				a.countStep = 0 // a clone sends the same counter again
				b = begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrCounter,
		},
		{
			name: "counter that is always zero passes (no clone detection)",
			auth: func(a *softAuth) { a.countStep = 0 },
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				d.AddRequest("req-2", facts(), claims(), c.now().Add(2*time.Minute))
				b := begin(t, d, c, "req-2", DecisionApprove, []string{refPW})
				if _, err := d.FinishApproval("req-2", a.assert(b.Challenge(), testOrigin), "geraet-beispiel"); err != nil {
					t.Fatal(err)
				}
				b = begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			want: DecisionApprove,
		},
		{
			name: "credential that is not enrolled fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				other := newSoftAuth(t, testRPID)
				other.userID = a.userID
				return "req-1", other.assert(b.Challenge(), testOrigin)
			},
			wantErr: ErrAssertion,
		},
		{
			name: "synced passkey passes only if the config allows it",
			cfg:  func(c *Config) { c.AllowSynced = true },
			auth: func(a *softAuth) { a.flags = flagUP | flagUV | flagBE | flagBS },
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) (string, []byte) {
				b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
				return "req-1", a.assert(b.Challenge(), testOrigin)
			},
			want: DecisionApprove,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			if tc.cfg != nil {
				tc.cfg(&cfg)
			}
			d, c := newTestDaemon(t, cfg)
			a := newSoftAuth(t, testRPID)
			if tc.auth != nil {
				tc.auth(a)
			}
			enrol(t, d, a, true)
			d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
			id, body := tc.run(t, d, c, a)
			got, err := d.FinishApproval(id, body, "geraet-beispiel")
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				t.Logf("measured: %s: %v", tc.name, err)
				if r := d.Request(id); r.Decided && got != "" {
					t.Fatal("request decided after a rejected assertion")
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got != tc.want {
				t.Fatalf("decision = %q, want %q", got, tc.want)
			}
			t.Logf("measured: %s: decision %s", tc.name, got)
		})
	}
}

func TestBeginRejectsWrongInput(t *testing.T) {
	cases := []struct {
		name     string
		decision string
		scope    []string
		hash     func(View) string
		wantErr  error
	}{
		{"approval without any checked reference", DecisionApprove, nil, View.Hash, ErrScope},
		{"reference outside the request", DecisionApprove, []string{"beispiel.app.k8s-dev/anderes/password"}, View.Hash, ErrScope},
		{"duplicate reference", DecisionApprove, []string{refPW, refPW}, View.Hash, ErrScope},
		{"unknown decision", "maybe", []string{refPW}, View.Hash, ErrDecision},
		{"page shows another view", DecisionApprove, []string{refPW}, func(View) string { return "00" }, ErrViewChanged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, c := newTestDaemon(t, testConfig())
			enrol(t, d, newSoftAuth(t, testRPID), true)
			d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
			v, _ := d.ShowView("req-1")
			_, _, err := d.BeginApproval("req-1", tc.decision, tc.scope, tc.hash(v))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestApprovalGrantsOnlyTheSignedScope(t *testing.T) {
	d, c := newTestDaemon(t, testConfig())
	a := newSoftAuth(t, testRPID)
	enrol(t, d, a, true)
	d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
	b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
	if _, err := d.FinishApproval("req-1", a.assert(b.Challenge(), testOrigin), "geraet-beispiel"); err != nil {
		t.Fatal(err)
	}
	vals, err := d.Deliver("req-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(vals) != 1 {
		t.Fatalf("delivered %d values, want 1", len(vals))
	}
	if _, _, err := d.BeginApproval("req-1", DecisionApprove, []string{refPW}, b.ViewHash); !errors.Is(err, ErrRequestDecided) {
		t.Fatalf("second begin: err = %v", err)
	}
	audit, _ := json.Marshal(d.Audit())
	if bytes.Contains(audit, []byte("fake-wert")) {
		t.Fatal("audit log holds a value")
	}
	var dec AuditEntry
	for _, e := range d.Audit() {
		if e.Event == "decision" {
			dec = e
		}
	}
	t.Logf("measured: decision entry: %+v", dec)
	t.Logf("measured: challenge bytes %d, binding %s", len(b.Challenge()), dec.Binding)
}

func TestDenialDeliversNothing(t *testing.T) {
	d, c := newTestDaemon(t, testConfig())
	a := newSoftAuth(t, testRPID)
	enrol(t, d, a, true)
	d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
	b := begin(t, d, c, "req-1", DecisionDeny, nil)
	if _, err := d.FinishApproval("req-1", a.assert(b.Challenge(), testOrigin), "geraet-beispiel"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Deliver("req-1"); err == nil {
		t.Fatal("delivery after a denial")
	}
}

func TestChallengeTTLNotBeyondRequestDeadline(t *testing.T) {
	d, c := newTestDaemon(t, testConfig())
	enrol(t, d, newSoftAuth(t, testRPID), true)
	d.AddRequest("req-1", facts(), claims(), c.now().Add(10*time.Second))
	b := begin(t, d, c, "req-1", DecisionApprove, []string{refPW})
	if want := c.now().Add(8 * time.Second).Unix(); b.ExpiresAt != want {
		t.Fatalf("expires_at = %d, want %d (deadline of the request)", b.ExpiresAt, want)
	}
}
