package auditstats

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/seletz/passierschein/internal/audit"
)

// WayOf returns the delivery way of an entry for a view: "exec" for an
// entry with a command of the exec way, "mcp" for a request, a grant or a
// delivery without a command (D77), and "" for each other entry.
func WayOf(e audit.Entry) string {
	if e.Command != nil {
		return Quote(string(e.Command.Way))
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

func quoteArg(a string) string { return Quote(a) }

// Quote returns s for a view of the audit log. Plain visible text stays as
// it is. Each other text is quoted: an empty text, and a text with a
// space, a quote, a backslash or a character that is not plain visible
// text. In the quotes each such character is escaped (\t, \n, \xNN,
// \uNNNN), also a blank or a filler that looks like nothing (U+3164,
// U+2800), a combining mark and a bidi control. So one text cannot read as
// two, cannot hide text and cannot fake a mark such as "… (arguments
// cut)". Letters such as umlauts stay.
func Quote(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool { return !plainRune(r) }) < 0 && utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == ' ' || r == '\'' || plainRune(r):
			b.WriteRune(r)
		case r < 0x80:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r <= 0xFFFF:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
		i += n
	}
	b.WriteByte('"')
	return b.String()
}

// plainRune reports whether r is plain visible text: a letter, a digit, a
// punctuation mark or a symbol that shows a mark of its own. A space, a
// control, a format character, a combining mark, a variation selector and
// a character that shows nothing (Default_Ignorable, U+2800) is not plain.
// The quote, the apostrophe and the backslash are not plain, so that a
// text with them is quoted.
func plainRune(r rune) bool {
	if r < 0x80 {
		return r > 0x20 && r < 0x7f && r != '"' && r != '\'' && r != '\\'
	}
	if !unicode.In(r, unicode.L, unicode.N, unicode.P, unicode.S) {
		return false
	}
	if blankHangul(r) || r == 0x2800 {
		return false
	}
	return !unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// blankHangul reports the Hangul fillers, which show nothing.
func blankHangul(r rune) bool {
	return r == 0x115F || r == 0x1160 || r == 0x3164 || r == 0xFFA0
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
		return "signal " + Quote(x.Signal)
	}
	return "exit " + strconv.Itoa(x.ExitCode)
}
