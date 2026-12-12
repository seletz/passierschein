package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

func TestEnvironmentLine(t *testing.T) {
	// T37 (display of D66, G50): the overview shows the delivery ways, the
	// grant lifetime and the binding of each environment, marked as values
	// of the configuration file. Without values it says why.
	envs := []EnvironmentState{
		{Name: "dev", Delivery: []string{"mcp", "exec"}, Lifetime: 4 * time.Hour, Binding: "none"},
		{Name: "test", Delivery: []string{"exec"}, Lifetime: 30 * time.Minute, Binding: "program"},
		{Name: "prod", Delivery: nil, Lifetime: 0, Binding: "command"},
	}
	tests := []struct {
		name string
		info Environments
		want string
	}{
		{"values", Environments{States: envs}, "ENV file dev mcp,exec 4h none · test exec 30m program · prod off 0s command"},
		{"invalid configuration", Environments{Missing: "the configuration file does not load: \x1b[31mbad"}, "ENV the configuration file does not load: ?[31mbad"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(Options{
				Source: Source{Name: "audit.db", Environments: tt.info},
				Clock:  clock.NewFake(now), Location: time.UTC, Range: auditstats.Range30Days,
			})
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m.Update(loadedMsg{entries: nil})
			if s := screen(m); !strings.Contains(s, tt.want) {
				t.Errorf("no %q in\n%s", tt.want, s)
			}
		})
	}

	t.Run("without environments no line", func(t *testing.T) {
		m := newModel(nil, audit.Verification{OK: true}, 80, 24, auditstats.Range30Days)
		if s := screen(m); strings.Contains(s, "ENV ") {
			t.Errorf("screen:\n%s", s)
		}
	})
}

// execEntries returns a delivery of the exec way and its execution.
func execEntries() []audit.Entry {
	ref := protocol.Reference{Vault: "beispiel.app.k8s-test", Item: "datenbank-test", Field: "password"}
	cmd := &audit.Command{
		Way: audit.WayExec, Program: "/opt/homebrew/bin/psql", Args: []string{"-c", "select count(*) from auftrag"},
		Cwd: "/tmp/beispielprojekt", Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: ref}}, TimeoutSeconds: 120, Binding: "program",
	}
	facts := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	t := now.Add(-time.Hour)
	return []audit.Entry{
		{Seq: 1, Time: t, Event: audit.Event{Type: audit.EventDelivery, Verified: facts, References: []protocol.Reference{ref}, Result: audit.Result{GrantID: "g-1"}, Command: cmd}},
		{Seq: 2, Time: t.Add(time.Second), Event: audit.Event{Type: audit.EventExecution, Verified: facts, References: []protocol.Reference{ref}, Command: cmd,
			Execution: &audit.Execution{ExecRequestID: "x-1", ExitCode: 3, DurationMS: 412, StdoutBytes: 70000, StderrBytes: 12, StdoutTruncated: true, Masked: 1}}},
	}
}

func TestExecWayEvents(t *testing.T) {
	// T38 (evaluation of D65, G50): the list shows the outcome of an
	// execution, the detail pane shows the command and the result of the
	// command apart from the verified facts, and the overview counts the
	// executions.
	entries := execEntries()
	m := newModel(entries, intact(entries), 100, 60, auditstats.Range30Days)
	if s := screen(m); !strings.Contains(s, "EXECUTIONS") || !strings.Contains(s, "1 not clean") || !strings.Contains(s, "deliveries of the exec way 1") {
		t.Errorf("overview:\n%s", s)
	}
	m.Update(keyMsg("2"))
	s := screen(m)
	if !strings.Contains(s, "execution") || !strings.Contains(s, "exit 3 (claim)") {
		t.Errorf("events:\n%s", s)
	}
	m.Update(keyMsg("enter"))
	s = screen(m)
	for _, w := range []string{
		"Way          exec",
		"COMMAND",
		"Program      /opt/homebrew/bin/psql",
		`Arguments    -c "select count(*) from auftrag"`,
		"Directory    /tmp/beispielprojekt",
		"Variables    PGPASSWORD = op://beispiel.app.k8s-test/datenbank-test/password",
		"Time limit   2m0s",
		"Binding      program",
		"RESULT OF THE COMMAND (CLAIMS OF A38 MCP, NOT VERIFIED)",
		"Outcome      exit 3",
		"Duration     412ms",
		"Output       stdout 70000 bytes (cut), stderr 12 bytes",
		"Masked       1",
	} {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in detail:\n%s", w, s)
		}
	}
	if i, j := strings.Index(s, "VERIFIED BY THE DAEMON"), strings.Index(s, "RESULT OF THE COMMAND"); i < 0 || j < i {
		t.Errorf("the claims of a38 mcp do not stand apart after the verified facts:\n%s", s)
	}
}

func TestMCPWayInDetail(t *testing.T) {
	// T38 (evaluation of D65, G50) and D77: a delivery without a command
	// belongs to the way mcp and has no command section.
	e := execEntries()[0]
	e.Command = nil
	entries := []audit.Entry{e}
	m := newModel(entries, intact(entries), 100, 50, auditstats.Range30Days)
	m.Update(keyMsg("2"))
	m.Update(keyMsg("enter"))
	s := screen(m)
	if !strings.Contains(s, "Way          mcp") || strings.Contains(s, "COMMAND") {
		t.Errorf("detail:\n%s", s)
	}
}

func TestLongCommandInDetail(t *testing.T) {
	// T38 (evaluation of D65, G50): the detail pane shows the whole
	// command and the stored mark of a cut, not only the first lines.
	entries := execEntries()
	args := make([]string, 60)
	for i := range args {
		args[i] = fmt.Sprintf("--option-%02d=%s", i, strings.Repeat("x", 40))
	}
	cmd := *entries[1].Command
	cmd.Args, cmd.ArgsTruncated = args, true
	entries[1].Command = &cmd
	m := newModel(entries, intact(entries), 100, 300, auditstats.Range30Days)
	m.Update(keyMsg("2"))
	m.Update(keyMsg("enter"))
	s := screen(m)
	for _, w := range []string{"--option-00=", "59=" + strings.Repeat("x", 40), "(arguments cut)"} {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in detail:\n%s", w, s)
		}
	}
}

func TestSpoofingTextInDetail(t *testing.T) {
	// T38 (evaluation of D65, G50): a blank, a filler, a bidi control, a
	// combining mark, a tab or a newline in the program, an argument, the
	// working directory or a variable name is escaped in the detail pane.
	entries := execEntries()
	cmd := *entries[1].Command
	cmd.Program = "/opt/bin/x\u3164y"
	cmd.Args = []string{"a\tb", "c\nd", "e\u0301", "\u2800", "f\u202eg"}
	cmd.Cwd = "/tmp/a\u115fb"
	cmd.Env = []audit.EnvVar{{Name: "PG\uffa0PASSWORD", Reference: cmd.Env[0].Reference}}
	entries[1].Command = &cmd
	m := newModel(entries, intact(entries), 120, 80, auditstats.Range30Days)
	m.Update(keyMsg("2"))
	m.Update(keyMsg("enter"))
	s := screen(m)
	for _, w := range []string{
		`Program      "/opt/bin/x\u3164y"`,
		`Arguments    "a\tb" "c\nd" "e\u0301" "\u2800" "f\u202eg"`,
		`Directory    "/tmp/a\u115fb"`,
		`Variables    "PG\uffa0PASSWORD" = op://`,
	} {
		if !strings.Contains(s, w) {
			t.Errorf("no %s in detail:\n%s", w, s)
		}
	}
	for _, bad := range []string{"\u3164", "\u115f", "\uffa0", "\u2800", "\u202e", "\u0301"} {
		if strings.Contains(s, bad) {
			t.Errorf("the raw character %q reaches the screen", bad)
		}
	}
}

func TestValueInCommandHidden(t *testing.T) {
	// T39 and T38 (evaluation of D65), G51: after the denial "value in
	// command" the list, the detail pane and the session view show no
	// argument, working directory or task of the call. The detail pane
	// shows the program and a notice. A normal call shows its command.
	const canary = "A38-KANARIENWERT-TUI"
	base := execEntries()[0]
	good := *base.Command
	good.Args = []string{"-c", "select 1"}
	bad := *base.Command
	bad.Args = []string{"-c", "login " + canary}
	bad.Cwd = "/tmp/beispielprojekt/" + canary
	mk := func(seq uint64, typ audit.EventType, c *audit.Command, r audit.Result) audit.Entry {
		e := base
		e.Seq, e.Time, e.Type, e.Command, e.Result = seq, base.Time.Add(time.Duration(seq)*time.Second), typ, c, r
		e.Claims = session.Claims{SessionName: "beispiel-tests", Task: "task"}
		if c == &bad {
			e.Claims.Task = "log in with " + canary
		}
		return e
	}
	entries := []audit.Entry{
		mk(1, audit.EventRequest, &good, audit.Result{}),
		mk(2, audit.EventDelivery, &good, audit.Result{GrantID: "g-1"}),
		mk(3, audit.EventRequest, &bad, audit.Result{}),
		mk(4, audit.EventDecision, &bad, audit.Result{RequestID: "r-2", Detail: "approved"}),
		mk(5, audit.EventGrant, &bad, audit.Result{RequestID: "r-2", GrantID: "g-2"}),
		mk(6, audit.EventDenial, nil, audit.Result{Code: protocol.CodeInvalidRequest, Detail: audit.DetailValueInCommand}),
	}
	m := newModel(entries, intact(entries), 120, 80, auditstats.Range30Days)
	m.Update(keyMsg("2"))
	if s := screen(m); strings.Contains(s, canary) {
		t.Errorf("the list shows the value:\n%s", s)
	}
	// The list is newest first: seq 6 to 1.
	for seq := 6; seq >= 1; seq-- {
		m.Update(keyMsg("enter"))
		s := screen(m)
		if strings.Contains(s, canary) {
			t.Errorf("the detail of %d shows the value:\n%s", seq, s)
		}
		switch seq {
		case 3, 4, 5:
			for _, w := range []string{"Program      /opt/homebrew/bin/psql", "Arguments    " + auditstats.HiddenNotice, "Directory    " + auditstats.HiddenNotice} {
				if !strings.Contains(s, w) {
					t.Errorf("the detail of %d lacks %q:\n%s", seq, w, s)
				}
			}
		case 1, 2:
			if !strings.Contains(s, `Arguments    -c "select 1"`) {
				t.Errorf("the detail of %d hides the normal command:\n%s", seq, s)
			}
		}
		m.Update(keyMsg("esc"))
		m.Update(keyMsg("down"))
	}
	m.Update(keyMsg("3"))
	m.Update(keyMsg("enter"))
	if s := screen(m); strings.Contains(s, canary) {
		t.Errorf("the session view shows the value:\n%s", s)
	}
}
