package auditdemo

import (
	"context"
	"fmt"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// GenerateExec appends one command of the exec way for test, from the
// request to the execution (D65), and one approved command for prod with
// an exit code other than 0. The command of test starts 20 minutes before
// end, the command of prod 10 minutes later; the events of a command are
// 2 seconds apart. clk must be the clock of the store and must not be
// after the first event. The data is neutral.
func GenerateExec(ctx context.Context, store audit.Store, clk *clock.Fake, end time.Time) error {
	start := end.Add(-20 * time.Minute)
	if clk.Now().After(start) {
		return fmt.Errorf("auditdemo: the clock %s is after the first event of the exec way %s", clk.Now().UTC().Format(time.RFC3339), start.UTC().Format(time.RFC3339))
	}
	facts := session.Facts{SessionID: "demo-exec-1", Origin: session.OriginLocal, Project: "beispielprojekt",
		PeerUID: 501, PeerPID: 4242, Process: "/usr/local/bin/coding-agent", Cwd: "/home/beispiel/develop/beispielprojekt"}
	runs := []struct {
		env      string
		binding  string
		lifetime int64
		exec     audit.Execution
	}{
		{"test", "program", 1800, audit.Execution{ExitCode: 0, DurationMS: 412, StdoutBytes: 38, Masked: 0}},
		{"prod", "command", 0, audit.Execution{ExitCode: 2, DurationMS: 95, StderrBytes: 61, Masked: 1}},
	}
	for i, r := range runs {
		ref := protocol.Reference{Vault: "beispiel.app.k8s-" + r.env, Item: "datenbank-" + r.env, Field: "password"}
		cmd := &audit.Command{
			Way: audit.WayExec, Program: "/opt/homebrew/bin/psql",
			Args: []string{"-h", "datenbank-" + r.env + ".beispiel.internal", "-U", "beispiel", "-c", "select count(*) from auftrag"},
			Cwd:  "/home/beispiel/develop/beispielprojekt",
			Env:  []audit.EnvVar{{Name: "PGPASSWORD", Reference: ref}}, TimeoutSeconds: 120, Binding: r.binding,
		}
		req, grant := "demo-exec-req-"+r.env, "demo-exec-grant-"+r.env
		x := r.exec
		x.ExecRequestID = "demo-exec-" + r.env
		events := []audit.Event{
			{Type: audit.EventRequest, Command: cmd},
			{Type: audit.EventBundle, Result: audit.Result{RequestID: req}},
			{Type: audit.EventDecision, Result: audit.Result{RequestID: req, LifetimeSeconds: r.lifetime, Detail: "approved"}},
			{Type: audit.EventGrant, Command: cmd, Result: audit.Result{RequestID: req, GrantID: grant, LifetimeSeconds: r.lifetime}},
			{Type: audit.EventDelivery, Command: cmd, Result: audit.Result{GrantID: grant}},
			{Type: audit.EventExecution, Command: cmd, Execution: &x},
		}
		for j, ev := range events {
			at := start.Add(time.Duration(i)*10*time.Minute + time.Duration(j)*2*time.Second)
			if d := at.Sub(clk.Now()); d > 0 {
				clk.Advance(d)
			}
			ev.Verified, ev.References = facts, []protocol.Reference{ref}
			ev.Claims = session.Claims{SessionName: "beispiel-koordinator", Agent: "coding-agent",
				Task: "Zahl der Aufträge in " + r.env + " prüfen", Reason: "Migration 42 verifizieren"}
			if _, err := store.Append(ctx, ev); err != nil {
				return err
			}
		}
	}
	return nil
}
