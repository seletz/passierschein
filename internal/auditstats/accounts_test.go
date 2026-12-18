package auditstats

import (
	"slices"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

var (
	refPrivat = protocol.Reference{Vault: "beispiel.app.k8s-dev", Item: "datenbank-dev", Field: "password"}
	refFirma  = protocol.Reference{Vault: "beispiel.infra.k8s-dev", Item: "dns-dev", Field: "api-token"}
)

// T48, D74: a reference shows its account before the vault; a reference
// without account shows the reference alone. The text is clean.
func TestReferenceText(t *testing.T) {
	tests := []struct {
		name    string
		account string
		want    string
	}{
		{"account", "privat", "privat · op://beispiel.app.k8s-dev/datenbank-dev/password"},
		{"no account", "", "op://beispiel.app.k8s-dev/datenbank-dev/password"},
		{"control character", "pri\x1bvat", "pri?vat · op://beispiel.app.k8s-dev/datenbank-dev/password"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReferenceText(refPrivat, tt.account); got != tt.want {
				t.Errorf("ReferenceText = %q, want %q", got, tt.want)
			}
		})
	}
}

// T48: the accounts of an entry, each once, in the order of the
// references.
func TestAccountsText(t *testing.T) {
	tests := []struct {
		name     string
		accounts []string
		want     string
	}{
		{"two accounts", []string{"privat", "firma"}, "privat, firma"},
		{"one account twice", []string{"privat", "privat"}, "privat"},
		{"empty account in between", []string{"firma", "", "privat", "firma"}, "firma, privat"},
		{"no account", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AccountsText(tt.accounts); got != tt.want {
				t.Errorf("AccountsText = %q, want %q", got, tt.want)
			}
		})
	}
}

// T48, G51: a hidden entry keeps the account of each reference and of
// each variable. The copy shares no slice with the entry.
func TestHideKeepsAccounts(t *testing.T) {
	e := audit.Entry{Seq: 3, Event: audit.Event{
		Type:       audit.EventGrant,
		References: []protocol.Reference{refPrivat, refFirma},
		Accounts:   []string{"privat", "firma"},
		Command: &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: []string{canary}, Cwd: "/tmp",
			Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: refPrivat, Account: "privat"}}},
	}}
	h := Hide(e)
	if !slices.Equal(h.Accounts, []string{"privat", "firma"}) {
		t.Errorf("accounts = %v", h.Accounts)
	}
	if h.Command.Env[0].Account != "privat" {
		t.Errorf("account of the variable = %q", h.Command.Env[0].Account)
	}
	h.Accounts[0] = "anders"
	if e.Accounts[0] != "privat" {
		t.Error("Hide shares the accounts with the entry")
	}
}

// T48, D74: a grant of the session view names the accounts of its
// references.
func TestGrantsAccounts(t *testing.T) {
	entries := []audit.Entry{{Seq: 1, Time: time.Unix(0, 0), Event: audit.Event{
		Type: audit.EventGrant, References: []protocol.Reference{refPrivat, refFirma},
		Accounts: []string{"privat", "firma"}, Result: audit.Result{GrantID: "g-1", LifetimeSeconds: 600},
	}}}
	entries[0].Verified.SessionID = "s-1"
	got := Grants(entries, "s-1")
	if len(got) != 1 || !slices.Equal(got[0].Accounts, []string{"privat", "firma"}) {
		t.Errorf("grants = %+v; want the accounts privat and firma", got)
	}
}
