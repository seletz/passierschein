package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// accountEntries is a short log: a grant and a delivery of a bundle with
// the accounts privat and firma, a delivery without account, and an exec
// call that ends with the denial "value in command" (G51).
func accountEntries() []audit.Entry {
	db := protocol.Reference{Vault: "beispiel.app.k8s-dev", Item: "datenbank-dev", Field: "password"}
	dns := protocol.Reference{Vault: "beispiel.infra.k8s-dev", Item: "dns-dev", Field: "api-token"}
	facts := session.Facts{SessionID: "s-konto", Origin: session.OriginLocal, Project: "beispielprojekt"}
	claims := session.Claims{SessionName: "beispiel-konten"}
	bad := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: []string{"-c", "login " + canaryKonto},
		Cwd: "/tmp/beispielprojekt", Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: db, Account: "privat"}}}
	evs := []audit.Event{
		{Type: audit.EventGrant, References: []protocol.Reference{db, dns}, Accounts: []string{"privat", "firma"},
			Result: audit.Result{GrantID: "g-konto", LifetimeSeconds: 3600}},
		{Type: audit.EventDelivery, References: []protocol.Reference{db, dns}, Accounts: []string{"privat", "firma"},
			Result: audit.Result{GrantID: "g-konto"}},
		{Type: audit.EventDelivery, References: []protocol.Reference{db}, Result: audit.Result{GrantID: "g-alt"}},
		{Type: audit.EventRequest, References: []protocol.Reference{db}, Accounts: []string{"privat"}, Command: bad},
		{Type: audit.EventDenial, References: []protocol.Reference{db}, Accounts: []string{"privat"},
			Result: audit.Result{Code: protocol.CodeInvalidRequest, Detail: audit.DetailValueInCommand}},
	}
	out := make([]audit.Entry, len(evs))
	for i, ev := range evs {
		ev.Verified, ev.Claims = facts, claims
		out[i] = audit.Entry{Seq: uint64(i + 1), Time: now.Add(time.Duration(i-10) * time.Minute), Event: ev}
	}
	return out
}

const canaryKonto = "A38-KANARIENWERT-TUI"

// T48, D74: a38 tui shows the column ACCOUNT next to the references in
// the list of the events, the account before each reference and each
// variable in the detail, and the accounts of each grant in the session
// view. An entry without account shows no account. A hidden entry (G51)
// keeps its account and shows no value.
func TestAccountColumn(t *testing.T) {
	entries := accountEntries()
	tests := []struct {
		name    string
		w, h    int
		keys    []string
		want    []string
		notWant []string
	}{
		{"events", 140, 20, []string{"2"}, []string{"ACCOUNT", "privat, firma", "REFERENCES"}, nil},
		{"detail of the bundle", 120, 40, []string{"2", "j", "j", "j", "enter"}, []string{
			"privat · op://beispiel.app.k8s-dev/datenbank-dev/password",
			"firma · op://beispiel.infra.k8s-dev/dns-dev/api-token",
		}, nil},
		{"detail without account", 120, 40, []string{"2", "j", "j", "enter"}, []string{"op://beispiel.app.k8s-dev/datenbank-dev/password"}, []string{" · op://"}},
		{"detail of the hidden request", 120, 40, []string{"2", "j", "enter"}, []string{
			"privat · op://beispiel.app.k8s-dev/datenbank-dev/password", auditstats.HiddenNotice,
		}, nil},
		{"grants of the session", 120, 40, []string{"3", "enter"}, []string{"g-konto", "privat, firma"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(entries, intact(entries), tt.w, tt.h, auditstats.RangeAll)
			press(m, tt.keys...)
			s := screen(m)
			checkSize(t, s, tt.w, tt.h)
			for _, w := range tt.want {
				if !strings.Contains(s, w) {
					t.Errorf("screen lacks %q:\n%s", w, s)
				}
			}
			for _, w := range append(tt.notWant, canaryKonto) {
				if strings.Contains(s, w) {
					t.Errorf("screen has %q:\n%s", w, s)
				}
			}
		})
	}
}

// T48: a narrow screen shows no column ACCOUNT and no column REFERENCES;
// the lines keep the width.
func TestAccountColumnNarrow(t *testing.T) {
	entries := accountEntries()
	m := newModel(entries, intact(entries), 80, 20, auditstats.RangeAll)
	press(m, "2")
	s := screen(m)
	checkSize(t, s, 80, 20)
	if strings.Contains(s, "ACCOUNT") {
		t.Errorf("a narrow screen shows the column ACCOUNT:\n%s", s)
	}
}
