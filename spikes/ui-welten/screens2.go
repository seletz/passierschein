package main

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// dashed is the border of the claims, as in the approval window: the
// claims are not verified.
var dashed = lipgloss.Border{
	Top: "╌", Bottom: "╌", Left: "╎", Right: "╎",
	TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘",
}

// verifiedLines are the facts that the daemon has from the tailnet (WhoIs)
// and from the node that took the connection.
func (m *model) verifiedLines(lw int) []string {
	v := waitingVM
	th := m.th
	return []string{
		th.GoodText.Bold(true).Render("✓ VERIFIED") + th.Muted.Render(" by the tailnet (WhoIs) and the node of the daemon"),
		m.field("World", th.Strong.Render("welt-a")+th.Muted.Render("  (node a38-welt-a took the connection)"), lw),
		m.field("Node ID", v.NodeID+th.Muted.Render("  (counts only in welt-a)"), lw),
		m.field("Node name", v.Name, lw),
		m.field("Tags", v.Tags, lw),
		m.field("Address", v.Addr, lw),
		m.field("First seen", "2026-12-12 10:51:14", lw),
	}
}

// claimLines are the statements of a38 mcp in the VM.
func (m *model) claimLines(lw int) []string {
	th := m.th
	out := []string{th.Muted.Render("CLAIMS of the agent: NOT verified")}
	for _, c := range claims {
		out = append(out, "   "+th.Muted.Render(pad(c[0], lw))+" "+th.Muted.Italic(true).Render(c[1]))
	}
	return out
}

func (m *model) claimBox(w, lw int) string {
	return m.th.Muted.Border(dashed).BorderForeground(m.th.Rule.GetForeground()).Padding(0, 1).Width(w).Render(strings.Join(m.claimLines(lw), "\n"))
}

func (m *model) afterLines(lw int) []string {
	th := m.th
	return []string{
		th.Label.Render("AFTER ADMISSION") + th.Muted.Render("  written to the configuration file"),
		m.field("Projects", th.CautionText.Render("none")+th.Muted.Render("  (you set them in the VM view; no request passes before)"), lw),
		m.field("Environments", m.envs(worlds[0].Envs)+th.Muted.Render("  (those of welt-a)"), lw),
	}
}

// ---- 2A: a banner at the top of each view --------------------------------

func (m *model) screen2A(confirm bool) frame {
	th := m.th
	v := waitingVM
	bar := lipgloss.NewStyle().Background(th.Caution).Foreground(lipgloss.Color("#000000")).Bold(true)
	lines := []string{
		bar.Render(pad(" ▲ NEW VM WAITING IN welt-a   1 of 1   the request of the VM waits until you decide", m.w)),
		" " + th.GoodText.Bold(true).Render("✓ VERIFIED") + "  world " + th.Strong.Render("welt-a") + " · node ID " + v.NodeID + " · tags " + v.Tags + " · address " + v.Addr + " · first seen 10:51",
		" " + th.Muted.Render("CLAIMS  ") + th.Muted.Italic(true).Render("host name vm-beispiel-3 · session beispielprojekt-feature · project beispielprojekt") + th.Muted.Render("  (NOT verified)"),
	}
	if confirm {
		lines = append(lines, " "+th.BadText.Render("ADMIT?")+" Type the world name "+th.Strong.Render("welt-a")+" and press enter to admit vm-beispiel-3: "+th.AccentText.Render("welt-█")+th.Muted.Render("   esc cancels"))
	} else {
		lines = append(lines, " "+th.Mark.Render("A")+" admit (asks again) · "+th.Mark.Render("X")+" reject · "+th.Mark.Render("v")+" view the facts"+th.Muted.Render("   lower-case a and x do nothing; enter does nothing"))
	}
	lines = append(lines, th.Rule.Render(strings.Repeat("╌", m.w)))
	lines = append(lines, m.overviewTop()...)
	lines = append(lines, "")
	lines = append(lines, m.overviewFigures()...)
	hints := [][2]string{{"A", "admit…"}, {"X", "reject"}, {"v", "facts"}, {"t", "range"}, {"1/2/3", "view"}, {"?", "help"}, {"q", "quit"}}
	if confirm {
		hints = [][2]string{{"enter", "admit if the name matches"}, {"esc", "cancel"}, {"^c", "quit"}}
	}
	return frame{
		tabs: baseTabs, active: 0,
		context: " " + th.Muted.Render("~/.local/state/a38/audit.db") + " · 214 entries · " + th.GoodText.Render("chain intact") + " · last 7 days",
		body:    lines,
		hints:   hints,
	}
}

// ---- 2B: a modal dialog over the current view ----------------------------

func (m *model) screen2B() frame {
	th := m.th
	lw := 12
	inner := min(m.w-8, 84)
	if m.h < 30 {
		inner = m.w - 6
	}
	small := m.h < 30
	parts := []string{th.CautionText.Bold(true).Render("▲ A NEW VM WANTS TO CONNECT TO welt-a")}
	if !small {
		parts = append(parts, th.Muted.Render("The VM is not in the configuration. Its request waits until you decide."), "")
	}
	parts = append(parts, m.verifiedLines(lw)...)
	if small {
		// Short of rows: the claims without their box, the first three.
		cl := m.claimLines(lw)
		parts = append(parts, cl[:4]...)
		parts = append(parts, m.field("Projects", th.CautionText.Render("none")+th.Muted.Render(" after admission; set them in the VM view"), lw))
	} else {
		parts = append(parts, "", m.claimBox(inner-2, lw), "")
		parts = append(parts, m.afterLines(lw)...)
		parts = append(parts, "")
	}
	locked := "[ ctrl+a admit: locked until the name matches ]"
	if small {
		locked = "[ ctrl+a admit: locked ]"
	}
	parts = append(parts,
		th.Strong.Render("To admit, type the VM name: ")+th.Selected.Render(pad("vm-beispiel█", 20)),
		th.BadText.Render("[ x reject ]")+"   "+th.Strong.Render("[ esc later ]")+"   "+th.Muted.Render(locked),
	)
	if !small {
		parts = append(parts, th.Muted.Render("No button has the focus. enter does nothing. \"later\" keeps the VM waiting."))
	}
	box := th.Border.BorderForeground(th.Caution).Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(inner + 4).Render(strings.Join(parts, "\n"))
	base := m.screen1A()
	base.overlay = box
	base.crumbs = []string{"admit vm-beispiel-3"}
	base.hints = [][2]string{{"type", "VM name"}, {"ctrl+a", "admit"}, {"x", "reject"}, {"esc", "later"}, {"^c", "quit"}}
	return base
}

// ---- 2C: an inbox "waiting" with a detail pane ---------------------------

func (m *model) screen2C() frame {
	th := m.th
	lw := 12
	left := 34
	right := m.w - left - 3
	list := []string{
		th.Title.Render(" WAITING 1"),
		th.Label.Render(" " + pad("WORLD", 7) + " " + pad("VM", 14) + " " + "SINCE"),
	}
	list = append(list, ansi.Truncate(m.selected(pad("welt-a", 7)+" "+pad("vm-beispiel-3", 14)+" 10:51"), left, ""))
	list = append(list, "", th.Muted.Render(" DECIDED, last 7 days"),
		" "+th.Muted.Render(pad("welt-b", 7)+" "+pad("vm-beispiel-5", 14)+" ")+th.BadText.Render("rejected"),
		" "+th.Muted.Render(pad("welt-a", 7)+" "+pad("vm-beispiel-2", 14)+" ")+th.GoodText.Render("admitted"),
		" "+th.Muted.Render(pad("welt-a", 7)+" "+pad("vm-beispiel-1", 14)+" ")+th.GoodText.Render("admitted"),
	)
	det := []string{th.Title.Render("vm-beispiel-3 in welt-a") + th.Muted.Render("  first connection attempt"), ""}
	det = append(det, m.verifiedLines(lw)...)
	det = append(det, "")
	det = append(det, strings.Split(m.claimBox(right-4, lw), "\n")...)
	det = append(det, "")
	det = append(det, m.afterLines(lw)...)
	det = append(det, "",
		th.Mark.Render("a")+" admit…   "+th.Mark.Render("x")+" reject…   "+th.Muted.Render("each asks again: y admits or rejects, any other key cancels"),
	)
	var lines []string
	sep := th.Rule.Render("│")
	for i := 0; i < max(len(list), len(det)); i++ {
		l, r := "", ""
		if i < len(list) {
			l = list[i]
		}
		if i < len(det) {
			r = det[i]
		}
		lines = append(lines, padStyled(ansi.Truncate(l, left, ""), left)+" "+sep+" "+ansi.Truncate(r, right, ""))
	}
	return frame{
		tabs: append(append([]string{}, baseTabs...), "waiting 1"), active: 3,
		context: m.worldContext(),
		body:    lines,
		hints:   [][2]string{{"↑/↓", "attempt"}, {"a", "admit…"}, {"x", "reject…"}, {"1/2/3/4", "view"}, {"?", "help"}, {"q", "quit"}},
	}
}
