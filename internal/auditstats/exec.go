package auditstats

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

// WayOf returns the delivery way of an entry for a view: "exec" for an
// entry with a command of the exec way, "mcp" for a request, a grant or a
// delivery without a command (D77), and "" for each other entry.
func WayOf(e audit.Entry) string {
	if e.Command != nil {
		return string(e.Command.Way)
	}
	switch e.Type {
	case audit.EventRequest, audit.EventGrant, audit.EventDelivery:
		return string(audit.WayMCP)
	}
	return ""
}

// CommandText returns the program and the arguments of a command in one
// line (D65). An argument that is empty or has a space, a quote, a
// backslash or a character that is not printable is quoted in Go syntax,
// so that the line is not ambiguous and cannot steer the terminal. A cut
// of the arguments is marked. nil gives "".
func CommandText(c *audit.Command) string {
	if c == nil {
		return ""
	}
	if len(c.Args) == 0 && !c.ArgsTruncated {
		return Clean(quoteArg(c.Program))
	}
	return Clean(quoteArg(c.Program) + " " + ArgsText(c.Args, c.ArgsTruncated))
}

// ArgsText returns the arguments of a command in one line, quoted as in
// [CommandText]. truncated adds the mark of a cut.
func ArgsText(args []string, truncated bool) string {
	parts := make([]string, 0, len(args)+1)
	for _, a := range args {
		parts = append(parts, quoteArg(a))
	}
	if truncated {
		parts = append(parts, "… (arguments cut)")
	}
	return Clean(strings.Join(parts, " "))
}

func quoteArg(a string) string {
	if a == "" || strings.ContainsFunc(a, needsQuote) {
		return strconv.Quote(a)
	}
	return a
}

func needsQuote(r rune) bool {
	return unicode.IsSpace(r) || r == '"' || r == '\'' || r == '\\' || protocol.IsControl(r) || !strconv.IsPrint(r)
}

// ExecutionText returns the short outcome of an execution event (D65):
// "exit N", "signal NAME", "timed out", "not started" or "no result".
// The fields are claims of "a38 mcp".
func ExecutionText(x *audit.Execution) string {
	switch {
	case x == nil:
		return "no result"
	case x.NotStarted:
		return "not started"
	case x.TimedOut:
		return "timed out"
	case x.Signal != "":
		return "signal " + Clean(x.Signal)
	}
	return "exit " + strconv.Itoa(x.ExitCode)
}
