package freigabespike

import (
	"errors"
	"testing"
	"time"
)

func TestEnrolment(t *testing.T) {
	cases := []struct {
		name    string
		cfg     func(*Config)
		run     func(t *testing.T, d *Daemon, c *clock, a *softAuth) error
		wantErr error
	}{
		{
			name: "no window without Touch ID at the Mac",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				_, err := d.OpenEnrolment(no)
				return err
			},
			wantErr: ErrNoTouchID,
		},
		{
			name: "no registration without a window",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				_, err := d.BeginEnrolment("AAAAAAAAAAAAAAAA")
				return err
			},
			wantErr: ErrEnrolCode,
		},
		{
			name: "a wrong code closes the window",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				code, _ := d.OpenEnrolment(yes)
				if _, err := d.BeginEnrolment("AAAAAAAAAAAAAAAA"); !errors.Is(err, ErrEnrolCode) {
					t.Fatalf("wrong code: %v", err)
				}
				_, err := d.BeginEnrolment(code)
				return err
			},
			wantErr: ErrEnrolCode,
		},
		{
			name: "the code is single use",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				code, _ := d.OpenEnrolment(yes)
				if _, err := d.BeginEnrolment(code); err != nil {
					t.Fatal(err)
				}
				_, err := d.BeginEnrolment(code)
				return err
			},
			wantErr: ErrEnrolCode,
		},
		{
			name: "an expired code fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				code, _ := d.OpenEnrolment(yes)
				c.add(EnrolTTL + time.Second)
				_, err := d.BeginEnrolment(code)
				return err
			},
			wantErr: ErrEnrolCode,
		},
		{
			name: "registration from a wrong origin fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				code, _ := d.OpenEnrolment(yes)
				cr, err := d.BeginEnrolment(code)
				if err != nil {
					t.Fatal(err)
				}
				_, err = d.FinishEnrolment(a.register(cr, "https://boese.tailnet-beispiel.ts.net"), "geraet-beispiel")
				return err
			},
			wantErr: ErrRegistration,
		},
		{
			name: "registration without user verification fails",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				a.flags = flagUP
				code, _ := d.OpenEnrolment(yes)
				cr, err := d.BeginEnrolment(code)
				if err != nil {
					t.Fatal(err)
				}
				_, err = d.FinishEnrolment(a.register(cr, testOrigin), "geraet-beispiel")
				return err
			},
			wantErr: ErrRegistration,
		},
		{
			name: "synced passkey is refused by default",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				a.flags = flagUP | flagUV | flagBE | flagBS
				code, _ := d.OpenEnrolment(yes)
				cr, err := d.BeginEnrolment(code)
				if err != nil {
					t.Fatal(err)
				}
				_, err = d.FinishEnrolment(a.register(cr, testOrigin), "geraet-beispiel")
				return err
			},
			wantErr: ErrSyncedNotAllowed,
		},
		{
			name: "confirmation needs Touch ID at the Mac",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				fp := enrol(t, d, a, false)
				return d.ConfirmCredential(fp, no)
			},
			wantErr: ErrNoTouchID,
		},
		{
			name: "an unconfirmed credential cannot approve",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				enrol(t, d, a, false)
				d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
				v, _ := d.ShowView("req-1")
				c.add(2 * time.Second)
				_, b, err := d.BeginApproval("req-1", DecisionApprove, []string{refPW}, v.Hash())
				if err != nil {
					return err
				}
				_, err = d.FinishApproval("req-1", a.assert(b.Challenge(), testOrigin), "geraet-beispiel")
				return err
			},
			wantErr: ErrNotConfirmed,
		},
		{
			name: "full enrolment passes",
			run: func(t *testing.T, d *Daemon, c *clock, a *softAuth) error {
				fp := enrol(t, d, a, true)
				t.Logf("measured: fingerprint shown on device and Mac: %s", fp)
				return nil
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			if tc.cfg != nil {
				tc.cfg(&cfg)
			}
			d, c := newTestDaemon(t, cfg)
			err := tc.run(t, d, c, newSoftAuth(t, testRPID))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				t.Logf("measured: %s: %v", tc.name, err)
			}
		})
	}
}
