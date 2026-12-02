package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/audit/sqlite"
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
		{3, []string{"execution", " exec ", "exit 3", cmdText}, nil},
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
