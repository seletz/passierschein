package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/audit/sqlite"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// execAuditFixture writes a delivery of the way mcp, a delivery of the exec
// way and its execution, and returns the path of the file.
func execAuditFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.db")
	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ref := protocol.Reference{Vault: "beispiel.app.k8s-test", Item: "datenbank-test", Field: "password"}
	cmd := &audit.Command{
		Way: audit.WayExec, Program: "/opt/homebrew/bin/psql", Args: []string{"-c", "select count(*) from auftrag"},
		Cwd: "/tmp/beispielprojekt", Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: ref}}, TimeoutSeconds: 120, Binding: "program",
	}
	facts := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	events := []audit.Event{
		{Type: audit.EventDelivery, Verified: facts, References: []protocol.Reference{ref}, Result: audit.Result{GrantID: "g-1"}},
		{Type: audit.EventDelivery, Verified: facts, References: []protocol.Reference{ref}, Result: audit.Result{GrantID: "g-2"}, Command: cmd},
		{Type: audit.EventExecution, Verified: facts, References: []protocol.Reference{ref}, Command: cmd,
			Execution: &audit.Execution{ExecRequestID: "x-1", ExitCode: 3, DurationMS: 412, StdoutBytes: 10, Masked: 1}},
	}
	for _, ev := range events {
		if _, err := s.Append(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestAuditListExecWay(t *testing.T) {
	// T38 (evaluation of D65, G50): a38 audit list shows the way, the
	// command and the outcome of an execution.
	path := execAuditFixture(t)
	code, out, errOut := runCLI("audit", "list", "--file", path)
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("lines = %d:\n%s", len(lines), out)
	}
	if !strings.Contains(lines[0], "WAY") || !strings.Contains(lines[0], "COMMAND") {
		t.Errorf("header lacks WAY or COMMAND: %q", lines[0])
	}
	cmdText := `/opt/homebrew/bin/psql -c "select count(*) from auftrag"`
	checks := []struct {
		line int
		want []string
		not  []string
	}{
		{1, []string{" mcp "}, []string{"psql"}},
		{2, []string{" exec ", cmdText}, nil},
		{3, []string{"execution", " exec ", "exit 3 (claim of a38 mcp)", cmdText}, nil},
	}
	for _, c := range checks {
		for _, w := range c.want {
			if !strings.Contains(lines[c.line], w) {
				t.Errorf("line %d lacks %q: %q", c.line, w, lines[c.line])
			}
		}
		for _, n := range c.not {
			if strings.Contains(lines[c.line], n) {
				t.Errorf("line %d has %q: %q", c.line, n, lines[c.line])
			}
		}
	}
}

func TestAuditStatsExecWay(t *testing.T) {
	// T38 (evaluation of D65, G50): a38 audit stats counts the deliveries
	// of the exec way and the executions.
	path := execAuditFixture(t)
	code, out, errOut := runCLI("audit", "stats", "--file", path, "--range", "all")
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut)
	}
	for _, w := range []string{"exec way 1", "Executions:             1 (not clean 1)"} {
		if !strings.Contains(out, w) {
			t.Errorf("stdout lacks %q:\n%s", w, out)
		}
	}
}

func TestAuditListEscapesCommand(t *testing.T) {
	// T38 (evaluation of D65, G50): a tab, a newline, a bidi control, a
	// filler or a combining mark in the program or an argument is escaped
	// in a38 audit list; one entry stays one line.
	path := filepath.Join(t.TempDir(), "audit.db")
	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ref := protocol.Reference{Vault: "beispiel.app.k8s-test", Item: "datenbank-test", Field: "password"}
	cmd := &audit.Command{Way: audit.WayExec, Program: "/opt/bin/x\u3164y",
		Args: []string{"a\tb", "c\nd", "e\u0301", "\u2800", "f\u202eg", "\u2026 (arguments cut)"},
		Cwd:  "/tmp/beispielprojekt", Env: []audit.EnvVar{{Name: "PGPASSWORD", Reference: ref}}}
	ev := audit.Event{Type: audit.EventDelivery, Verified: session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"},
		References: []protocol.Reference{ref}, Result: audit.Result{GrantID: "g-1"}, Command: cmd}
	if _, err := s.Append(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	code, out, errOut := runCLI("audit", "list", "--file", path)
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut)
	}
	if n := strings.Count(out, "\n"); n != 2 {
		t.Errorf("lines = %d, want 2:\n%s", n, out)
	}
	want := `"/opt/bin/x\u3164y" "a\tb" "c\nd" "e\u0301" "\u2800" "f\u202eg" "` + "\u2026" + ` (arguments cut)"`
	if !strings.Contains(out, want) {
		t.Errorf("stdout lacks %s:\n%s", want, out)
	}
	for _, bad := range []string{"\u3164", "\u0301", "\u2800", "\u202e", "\t"} {
		if strings.Contains(out, bad) {
			t.Errorf("the raw character %q reaches the output", bad)
		}
	}
}

// valueInCommandLog writes an audit log with two exec calls of one
// session: a normal call and a call that ended with the denial "value in
// command". The second call holds the canary in an argument, in the
// working directory and in the task.
func valueInCommandLog(t *testing.T, canary string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.db")
	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ref := protocol.Reference{Vault: "beispiel.app.k8s-test", Item: "datenbank-test", Field: "password"}
	facts := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	env := []audit.EnvVar{{Name: "PGPASSWORD", Reference: ref}}
	good := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: []string{"-c", "select 1"}, Cwd: "/tmp/beispielprojekt", Env: env}
	bad := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: []string{"-c", "login " + canary}, Cwd: "/tmp/beispielprojekt/" + canary, Env: env}
	refs := []protocol.Reference{ref}
	events := []audit.Event{
		{Type: audit.EventRequest, Command: good},
		{Type: audit.EventDelivery, Command: good, Result: audit.Result{GrantID: "g-1"}},
		{Type: audit.EventRequest, Command: bad, Claims: session.Claims{SessionName: "beispiel-tests", Task: "log in with " + canary}},
		{Type: audit.EventDecision, Command: bad, Result: audit.Result{RequestID: "r-2", Detail: "approved"}},
		{Type: audit.EventGrant, Command: bad, Result: audit.Result{RequestID: "r-2", GrantID: "g-2"}},
		{Type: audit.EventDenial, Result: audit.Result{Code: protocol.CodeInvalidRequest, Detail: audit.DetailValueInCommand}},
	}
	for _, ev := range events {
		ev.Verified, ev.References = facts, refs
		if ev.Claims.SessionName == "" {
			ev.Claims.SessionName = "beispiel-tests"
		}
		if _, err := s.Append(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestAuditListHidesValueInCommand(t *testing.T) {
	// T39 and T38 (evaluation of D65), G51: after the denial "value in
	// command", a38 audit list shows the program and a notice in place of
	// the arguments, the working directory and the task, also with a filter
	// that hides the denial and in JSON. A normal call shows its command.
	const canary = "A38-KANARIENWERT-LIST"
	path := valueInCommandLog(t, canary)
	for _, args := range [][]string{
		{"audit", "list", "--file", path},
		{"audit", "list", "--file", path, "--type", "request,decision,grant"},
		{"audit", "list", "--file", path, "--json"},
	} {
		code, out, errOut := runCLI(args...)
		if code != 0 {
			t.Fatalf("%v: code %d, stderr %q", args, code, errOut)
		}
		if strings.Contains(out, canary) {
			t.Errorf("%v shows the value:\n%s", args, out)
		}
		if !strings.Contains(out, auditstats.HiddenNotice) {
			t.Errorf("%v lacks the notice:\n%s", args, out)
		}
		if !strings.Contains(out, "select 1") {
			t.Errorf("%v hides the normal command:\n%s", args, out)
		}
	}
	_, out, _ := runCLI("audit", "list", "--file", path, "--type", "grant")
	if !strings.Contains(out, "/usr/bin/psql "+auditstats.HiddenNotice) {
		t.Errorf("the grant does not show the program and the notice:\n%s", out)
	}
}

func TestAuditListNoResult(t *testing.T) {
	// T65 (D97): a38 audit list shows the execution of a delivery whose
	// session ended before the result as "no result".
	path := filepath.Join(t.TempDir(), "audit.db")
	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ref := protocol.Reference{Vault: "beispiel.app.k8s-test", Item: "datenbank-test", Field: "password"}
	cmd := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/true", Cwd: "/tmp/beispielprojekt", TimeoutSeconds: 120, Binding: "program"}
	facts := session.Facts{SessionID: "s-1", Origin: session.OriginLocal, Project: "beispielprojekt"}
	ev := audit.Event{Type: audit.EventExecution, Verified: facts, References: []protocol.Reference{ref}, Command: cmd,
		Result: audit.Result{GrantID: "g-1", Detail: audit.DetailNoResult}}
	if _, err := s.Append(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("audit", "list", "--file", path)
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut)
	}
	if !strings.Contains(out, "no result") || !strings.Contains(out, "execution") {
		t.Errorf("list lacks the outcome:\n%s", out)
	}
	if code, _, errOut := runCLI("audit", "verify", "--file", path); code != 0 {
		t.Errorf("verify code = %d (stderr %q)", code, errOut)
	}
}
