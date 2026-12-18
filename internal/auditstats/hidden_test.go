package auditstats

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

const canary = "A38-KANARIENWERT"

// call is one entry of a test log: the session, the type, the arguments
// of the command (nil: no command) and the detail.
type call struct {
	sid    string
	typ    audit.EventType
	args   []string
	detail string
}

func callLog(calls []call) []audit.Entry {
	out := make([]audit.Entry, len(calls))
	for i, c := range calls {
		e := audit.Entry{Seq: uint64(i + 1)}
		e.Type = c.typ
		e.Verified = session.Facts{SessionID: session.ID(c.sid), Project: "beispielprojekt"}
		e.Claims = session.Claims{SessionName: "beispiel-tests", Task: "task " + strings.Join(c.args, " ")}
		if c.args != nil {
			e.Command = &audit.Command{Way: audit.WayExec, Program: "/usr/bin/psql", Args: c.args, Cwd: "/tmp/beispielprojekt"}
		}
		if c.detail != "" {
			e.Result = audit.Result{Code: protocol.CodeInvalidRequest, Detail: c.detail}
		}
		out[i] = e
	}
	return out
}

func TestValueInCommand(t *testing.T) {
	// T39 and T38 (evaluation of D65), G51: the evaluation finds the
	// entries of each exec call that ended with the denial "value in
	// command". The denial has no command; each other end of an exec call
	// names its command. The entries of each open call of the session are
	// hidden; the entries of a call with an other end stay.
	bad := []string{"-c", "login " + canary}
	good := []string{"-c", "select 1"}
	other := []string{"-c", "select 2"}
	vic := audit.DetailValueInCommand
	tests := []struct {
		name  string
		calls []call
		want  []uint64
	}{
		{"one call", []call{
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventDecision, bad, ""},
			{"s-1", audit.EventGrant, bad, ""},
			{"s-1", audit.EventDenial, nil, vic},
			{"s-1", audit.EventExpiry, nil, ""},
		}, []uint64{1, 2, 3}},
		{"normal call before", []call{
			{"s-1", audit.EventRequest, good, ""},
			{"s-1", audit.EventDelivery, good, ""},
			{"s-1", audit.EventExecution, good, ""},
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventDenial, nil, vic},
			{"s-1", audit.EventRequest, good, ""},
			{"s-1", audit.EventDelivery, good, ""},
		}, []uint64{4}},
		{"other denial with the command", []call{
			{"s-1", audit.EventRequest, other, ""},
			{"s-1", audit.EventDenial, other, "denied by the human"},
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventDenial, nil, vic},
		}, []uint64{3}},
		{"two open calls of the session", []call{
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventRequest, other, ""},
			{"s-1", audit.EventDecision, other, ""},
			{"s-1", audit.EventDenial, nil, vic},
			{"s-1", audit.EventGrant, other, ""},
			{"s-1", audit.EventDelivery, other, ""},
		}, []uint64{1, 2, 3}},
		{"other session", []call{
			{"s-2", audit.EventRequest, good, ""},
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventDenial, nil, vic},
			{"s-2", audit.EventDelivery, good, ""},
		}, []uint64{2}},
		{"no denial", []call{
			{"s-1", audit.EventRequest, bad, ""},
			{"s-1", audit.EventDelivery, bad, ""},
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Sorted(maps.Keys(ValueInCommand(callLog(tt.calls))))
			if !slices.Equal(got, tt.want) {
				t.Errorf("hidden = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHide(t *testing.T) {
	// T39 and T38 (evaluation of D65), G51: a hidden entry keeps the
	// program and loses the arguments, the working directory, the task
	// and the reason. The entry of the log stays as it is.
	e := callLog([]call{{"s-1", audit.EventRequest, []string{"-c", canary}, ""}})[0]
	e.Claims.Reason = "reason " + canary
	e.Command.Cwd = "/tmp/" + canary
	e.Command.ArgsTruncated = true
	h := Hide(e)
	if h.Command.Program != "/usr/bin/psql" || h.Command.Args != nil || h.Command.ArgsTruncated || h.Command.Cwd != "" {
		t.Errorf("command = %+v", *h.Command)
	}
	if h.Claims.Task != "" || h.Claims.Reason != "" || h.Claims.SessionName != "beispiel-tests" {
		t.Errorf("claims = %+v", h.Claims)
	}
	if len(e.Command.Args) != 2 || !strings.Contains(e.Claims.Reason, canary) {
		t.Error("Hide changed the entry")
	}
	if got := HiddenCommandText(h.Command); got != "/usr/bin/psql "+HiddenNotice || strings.Contains(got, canary) {
		t.Errorf("text = %q", got)
	}
	if Hide(audit.Entry{}).Command != nil {
		t.Error("an entry without a command got one")
	}
}
