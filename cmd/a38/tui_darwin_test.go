//go:build darwin

package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tui"
)

func TestTUIArguments(t *testing.T) {
	// F13: the arguments of "a38 tui"; without a terminal the view does
	// not start and names the commands for scripts.
	path := demoAuditFile(t)
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"tui", "--file", path, "--range", "1y"}, 2, "unknown time range"},
		{[]string{"tui", "--file", path, "--refresh", "10ms"}, 2, "--refresh must be 0 or at least 1s"},
		{[]string{"tui", "--file", path, "extra"}, 2, "unexpected argument"},
		{[]string{"tui", "--file", filepath.Join(t.TempDir(), "missing.db")}, 1, "cannot read the audit file"},
		{[]string{"tui", "--config", "/tmp/a38-missing/config.yaml"}, 1, "cannot read the configuration file"},
		{[]string{"tui", "--file", path}, 1, "needs a terminal"},
	}
	for _, tc := range tests {
		code, _, errOut := runCLI(tc.args...)
		if code != tc.code || !strings.Contains(errOut, tc.want) {
			t.Errorf("%v: code %d, stderr %q", tc.args, code, errOut)
		}
	}
}

func TestTUIAccountStates(t *testing.T) {
	// T49: a38 tui takes the state of each 1Password account from the
	// status of the daemon (D78). Another backend gives no accounts.
	st := &protocol.StatusResult{Backend: &protocol.BackendStatus{Kind: "1password", State: protocol.BackendOK, Accounts: []protocol.AccountStatus{
		{Name: "privat", State: protocol.BackendOK, VaultsConfigured: 2, VaultsVisible: 2},
		{Name: "firma", State: protocol.BackendLocked, Reason: "no token", VaultsConfigured: 1},
	}}}
	want := []tui.AccountState{
		{Name: "privat", State: "ok", Configured: 2, Visible: 2},
		{Name: "firma", State: "locked", Reason: "no token", Configured: 1},
	}
	if got := accountStatesOf(st); !reflect.DeepEqual(got, want) {
		t.Errorf("states = %+v, want %+v", got, want)
	}
	for _, st := range []*protocol.StatusResult{nil, {}, {Backend: &protocol.BackendStatus{Kind: "fake", State: protocol.BackendOK}}} {
		if got := accountStatesOf(st); len(got) != 0 {
			t.Errorf("states of %+v = %+v, want none", st, got)
		}
	}
	if _, err := tuiAccounts(filepath.Join(t.TempDir(), "admin.sock"))(context.Background()); err == nil {
		t.Error("no error without a daemon")
	}
}

func TestTUIEnvironmentStates(t *testing.T) {
	// T37 (display of D66, G50) and D76: a38 tui gets the effective
	// delivery ways, grant lifetime and binding of each environment from
	// the configuration file. An invalid file and a --file of another
	// audit log give a text instead of the values.
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	audit := filepath.Join(dir, "audit.db")
	data := "version: 1\nenvironments:\n  dev:\n    grant_lifetime: 0s\n  prod:\n    delivery: [exec]\npaths:\n  audit_file: " + audit + "\n"
	if err := os.WriteFile(cfgPath, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"", audit, filepath.Join(dir, ".", "audit.db")} {
		af := auditFlags{configPath: cfgPath, file: file}
		got := af.environments()
		want := []tui.EnvironmentState{
			{Name: "dev", Delivery: []string{"exec"}, Lifetime: 0, Binding: "command"},
			{Name: "test", Delivery: []string{"exec"}, Lifetime: 30 * time.Minute, Binding: "program"},
			{Name: "prod", Delivery: []string{"exec"}, Lifetime: 0, Binding: "command"},
		}
		if got.Missing != "" || len(got.States) != len(want) {
			t.Fatalf("--file %q: environments = %+v", file, got)
		}
		for i := range want {
			g, w := got.States[i], want[i]
			if g.Name != w.Name || strings.Join(g.Delivery, ",") != strings.Join(w.Delivery, ",") || g.Lifetime != w.Lifetime || g.Binding != w.Binding {
				t.Errorf("state %d = %+v, want %+v", i, g, w)
			}
		}
	}
	other := auditFlags{configPath: cfgPath, file: filepath.Join(dir, "other.db")}
	if got := other.environments(); len(got.States) != 0 || !strings.Contains(got.Missing, "--file names another audit log") {
		t.Errorf("other log: %+v", got)
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("version: 1\nenvironments:\n  test:\n    delivery: [mcp]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := (&auditFlags{configPath: bad}).environments(); len(got.States) != 0 || !strings.HasPrefix(got.Missing, "the configuration file does not load: ") || strings.Contains(got.Missing, "\n") {
		t.Errorf("invalid configuration: %+v", got)
	}
}
