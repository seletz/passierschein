package auditstats

import (
	"strings"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/session"
)

// HiddenNotice is the text that a view shows in place of the arguments,
// the working directory, the task and the reason of a hidden entry (G51).
// It has spaces and no quotes, so no quoted argument can look like it.
const HiddenNotice = "(hidden: the command contains a value of a credential)"

// ValueInCommand returns the numbers of the entries that can hold a value
// of a credential in the command, the task or the reason (G51). These are
// the entries of each exec call that ended with the denial "value in
// command" (audit.DetailValueInCommand). entries are in the sequence of
// their numbers.
//
// The audit log has no ID that links the entries of one exec call. Each
// call writes the event "request" with its command. Each end of a call
// names its command, apart from the denial "value in command": that
// denial has no command (RI14). So at this denial, the entries of each
// call of the session that is still open are hidden. If the session has
// more than one open call, the result hides more than the one call.
// The audit log stays as it is.
func ValueInCommand(entries []audit.Entry) map[uint64]bool {
	type open struct {
		key  string
		seqs []uint64
	}
	pending := map[session.ID][]*open{}
	hidden := map[uint64]bool{}
	for _, e := range entries {
		sid := e.Verified.SessionID
		if e.Command == nil {
			if e.Type == audit.EventDenial && e.Result.Detail == audit.DetailValueInCommand {
				for _, o := range pending[sid] {
					for _, s := range o.seqs {
						hidden[s] = true
					}
				}
				delete(pending, sid)
			}
			continue
		}
		if e.Command.Way != audit.WayExec {
			continue
		}
		key := commandKey(e.Command)
		if e.Type == audit.EventRequest {
			pending[sid] = append(pending[sid], &open{key: key, seqs: []uint64{e.Seq}})
			continue
		}
		calls := pending[sid]
		i := len(calls) - 1
		for i >= 0 && calls[i].key != key {
			i--
		}
		if i < 0 {
			continue
		}
		switch e.Type {
		case audit.EventDenial, audit.EventExpiry, audit.EventError, audit.EventDelivery:
			// The call ended without the denial "value in command".
			pending[sid] = append(calls[:i], calls[i+1:]...)
		default:
			calls[i].seqs = append(calls[i].seqs, e.Seq)
		}
	}
	return hidden
}

// commandKey identifies the command of an exec call in its events. The
// event "request" names the program as the agent sent it, the later
// events the resolved path (D63); so the key has no program.
func commandKey(c *audit.Command) string {
	parts := append([]string{c.Cwd}, c.Args...)
	if c.ArgsTruncated {
		parts = append(parts, "\x00cut")
	}
	return strings.Join(parts, "\x00")
}

// Hide returns a copy of e without the arguments, the working directory,
// the task and the reason (G51). The program and the variables stay. The
// copy shares no slice with e.
func Hide(e audit.Entry) audit.Entry {
	e.Claims.Task, e.Claims.Reason = "", ""
	if e.Command != nil {
		c := *e.Command
		c.Args, c.ArgsTruncated, c.Cwd = nil, false, ""
		c.Env = append([]audit.EnvVar(nil), c.Env...)
		e.Command = &c
	}
	e.References = append(e.References[:0:0], e.References...)
	// The accounts stay visible (D93).
	e.Accounts = append(e.Accounts[:0:0], e.Accounts...)
	return e
}

// HiddenCommandText returns the program of a hidden command and
// [HiddenNotice] in one line. nil gives "".
func HiddenCommandText(c *audit.Command) string {
	if c == nil {
		return ""
	}
	return Clean(Quote(c.Program) + " " + HiddenNotice)
}
