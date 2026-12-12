package main

import (
	"fmt"
	"strconv"
	"strings"
)

// render picks the screen.
func (m *model) render() string {
	switch m.screen {
	case "1a":
		return m.frame(m.screen1A())
	case "1b":
		return m.frame(m.screen1B())
	case "1b-detail":
		return m.frame(m.screen1BDetail())
	case "1c":
		return m.frame(m.screen1C())
	case "2a":
		return m.frame(m.screen2A(false))
	case "2a-confirm":
		return m.frame(m.screen2A(true))
	case "2b":
		return m.frame(m.screen2B())
	case "2c":
		return m.frame(m.screen2C())
	case "3a":
		return m.frame(m.screen3A(false))
	case "3a-remove":
		return m.frame(m.screen3A(true))
	case "3b":
		return m.frame(m.screen3B(false))
	case "3b-remove":
		return m.frame(m.screen3B(true))
	}
	return "unknown screen " + m.screen + "; press q"
}

// vmColumns returns the widths of the VM table. A narrow window drops the
// tags and the projects.
type vmCols struct{ world, name, node, tags, state, projects, last int }

func (m *model) vmColumns(withWorld bool) vmCols {
	c := vmCols{name: 15, node: 14, tags: 10, state: 9, projects: 30, last: 12}
	if withWorld {
		c.world = 8
	}
	if m.w < 100 {
		c.tags, c.projects = 0, 0
		c.node = 14
	}
	return c
}

func (m *model) vmHead(c vmCols) string {
	h := " "
	if c.world > 0 {
		h += pad("WORLD", c.world) + " "
	}
	h += pad("VM", c.name) + " " + pad("NODE ID", c.node) + " "
	if c.tags > 0 {
		h += pad("TAGS", c.tags) + " "
	}
	h += pad("STATE", c.state) + " "
	if c.projects > 0 {
		h += pad("PROJECTS", c.projects) + " "
	}
	return m.th.Label.Render(h + pad("LAST REQUEST", c.last))
}

func (m *model) vmRow(c vmCols, world string, v vm, sel bool) string {
	cells := ""
	if c.world > 0 {
		cells += pad(world, c.world) + " "
	}
	cells += pad(v.Name, c.name) + " " + pad(v.NodeID, c.node) + " "
	if c.tags > 0 {
		cells += pad(v.Tags, c.tags) + " "
	}
	st := padStyled(m.state(v.State), c.state)
	if sel {
		st = pad(stateWord(v.State), c.state)
	}
	tail := " "
	if c.projects > 0 {
		tail += pad(v.Projects, c.projects) + " "
	}
	tail += pad(v.Last, c.last)
	if sel {
		return m.selected(cells + st + tail)
	}
	return " " + cells + st + tail
}

func vmCount(wd world) string {
	n := map[string]int{}
	for _, v := range wd.VMs {
		n[v.State]++
	}
	var parts []string
	for _, s := range []string{"admitted", "waiting", "rejected", "removed"} {
		if n[s] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n[s], s))
		}
	}
	if len(parts) == 0 {
		return "no VM"
	}
	return strings.Join(parts, ", ")
}

func lastRequest(wd world) string {
	last := "-"
	for _, v := range wd.VMs {
		if v.Last != "-" && v.Last > last {
			last = v.Last
		}
	}
	return last
}

func (m *model) worldContext() string {
	joined := 0
	for _, wd := range worlds {
		if wd.State == "joined" {
			joined++
		}
	}
	segs := []string{
		m.th.Muted.Render("config ~/.config/a38/config.toml"),
		fmt.Sprintf("%d worlds, %d joined", len(worlds), joined),
		m.th.CautionText.Bold(true).Render(fmt.Sprintf("%d VM waiting", m.waitingCount())),
	}
	return " " + strings.Join(segs, m.th.Muted.Render(" · "))
}

// ---- 1A: own tab "worlds", list of worlds above, VMs of the world below --

func (m *model) screen1A() frame {
	th := m.th
	wn, ns, st, ev, vms := 8, 12, 11, 24, 30
	narrow := m.w < 100
	if narrow {
		ns, ev, vms = 0, 23, 30
	}
	head := " " + pad("WORLD", wn) + " "
	if ns > 0 {
		head += pad("NODE", ns) + " "
	}
	head += pad("STATE", st) + " " + pad("ENVIRONMENTS", ev) + " " + pad("VMS", vms)
	if !narrow {
		head += " LAST REQUEST"
	}
	last := func(wd world) string {
		if narrow {
			return ""
		}
		return " " + lastRequest(wd)
	}
	lines := []string{th.Title.Render(" WORLDS 4, one tsnet node each"), th.Label.Render(head)}
	for i, wd := range worlds {
		row := pad(wd.Name, wn) + " "
		if ns > 0 {
			row += pad(wd.Node, ns) + " "
		}
		if i == 0 {
			plain := row + pad(stateWord(wd.State), st) + " " + pad(envsPlain(wd.Envs), ev) + " " + pad(vmCount(wd), vms) + last(wd)
			lines = append(lines, m.selected(plain))
			continue
		}
		lines = append(lines, " "+row+padStyled(m.state(wd.State), st)+" "+padStyled(m.envs(wd.Envs), ev)+" "+pad(vmCount(wd), vms)+last(wd))
		if wd.Reason != "" {
			lines = append(lines, "   "+th.Muted.Render("└ "+cut(wd.Reason, m.w-6)))
		}
	}
	wd := worlds[0]
	c := m.vmColumns(false)
	lines = append(lines, "",
		th.Title.Render(" VMS OF welt-a")+th.Muted.Render("  node a38-welt-a, tag:a38-host · a node ID counts only here"),
		m.vmHead(c))
	for _, v := range wd.VMs {
		lines = append(lines, m.vmRow(c, wd.Name, v, false))
	}
	lines = append(lines, "", th.Muted.Render(" dev is the default; test and prod only if the configuration names them."))
	return frame{
		tabs: append(append([]string{}, baseTabs...), "worlds"), active: 3,
		context: m.worldContext(),
		body:    lines,
		hints:   [][2]string{{"↑/↓", "world"}, {"enter", "VMs"}, {"a", "decide waiting"}, {"e", "edit VM"}, {"1/2/3/4", "view"}, {"?", "help"}, {"q", "quit"}},
	}
}

// overviewTop renders the start of the overview of a38 tui with invented
// figures, so that the variants show the place of the new lines.
func (m *model) overviewTop() []string {
	th := m.th
	return []string{
		" " + th.Label.Render("Range") + " last 7 days, 2026-12-06 to 2026-12-12" + th.Muted.Render("  (t changes it)"),
		" " + th.Label.Render("1PASSWORD") + " " + th.GoodText.Render("beispiel ok (2 of 2 vaults)"),
		" " + th.Label.Render("ENV") + " " + th.Muted.Render("file") + " " + th.Strong.Render("dev") + " mcp,exec 4h none · " + th.Strong.Render("test") + " exec 0s command · " + th.Strong.Render("prod") + " exec 0s command",
	}
}

func (m *model) overviewFigures() []string {
	th := m.th
	row := func(label string, n int, note string) string {
		return " " + th.Strong.Render(pad(label, 13)) + th.Figure.Render(fmt.Sprintf("%5d", n)) + "   " + th.Muted.Render(note)
	}
	return []string{
		row("POPUPS", 23, "3.3 per day, busiest day 2026-12-11 with 7"),
		" " + pad(" approved", 13) + th.GoodText.Render("   19") + "   " + th.Muted.Render("83% (partial 2)"),
		" " + pad(" denied", 13) + th.BadText.Render("    3") + "   " + th.Muted.Render("13% denial share"),
		row("DELIVERIES", 61, "70% under a grant without popup (43), 18 after a popup"),
		row("EXECUTIONS", 12, "0 not clean; deliveries of the exec way 12"),
	}
}

// ---- 1B: a section WORLDS in the overview, VMs in a detail view ---------

func (m *model) screen1B() frame {
	th := m.th
	lines := m.overviewTop()
	lines = append(lines, "", th.Title.Render(" WORLDS")+th.Muted.Render("  enter opens the world"))
	for i, wd := range worlds {
		txt := pad(wd.Name, 8) + " " + padStyled(m.state(wd.State), 11) + " " + padStyled(m.envs(wd.Envs), 24) + " " + pad(vmCount(wd), 30) + " " + th.Muted.Render("last "+lastRequest(wd))
		if i == 0 {
			lines = append(lines, m.selected(pad(wd.Name, 8)+" "+pad("joined", 11)+" "+pad(envsPlain(wd.Envs), 24)+" "+pad(vmCount(wd), 30)+" last "+lastRequest(wd)))
			continue
		}
		lines = append(lines, " "+txt)
		if wd.Reason != "" {
			lines = append(lines, "   "+th.Muted.Render("└ "+cut(wd.Reason, m.w-6)))
		}
	}
	lines = append(lines, "")
	lines = append(lines, m.overviewFigures()...)
	return frame{
		tabs: baseTabs, active: 0,
		context: " " + th.Muted.Render("~/.local/state/a38/audit.db") + " · 214 entries · " + th.GoodText.Render("chain intact") + " · last 7 days",
		body:    lines,
		hints:   [][2]string{{"↑/↓", "world"}, {"enter", "open world"}, {"t", "range"}, {"f", "filter"}, {"1/2/3", "view"}, {"?", "help"}, {"q", "quit"}},
	}
}

func (m *model) screen1BDetail() frame {
	th := m.th
	wd := worlds[0]
	lw := 13
	lines := []string{
		th.Title.Render(" WORLD welt-a"),
		m.field("Node", wd.Node+", "+wd.NodeTags, lw),
		m.field("State", m.state(wd.State)+th.Muted.Render(" since 12-10 09:00"), lw),
		m.field("Environments", m.envs(wd.Envs)+th.Muted.Render("   dev by default; test from the configuration file"), lw),
		m.field("VMs", vmCount(wd), lw),
		"",
	}
	c := m.vmColumns(false)
	lines = append(lines, th.Title.Render(" VMS")+th.Muted.Render("  a node ID counts only in welt-a"), m.vmHead(c))
	for i, v := range wd.VMs {
		lines = append(lines, m.vmRow(c, wd.Name, v, i == 1))
	}
	sel := wd.VMs[1]
	lines = append(lines, "", th.Title.Render(" SELECTED VM vm-beispiel-2"),
		m.field("Address", sel.Addr, lw),
		m.field("First seen", sel.FirstSeen+th.Muted.Render("  admitted by the owner 12-10 09:21"), lw),
		m.field("Projects", sel.Projects, lw),
		m.field("Requests", "17 in 7 days, last "+sel.Last, lw),
	)
	return frame{
		tabs: baseTabs, active: 0, crumbs: []string{"world welt-a"},
		context: m.worldContext(),
		body:    lines,
		hints:   [][2]string{{"↑/↓", "VM"}, {"a", "decide waiting"}, {"e", "edit VM"}, {"esc", "back"}, {"?", "help"}, {"q", "quit"}},
	}
}

// ---- 1C: one flat table of the VMs with a column WORLD and filters -------

func (m *model) screen1C() frame {
	th := m.th
	var strip []string
	for _, wd := range worlds {
		strip = append(strip, th.Strong.Render(wd.Name)+" "+m.state(wd.State)+" "+m.envs(wd.Envs))
	}
	lines := []string{" " + th.Label.Render("WORLDS") + " " + strings.Join(strip, th.Muted.Render(" · "))}
	for _, wd := range worlds {
		if wd.Reason != "" {
			lines = append(lines, "   "+th.Muted.Render("└ "+wd.Name+": "+cut(wd.Reason, m.w-16)))
		}
	}
	c := m.vmColumns(true)
	n := 0
	for _, wd := range worlds {
		n += len(wd.VMs)
	}
	lines = append(lines, "", th.Title.Render(" VMS "+strconv.Itoa(n)+", waiting first, then by world"), m.vmHead(c))
	lines = append(lines, m.vmRow(c, "welt-a", waitingVM, true))
	for _, wd := range worlds {
		for _, v := range wd.VMs {
			if v.State == "waiting" {
				continue
			}
			lines = append(lines, m.vmRow(c, wd.Name, v, false))
		}
	}
	lines = append(lines, "", th.Muted.Render(" A node ID counts only together with its world. Two worlds can show the same VM name."))
	return frame{
		tabs: append(append([]string{}, baseTabs...), "vms"), active: 3,
		context: m.worldContext() + th.Muted.Render(" · ") + th.AccentText.Render("filter: none") + th.Muted.Render("  (f: world= state= tag= project=)"),
		body:    lines,
		hints:   [][2]string{{"↑/↓", "VM"}, {"enter", "detail"}, {"a", "decide"}, {"e", "edit"}, {"f", "filter"}, {"c", "clear filter"}, {"?", "help"}, {"q", "quit"}},
	}
}
