package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/audit/sqlite"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// accountAuditLog writes a delivery of a bundle with the accounts privat
// and firma, an entry without account, and an exec call that ends with
// the denial "value in command" (G51). It returns the path of the file.
func accountAuditLog(t *testing.T, canary string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.db")
	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	db := protocol.Reference{Vault: "beispiel.app.k8s-dev", Item: "datenbank-dev", Field: "password"}
	dns := protocol.Reference{Vault: "beispiel.infra.k8s-dev", Item: "dns-dev", Field: "api-token"}
	facts := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	claims := session.Claims{SessionName: "beispiel-tests"}
	both := []protocol.Reference{db, dns}
	accounts := []string{"privat", "firma"}
	bad := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: []string{"-c", "login " + canary},
		Cwd: "/tmp/beispielprojekt", Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: db, Account: "privat"}}}
	events := []audit.Event{
		{Type: audit.EventDelivery, References: both, Accounts: accounts, Result: audit.Result{GrantID: "g-1"}},
		{Type: audit.EventDelivery, References: []protocol.Reference{db}, Result: audit.Result{GrantID: "g-0"}},
		{Type: audit.EventRequest, References: []protocol.Reference{db}, Accounts: []string{"privat"}, Command: bad},
		{Type: audit.EventGrant, References: []protocol.Reference{db}, Accounts: []string{"privat"}, Command: bad,
			Result: audit.Result{GrantID: "g-2"}},
		{Type: audit.EventDenial, References: []protocol.Reference{db}, Accounts: []string{"privat"},
			Result: audit.Result{Code: protocol.CodeInvalidRequest, Detail: audit.DetailValueInCommand}},
	}
	for _, ev := range events {
		ev.Verified, ev.Claims = facts, claims
		if _, err := s.Append(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// T48, D74, D93: a38 audit list names the account before each reference.
// An entry without account shows the reference alone. A hidden entry
// (G51) keeps its account. a38 audit verify checks the accounts in the
// chain.
func TestAuditListAccounts(t *testing.T) {
	const canary = "A38-KANARIENWERT-KONTO"
	path := accountAuditLog(t, canary)
	code, out, errOut := runCLI("audit", "list", "--file", path)
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 6 {
		t.Fatalf("lines = %d:\n%s", len(lines), out)
	}
	tests := []struct {
		name    string
		line    string
		want    []string
		notWant []string
	}{
		{"bundle of two accounts", lines[1], []string{
			"privat · op://beispiel.app.k8s-dev/datenbank-dev/password",
			"firma · op://beispiel.infra.k8s-dev/dns-dev/api-token",
		}, nil},
		{"entry without account", lines[2], []string{"op://beispiel.app.k8s-dev/datenbank-dev/password"}, []string{" · "}},
		{"hidden request", lines[3], []string{"privat · op://beispiel.app.k8s-dev", auditstats.HiddenNotice}, []string{canary}},
		{"hidden grant", lines[4], []string{"privat · op://beispiel.app.k8s-dev", auditstats.HiddenNotice}, []string{canary}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, w := range tt.want {
				if !strings.Contains(tt.line, w) {
					t.Errorf("line lacks %q: %q", w, tt.line)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(tt.line, w) {
					t.Errorf("line has %q: %q", w, tt.line)
				}
			}
		})
	}

	code, out, _ = runCLI("audit", "list", "--file", path, "--json")
	if code != 0 || strings.Contains(out, canary) {
		t.Fatalf("json: code %d, or the value shows", code)
	}
	type jsonEntry struct {
		Seq      uint64   `json:"seq"`
		Accounts []string `json:"accounts"`
		Command  *struct {
			Env []struct {
				Account string `json:"account"`
			} `json:"env"`
		} `json:"command"`
	}
	var got []jsonEntry
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		var e jsonEntry
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatalf("json line %q: %v", l, err)
		}
		got = append(got, e)
	}
	if len(got) != 5 {
		t.Fatalf("json: %d entries", len(got))
	}
	if !slices.Equal(got[0].Accounts, []string{"privat", "firma"}) || got[1].Accounts != nil {
		t.Errorf("json accounts = %v, %v", got[0].Accounts, got[1].Accounts)
	}
	if got[3].Command == nil || got[3].Command.Env[0].Account != "privat" {
		t.Errorf("the hidden grant lost the account of its variable: %+v", got[3])
	}

	if code, out, _ := runCLI("audit", "verify", "--file", path); code != 0 {
		t.Errorf("verify: code %d, %q", code, out)
	}
}
