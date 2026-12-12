package auditstats

import (
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

func TestComputeExecWay(t *testing.T) {
	// T38 (evaluation of D65, G50): the figures count the deliveries of the
	// exec way and the execution events with their outcome. An entry
	// without a command belongs to the way mcp (D77).
	var l log
	l.approved(0, koord, "r-1", "g-1", refDB)
	l.approved(time.Minute, koord, "r-2", "g-2", refDB)
	cmd := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Cwd: "/tmp", Binding: "program"}
	l.entries[len(l.entries)-1].Command = cmd
	execs := []audit.Execution{
		{ExitCode: 0},
		{ExitCode: 1},
		{ExitCode: -1, Signal: "SIGKILL", TimedOut: true},
		{NotStarted: true},
	}
	for i := range execs {
		l.add(2*time.Minute+time.Duration(i)*time.Second, koord, audit.EventExecution, []protocol.Reference{refDB}, audit.Result{})
		l.entries[len(l.entries)-1].Command = cmd
		l.entries[len(l.entries)-1].Execution = &execs[i]
	}
	st := Compute(l.entries, Scope{}, time.UTC, 5)
	if st.Deliveries != 2 || st.ExecDeliveries != 1 {
		t.Errorf("deliveries %d, exec deliveries %d; want 2, 1", st.Deliveries, st.ExecDeliveries)
	}
	if st.Executions != 4 || st.ExecutionsFailed != 3 {
		t.Errorf("executions %d, failed %d; want 4, 3", st.Executions, st.ExecutionsFailed)
	}
}

func TestWayOf(t *testing.T) {
	// T38 (evaluation of D65, G50) and D77: an entry without a command
	// belongs to the way mcp; only request, grant, delivery and execution
	// have a way.
	exec := &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql"}
	tests := []struct {
		typ  audit.EventType
		cmd  *audit.Command
		want string
	}{
		{audit.EventRequest, nil, "mcp"},
		{audit.EventGrant, nil, "mcp"},
		{audit.EventDelivery, nil, "mcp"},
		{audit.EventDelivery, exec, "exec"},
		{audit.EventRequest, exec, "exec"},
		{audit.EventExecution, exec, "exec"},
		{audit.EventDenial, nil, ""},
		{audit.EventDenial, exec, "exec"},
		{audit.EventBundle, nil, ""},
	}
	for _, tt := range tests {
		e := audit.Entry{Event: audit.Event{Type: tt.typ, Command: tt.cmd}}
		if got := WayOf(e); got != tt.want {
			t.Errorf("WayOf(%s, command %v) = %q, want %q", tt.typ, tt.cmd != nil, got, tt.want)
		}
	}
}

func TestCommandText(t *testing.T) {
	// T38 (evaluation of D65, G50): the command shows the program and the
	// arguments; an argument with a space is quoted; a cut is marked; a
	// control character cannot steer the terminal.
	tests := []struct {
		cmd  *audit.Command
		want string
	}{
		{nil, ""},
		{&audit.Command{Program: "/usr/bin/psql"}, "/usr/bin/psql"},
		{&audit.Command{Program: "/usr/bin/psql", Args: []string{"-h", "datenbank-dev", "-c", "select 1"}}, `/usr/bin/psql -h datenbank-dev -c "select 1"`},
		{&audit.Command{Program: "/bin/sh", Args: []string{"-c", "x"}, ArgsTruncated: true}, "/bin/sh -c x … (arguments cut)"},
		{&audit.Command{Program: "/usr/bin/psql", Args: []string{"a\x1b[31m"}}, `/usr/bin/psql "a\x1b[31m"`},
		{&audit.Command{Program: "/usr/bin/psql", Args: []string{"a\u3164b"}}, `/usr/bin/psql "a\u3164b"`},
		{&audit.Command{Program: "/usr/bin/x\u202e", Args: []string{"… (arguments cut)"}}, `"/usr/bin/x\u202e" "… (arguments cut)"`},
		{&audit.Command{Program: "/usr/bin/psql", Args: []string{""}}, `/usr/bin/psql ""`},
	}
	for _, tt := range tests {
		if got := CommandText(tt.cmd); got != tt.want {
			t.Errorf("CommandText(%+v) = %q, want %q", tt.cmd, got, tt.want)
		}
	}
}

func TestExecutionText(t *testing.T) {
	// T38 (evaluation of D65, G50): the short outcome of an execution.
	tests := []struct {
		x    *audit.Execution
		want string
	}{
		{nil, "no result"},
		{&audit.Execution{}, "exit 0"},
		{&audit.Execution{ExitCode: 2}, "exit 2"},
		{&audit.Execution{ExitCode: -1, Signal: "SIGTERM"}, "signal SIGTERM"},
		{&audit.Execution{ExitCode: -1, Signal: "SIGKILL", TimedOut: true}, "timed out"},
		{&audit.Execution{NotStarted: true}, "not started"},
	}
	for _, tt := range tests {
		if got := ExecutionText(tt.x); got != tt.want {
			t.Errorf("ExecutionText(%+v) = %q, want %q", tt.x, got, tt.want)
		}
	}
}

func TestQuote(t *testing.T) {
	// T38 (evaluation of D65, G50): each text that is not plain visible
	// text is quoted, and each character that is not plain visible text is
	// escaped, so that one argument cannot read as two, cannot hide text
	// and cannot fake the mark of a cut. Plain letters such as umlauts
	// stay.
	tests := []struct {
		in, want string
	}{
		{"psql", "psql"},
		{"Aufträge", "Aufträge"},
		{"select-1", "select-1"},
		{"\u2026", "\u2026"},
		{"", "\"\""},
		{"a b", "\"a b\""},
		{"a\tb", "\"a\\tb\""},
		{"a\nb", "\"a\\nb\""},
		{"a\"b", "\"a\\\"b\""},
		{"a\\b", "\"a\\\\b\""},
		{"a'b", "\"a'b\""},
		{"a\x1b[31m", "\"a\\x1b[31m\""},
		{"a\u202eb", "\"a\\u202eb\""},
		{"a\u2066b", "\"a\\u2066b\""},
		{"a\u200bb", "\"a\\u200bb\""},
		{"a\u3164b", "\"a\\u3164b\""},
		{"a\u115fb", "\"a\\u115fb\""},
		{"a\u1160b", "\"a\\u1160b\""},
		{"a\uffa0b", "\"a\\uffa0b\""},
		{"a\u2800b", "\"a\\u2800b\""},
		{"a\u00a0b", "\"a\\u00a0b\""},
		{"a\u2028b", "\"a\\u2028b\""},
		{"a\ufe0fb", "\"a\\ufe0fb\""},
		{"e\u0301", "\"e\\u0301\""},
		{"\u2026 (arguments cut)", "\"\u2026 (arguments cut)\""},
		{"\xff", "\"\\xff\""},
		{"a\U000e0041", "\"a\\U000e0041\""},
	}
	for _, tt := range tests {
		if got := Quote(tt.in); got != tt.want {
			t.Errorf("Quote(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}
