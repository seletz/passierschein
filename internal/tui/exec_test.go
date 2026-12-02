package tui

import (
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
	// grant lifetime and the binding of each environment.
	envs := []EnvironmentState{
		{Name: "dev", Delivery: []string{"mcp", "exec"}, Lifetime: 4 * time.Hour, Binding: "none"},
		{Name: "test", Delivery: []string{"exec"}, Lifetime: 30 * time.Minute, Binding: "program"},
		{Name: "prod", Delivery: nil, Lifetime: 0, Binding: "command"},
	}
	m := New(Options{
		Source: Source{Name: "audit.db", Environments: envs},
		Clock:  clock.NewFake(now), Location: time.UTC, Range: auditstats.Range30Days,
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(loadedMsg{entries: nil})
	s := screen(m)
	want := "ENV dev mcp,exec 4h none · test exec 30m program · prod off 0s command"
	if !strings.Contains(s, want) {
		t.Errorf("no %q in\n%s", want, s)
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
	if !strings.Contains(s, "execution") || !strings.Contains(s, "exit 3") {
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
