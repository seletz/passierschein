package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// ---- 3A: inline edit in the VM table -------------------------------------

func (m *model) screen3A(remove bool) frame {
	th := m.th
	wd := worlds[0]
	c := m.vmColumns(false)
	lines := []string{
		th.Title.Render(" VMS OF welt-a") + th.Muted.Render("  node a38-welt-a · environments ") + m.envs(wd.Envs),
		m.vmHead(c),
	}
	for i, v := range wd.VMs {
		switch {
		case i == 1 && remove:
			row := pad(v.Name, c.name) + " " + pad(v.NodeID, c.node) + " " + pad(v.Tags, c.tags) + " " + pad("REMOVE?", c.state) + " " + pad(v.Projects, c.projects) + " " + pad(v.Last, c.last)
			lines = append(lines, th.Alarm.Render(pad("✗"+row, m.w)))
		case i == 1:
			edit := lipgloss.NewStyle().Underline(true).Foreground(th.Accent).Bold(true)
			row := " " + th.Mark.Render("✎") + pad("", 0) +
				pad(v.Name, c.name-1) + " " + th.Muted.Render(pad(v.NodeID, c.node)) + " " + th.Muted.Render(pad(v.Tags, c.tags)) + " " +
				padStyled(m.state(v.State), c.state) + " " + edit.Render(pad("beispielprojekt, datenb█", c.projects)) + " " + th.Muted.Render(pad(v.Last, c.last))
			lines = append(lines, row)
			lines = append(lines, strings.Repeat(" ", 1+c.name+c.node+c.tags+c.state+4)+th.Muted.Render("┗ ")+th.AccentText.Render("datenbank-dev")+th.Muted.Render(" · beispielprojekt-2  (tab completes)"))
		default:
			lines = append(lines, m.vmRow(c, wd.Name, v, false))
		}
	}
	lines = append(lines, "", th.Muted.Render(" Name and projects are editable in the row. Node ID, tags and the world come from the tailnet and are not editable."),
		th.Muted.Render(" r renames, p sets the projects, D removes. Each change goes to the configuration file only after enter."))
	ctx := " " + th.Label.Render("edit › projects of vm-beispiel-2") + th.Muted.Render("  comma-separated · tab completes · enter saves · esc discards")
	hints := [][2]string{{"enter", "save"}, {"tab", "complete"}, {"esc", "discard"}, {"^c", "quit"}}
	if remove {
		ctx = " " + th.BadText.Render("REMOVE vm-beispiel-2 from welt-a?") + " Its grants end now; its next connection is a new attempt. Type " + th.Strong.Render("remove") + ": " + th.AccentText.Render("rem█")
		hints = [][2]string{{"type", "remove"}, {"enter", "remove if typed"}, {"esc", "keep"}, {"^c", "quit"}}
	}
	return frame{
		tabs: append(append([]string{}, baseTabs...), "worlds"), active: 3, crumbs: []string{"welt-a"},
		context: ctx,
		body:    lines,
		hints:   hints,
	}
}

// ---- 3B: a form view of one VM ---------------------------------------------

func (m *model) screen3B(remove bool) frame {
	th := m.th
	v := worlds[0].VMs[1]
	lw := 13
	input := func(s string, focus bool) string {
		if focus {
			return th.Selected.Render(pad(s, 28))
		}
		return lipgloss.NewStyle().Underline(true).Render(pad(s, 28))
	}
	check := func(on bool, name, note string) string {
		box := "[ ]"
		if on {
			box = th.GoodText.Render("[x]")
		}
		return "   " + strings.Repeat(" ", lw+1) + box + " " + name + th.Muted.Render(note)
	}
	lines := []string{
		th.Title.Render(" VM vm-beispiel-2 IN welt-a"),
		"",
		th.Label.Render(" FROM THE TAILNET") + th.Muted.Render("  (not editable)"),
		m.field("World", "welt-a", lw),
		m.field("Node ID", v.NodeID, lw),
		m.field("Tags", v.Tags, lw),
		m.field("Address", v.Addr, lw),
		m.field("Admitted", "2026-12-10 09:21 by the owner", lw),
		"",
		th.Label.Render(" ASSIGNMENT") + th.Muted.Render("  (in the configuration file)"),
		m.field("Name", input("vm-beispiel-2b", false)+th.Muted.Render("  was vm-beispiel-2"), lw),
		m.field("Projects", th.Muted.Render("the VM can ask only for these projects"), lw),
		check(true, "beispielprojekt", ""),
		check(false, "datenbank-dev", th.CautionText.Render("  was on")),
		th.Selected.Render(check(false, "beispielprojekt-2", "")),
		"",
		th.Label.Render(" CHANGES") + "  name vm-beispiel-2 → vm-beispiel-2b · project datenbank-dev removed",
		"",
		"   " + th.Strong.Render("[ ctrl+s save ]") + "   " + th.Strong.Render("[ esc discard ]") + "   " + th.BadText.Render("[ D remove VM… ]"),
	}
	f := frame{
		tabs: append(append([]string{}, baseTabs...), "worlds"), active: 3, crumbs: []string{"welt-a", "vm-beispiel-2"},
		context: " " + th.AccentText.Render("2 unsaved changes") + th.Muted.Render(" · tab next field · space toggles a project"),
		body:    lines,
		hints:   [][2]string{{"tab", "next field"}, {"space", "toggle"}, {"ctrl+s", "save"}, {"esc", "discard"}, {"D", "remove…"}, {"?", "help"}},
	}
	if remove {
		parts := []string{
			th.BadText.Render("✗ REMOVE vm-beispiel-2 FROM welt-a"),
			"",
			"What happens:",
			"  · the assignment leaves the configuration file",
			"  · the live grants of the VM end now",
			"  · the next connection of the node is a new attempt",
			"  · the audit log keeps the entries of the VM",
			"",
			th.Strong.Render("Type the VM name to remove it: ") + th.Selected.Render(pad("vm-beispiel-█", 18)),
			"",
			th.Strong.Render("[ esc keep the VM ]") + "   " + th.Muted.Render("[ enter remove: locked until the name matches ]"),
		}
		f.overlay = th.Border.BorderForeground(th.Bad).Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(min(m.w-4, 74)).Render(strings.Join(parts, "\n"))
		f.crumbs = append(f.crumbs, "remove")
		f.hints = [][2]string{{"type", "VM name"}, {"enter", "remove"}, {"esc", "keep"}, {"^c", "quit"}}
	}
	return f
}
