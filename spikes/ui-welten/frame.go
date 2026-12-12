package main

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// model shows one static screen of the spike. The keys do nothing except
// q, which ends the program. Each screen is one variant of one decision.
type model struct {
	screen string
	w, h   int
	th     theme
}

func newModel(screen string) *model {
	return &model{screen: screen, w: 120, h: 36, th: newTheme(true)}
}

func (m *model) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.th = newTheme(msg.IsDark())
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

// frame is the content of one screen in the frame of a38 tui.
type frame struct {
	tabs    []string // names of the tabs
	active  int      // index of the active tab
	crumbs  []string // panes after the active tab, joined with ›
	context string   // first line of the body
	body    []string
	hints   [][2]string // key and description of the footer
	overlay string      // a box in the middle of the body, over the dimmed body
}

var baseTabs = []string{"overview", "events", "sessions"}

// render renders a frame like a38 tui: the header with the program name
// and the tabs, a rule, the body, a rule and the footer.
func (m *model) frame(f frame) string {
	w, bh := m.w, m.h-4
	rule := m.th.Rule.Render(strings.Repeat("─", w))
	body := append([]string{f.context}, f.body...)
	for len(body) < bh {
		body = append(body, "")
	}
	body = body[:bh]
	for i := range body {
		body[i] = ansi.Truncate(body[i], w, "")
	}
	bodyText := strings.Join(body, "\n")
	if f.overlay != "" {
		dim := make([]string, len(body))
		for i, l := range body {
			dim[i] = m.th.Muted.Render(ansi.Strip(l))
		}
		box := strings.Split(f.overlay, "\n")
		bw := lipgloss.Width(f.overlay)
		x, y := max((w-bw)/2, 0), max((bh-len(box))/2, 0)
		for i, bl := range box {
			if y+i >= len(dim) {
				break
			}
			bg := dim[y+i] + strings.Repeat(" ", w)
			dim[y+i] = ansi.Truncate(bg, x, "") + bl + ansi.Cut(bg, x+bw, w)
		}
		bodyText = strings.Join(dim, "\n")
	}
	return strings.Join([]string{m.header(f), rule, bodyText, rule, m.footer(f.hints)}, "\n")
}

func (m *model) header(f frame) string {
	left := " " + m.th.gradient("a38 tui")
	tabs := make([]string, len(f.tabs))
	for i, name := range f.tabs {
		n := strconv.Itoa(i + 1)
		if i != f.active {
			tabs[i] = " " + m.th.Mark.Render(n) + " " + name + " "
			continue
		}
		t := m.th.Active.Render("[" + n + " " + name + "]")
		for _, c := range f.crumbs {
			t += m.th.AccentText.Render(" › " + c)
		}
		tabs[i] = t
	}
	right := strings.Join(tabs, " ") + " "
	status := m.th.Muted.Render("updated 10:52:07")
	gap := m.w - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < ansi.StringWidth(status)+2 {
		return ansi.Truncate(left+strings.Repeat(" ", max(gap, 1))+right, m.w, "")
	}
	p := (gap - ansi.StringWidth(status)) / 2
	return left + strings.Repeat(" ", p) + status + strings.Repeat(" ", gap-p-ansi.StringWidth(status)) + right
}

func (m *model) footer(hints [][2]string) string {
	st := m.th.help()
	sep := st.ShortSeparator.Inline(true).Render(" • ")
	var b strings.Builder
	total := 0
	for i, h := range hints {
		item := st.ShortKey.Inline(true).Render(h[0]) + " " + st.ShortDesc.Inline(true).Render(h[1])
		if i > 0 {
			item = sep + item
		}
		if total+ansi.StringWidth(item) > m.w-2 {
			b.WriteString(" " + st.Ellipsis.Inline(true).Render("…"))
			break
		}
		total += ansi.StringWidth(item)
		b.WriteString(item)
	}
	return " " + b.String()
}

// ---- helpers -------------------------------------------------------------

func cut(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return ansi.Truncate(s, n, "…")
}

func pad(s string, n int) string {
	s = cut(s, n)
	return s + strings.Repeat(" ", max(n-ansi.StringWidth(s), 0))
}

// padStyled fills a styled text to n cells.
func padStyled(s string, n int) string {
	return s + strings.Repeat(" ", max(n-ansi.StringWidth(s), 0))
}

// selected renders the selected row like a38 tui: the mark ▸ and the row
// on the selection background.
func (m *model) selected(row string) string {
	line := ansi.Strip(row)
	line += strings.Repeat(" ", max(m.w-1-ansi.StringWidth(line), 0))
	return m.th.Mark.Inherit(m.th.Selected).Render("▸") + m.th.Selected.Render(line)
}

// state renders a state with its word and its colour. Colour is only an
// aid: the word differs in each state.
func (m *model) state(s string) string {
	switch s {
	case "joined", "admitted":
		return m.th.GoodText.Render(s)
	case "waiting":
		return m.th.CautionText.Bold(true).Render("WAITING")
	case "not joined":
		return m.th.CautionText.Render("NOT JOINED")
	case "error":
		return m.th.BadText.Render("ERROR")
	case "rejected":
		return m.th.BadText.Render("rejected")
	case "removed":
		return m.th.Muted.Render("removed")
	}
	return s
}

// stateWord is the word of a state without colour, for a selected row.
func stateWord(s string) string {
	switch s {
	case "waiting", "not joined", "error":
		return strings.ToUpper(s)
	}
	return s
}

// envs renders the allowed environments of a world. prod has the colour
// of a danger; test names its binding.
func (m *model) envs(es []env) string {
	parts := make([]string, 0, len(es))
	for _, e := range es {
		switch e.Name {
		case "prod":
			parts = append(parts, m.th.BadText.Render("prod")+m.th.Muted.Render("(cmd)"))
		case "test":
			parts = append(parts, "test"+m.th.Muted.Render("(cmd)"))
		default:
			parts = append(parts, e.Name)
		}
	}
	return strings.Join(parts, " ")
}

// envsPlain is envs without styles, for a selected row.
func envsPlain(es []env) string {
	parts := make([]string, 0, len(es))
	for _, e := range es {
		if e.Name == "dev" {
			parts = append(parts, e.Name)
			continue
		}
		parts = append(parts, e.Name+"(cmd)")
	}
	return strings.Join(parts, " ")
}

// field renders a label and a value of a fact list.
func (m *model) field(label, value string, lw int) string {
	return "   " + m.th.Label.Render(pad(label, lw)) + " " + value
}

// box renders a panel with a rounded border in the given colour.
func (m *model) box(border lipgloss.Style, w int, lines ...string) string {
	return border.Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(w).Render(strings.Join(lines, "\n"))
}

func (m *model) waitingCount() int {
	n := 0
	for _, wd := range worlds {
		for _, v := range wd.VMs {
			if v.State == "waiting" {
				n++
			}
		}
	}
	return n
}
