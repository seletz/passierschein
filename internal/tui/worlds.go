package tui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/seletz/passierschein/internal/auditstats"
)

// World is a world in the view "worlds" (F29). The state and the VMs come
// from the daemon, the environments from the configuration file.
type World struct {
	// Name is the name of the world.
	Name string
	// State is joined, starting, not_joined or error.
	State string
	// Reason is the finding in one sentence. It is empty for a joined node.
	Reason string
	// Address is the address of the node of the daemon in the tailnet.
	Address string
	// Environments lists the environments that the world reaches (D88).
	Environments []string
	// Projects lists the projects that a VM of the world can have (D92).
	Projects []string
	// Waiting lists the VMs that wait for the admission.
	Waiting []WaitingVM
	// Admitted lists the admitted VMs.
	Admitted []AdmittedVM
	// Rejected lists the VMs that the human discarded (D139).
	Rejected []RejectedVM
}

// WaitingVM is a VM that the human did not admit yet (D87).
type WaitingVM struct {
	// NodeID and Tags come from WhoIs.
	NodeID string
	Tags   []string
	// ClaimedName is the name that the node gives itself. It is no fact.
	ClaimedName string
	// FirstSeen is the time of the first attempt.
	FirstSeen time.Time
}

// RejectedVM is a VM whose attempt the human discarded.
type RejectedVM struct {
	// NodeID, Tags and ClaimedName are those of the [WaitingVM].
	NodeID      string
	Tags        []string
	ClaimedName string
	// Until is the end of the rejection.
	Until time.Time
}

// AdmittedVM is the assignment of a VM in the configuration.
type AdmittedVM struct {
	NodeID, Name, Project string
}

// The actions of a [VMChange].
const (
	// VMAdmit admits a waiting VM.
	VMAdmit = "admit"
	// VMUpdate changes the name and the project of an admitted VM.
	VMUpdate = "update"
	// VMRemove removes an admitted VM.
	VMRemove = "remove"
	// VMDiscard discards the attempt of a waiting VM.
	VMDiscard = "discard"
)

// VMChange is a change that the human confirmed. The daemon writes it into
// the configuration (D91).
type VMChange struct {
	Action, World, NodeID, Name, Project string
}

// Messages of the worlds.
type (
	worldsMsg struct {
		worlds []World
		err    error
	}
	vmChangedMsg struct {
		change VMChange
		name   string // the name of the VM for the message
		ended  int
		err    error
	}
)

// worlds asks for the worlds. It returns nil without the source.
func (m *Model) worlds() tea.Cmd {
	if m.opts.Source.Worlds == nil {
		return nil
	}
	return func() tea.Msg {
		w, err := m.opts.Source.Worlds(context.Background())
		return worldsMsg{w, err}
	}
}

// vmRow is one line of the VMs of a world: a waiting, an admitted or a
// rejected VM.
type vmRow struct {
	waiting  *WaitingVM
	admitted *AdmittedVM
	rejected *RejectedVM
}

// selectedWorld returns the world at the cursor, or nil.
func (m *Model) selectedWorld() *World {
	if len(m.worldList) == 0 {
		return nil
	}
	return &m.worldList[clampInt(m.worldCursor, 0, len(m.worldList)-1)]
}

// vmRows returns the VMs of the world at the cursor, the waiting ones first
// and the rejected ones last.
func (m *Model) vmRows() []vmRow {
	w := m.selectedWorld()
	if w == nil {
		return nil
	}
	var out []vmRow
	for i := range w.Waiting {
		out = append(out, vmRow{waiting: &w.Waiting[i]})
	}
	for i := range w.Admitted {
		out = append(out, vmRow{admitted: &w.Admitted[i]})
	}
	for i := range w.Rejected {
		out = append(out, vmRow{rejected: &w.Rejected[i]})
	}
	return out
}

// waitingVMs returns the number of the waiting VMs of all worlds.
func (m *Model) waitingVMs() int {
	n := 0
	for _, w := range m.worldList {
		n += len(w.Waiting)
	}
	return n
}

// stateCell returns the word of a state and its style. The colour is only
// an aid; the word differs.
func (m *Model) stateCell(state string, width int) string {
	switch state {
	case "joined", "admitted":
		return m.th.GoodText.Render(pad(state, width))
	case "waiting":
		return m.th.CautionText.Render(pad("WAITING", width))
	case "starting":
		return m.th.CautionText.Render(pad(state, width))
	case "not_joined":
		return m.th.BadText.Render(pad("NOT JOINED", width))
	case "rejected":
		return m.th.Muted.Render(pad("REJECTED", width))
	}
	return m.th.BadText.Render(pad(strings.ToUpper(state), width))
}

// environmentsText names the environments of a world. A grant for test and
// prod counts only for one command (D88).
func environmentsText(envs []string) string {
	out := make([]string, len(envs))
	for i, e := range envs {
		out[i] = e
		if e != "dev" {
			out[i] += " (cmd)"
		}
	}
	return dash(strings.Join(out, ", "))
}

// worldLines renders the view: the worlds above, the VMs of the selected
// world below.
func (m *Model) worldLines(w, h int) []string {
	switch {
	case !m.worldsLoaded:
		return []string{"", m.th.Muted.Render(" Asking the daemon …")}
	case m.worldsErr != nil:
		return []string{"", m.th.BadText.Render(" The daemon does not answer."), " " + cut(m.worldsErr.Error(), w-2), "",
			m.th.Muted.Render(" Start the daemon, then press r.")}
	}
	lines := []string{m.title(" WORLDS", false),
		m.th.Label.Render(" " + pad("WORLD", 20) + " " + pad("NODE", 10) + " " + pad("ADDRESS", 15) + " " + pad("ENVIRONMENTS", 28))}
	for i, world := range m.worldList {
		tail := " " + pad(dash(world.Address), 15) + " " + pad(environmentsText(world.Environments), 28)
		if i == m.worldCursor {
			state := strings.ToUpper(strings.ReplaceAll(world.State, "_", " "))
			if world.State == "joined" || world.State == "starting" {
				state = world.State
			}
			lines = append(lines, m.selected(pad(world.Name, 20)+" "+pad(state, 10)+tail, w))
			continue
		}
		lines = append(lines, " "+pad(world.Name, 20)+" "+m.stateCell(world.State, 10)+tail)
	}
	world := m.selectedWorld()
	if world == nil {
		return append(lines, m.th.Muted.Render(" The daemon has no world."))
	}
	lines = append(lines, "")
	if world.Reason != "" {
		lines = append(lines, " "+m.th.BadText.Render(cut(world.Reason, w-2)), "")
	}
	rows := m.vmRows()
	lines = append(lines, m.title(" VMS of "+cut(world.Name, 40), len(rows) == 0))
	if len(rows) == 0 {
		return append(lines, m.th.Muted.Render(" The world has no VM. A new VM is here after its first attempt."))
	}
	lines = append(lines, m.th.Label.Render(" "+pad("STATE", 9)+" "+pad("NODE ID", 20)+" "+pad("NAME", 26)+" "+pad("PROJECT", 18)))
	visible := max(h-len(lines), 1)
	top := clampInt(m.vmCursor-visible+1, 0, max(len(rows)-visible, 0))
	for i := top; i < min(top+visible, len(rows)); i++ {
		state, id, name, project := "admitted", "", "", "-"
		switch row := rows[i]; {
		case row.waiting != nil:
			state, id, name = "waiting", row.waiting.NodeID, cut(dash(row.waiting.ClaimedName), 16)+" (claimed)"
		case row.rejected != nil:
			state, id, name = "rejected", row.rejected.NodeID, cut(dash(row.rejected.ClaimedName), 16)+" (claimed)"
		default:
			id, name, project = row.admitted.NodeID, row.admitted.Name, row.admitted.Project
		}
		tail := " " + pad(dash(id), 20) + " " + pad(dash(name), 26) + " " + pad(dash(project), 18)
		if i == m.vmCursor {
			if state != "admitted" {
				state = strings.ToUpper(state)
			}
			lines = append(lines, m.selected(pad(state, 9)+tail, w))
			continue
		}
		lines = append(lines, " "+m.stateCell(state, 9)+tail)
	}
	return lines
}

// vmForm is the dialog of a waiting or rejected VM or the form of an
// admitted VM. It
// takes each key until it closes. It keeps its own copy of the facts, so
// that a reload does not change what the human confirms.
type vmForm struct {
	action           string
	world            string
	nodeID           string
	claimed          string
	tags             []string
	firstSeen        time.Time
	until            time.Time // the end of a rejection, or zero
	oldName, oldProj string
	projects         []string

	name    string
	project int    // index in projects, or -1
	typed   string // the name that confirms a removal
	// fingerprint names the device of a removal.
	fingerprint string
	busy        bool
	err         string
}

// openForm opens the dialog or the form for the VM at the cursor. The
// dialog has no project at the start: the human selects it.
func (m *Model) openForm() {
	rows := m.vmRows()
	if len(rows) == 0 || m.opts.Source.ChangeVM == nil {
		return
	}
	w, row := m.selectedWorld(), rows[clampInt(m.vmCursor, 0, len(rows)-1)]
	f := &vmForm{world: w.Name, projects: slices.Clone(w.Projects), project: -1}
	switch {
	case row.waiting != nil:
		v := row.waiting
		f.action, f.nodeID, f.claimed, f.tags, f.firstSeen = VMAdmit, v.NodeID, v.ClaimedName, slices.Clone(v.Tags), v.FirstSeen
	case row.rejected != nil:
		v := row.rejected
		f.action, f.nodeID, f.claimed, f.tags, f.until = VMAdmit, v.NodeID, v.ClaimedName, slices.Clone(v.Tags), v.Until
	default:
		v := row.admitted
		f.action, f.nodeID, f.oldName, f.oldProj, f.name = VMUpdate, v.NodeID, v.Name, v.Project, v.Name
		f.project = slices.Index(f.projects, v.Project)
	}
	m.form = f
}

// projectName returns the selected project, or the empty text.
func (f *vmForm) projectName() string {
	if f.project < 0 || f.project >= len(f.projects) {
		return ""
	}
	return f.projects[f.project]
}

// removes reports whether the dialog removes a VM or a device.
func (f *vmForm) removes() bool { return f.action == VMRemove || f.action == deviceRemove }

// kind names the subject of the dialog for the tab.
func (f *vmForm) kind() string {
	if f.action == deviceRemove {
		return "device"
	}
	return "VM"
}

// canDiscard reports whether the dialog offers the discard: only for a VM
// that waits.
func (f *vmForm) canDiscard() bool { return f.action == VMAdmit && f.until.IsZero() }

// assigns reports whether the human gives the VM a name and a project.
func (f *vmForm) assigns() bool { return f.action == VMAdmit || f.action == VMUpdate }

// ready reports whether ctrl+s has an effect.
func (f *vmForm) ready() bool {
	switch f.action {
	case VMRemove, deviceRemove:
		return f.typed == f.oldName
	case VMDiscard:
		return true
	case VMUpdate:
		return f.name != "" && f.projectName() != "" && (f.name != f.oldName || f.projectName() != f.oldProj)
	}
	return f.name != "" && f.projectName() != ""
}

// formKey handles a key in the dialog. No single key confirms a change: the
// human types a name first, or opens the discard and confirms it. The enter
// key has no effect.
func (m *Model) formKey(k tea.KeyPressMsg) tea.Cmd {
	f := m.form
	if f.busy {
		return nil
	}
	text := &f.name
	if f.removes() {
		text = &f.typed
	}
	switch {
	case key.Matches(k, m.keys.Cancel):
		m.form = nil
	case key.Matches(k, m.keys.Save):
		if f.ready() {
			return m.changeVM()
		}
	case key.Matches(k, m.keys.Remove):
		switch {
		case f.action == VMUpdate:
			f.action, f.err = VMRemove, ""
		case f.canDiscard():
			f.action, f.err = VMDiscard, ""
		}
	case f.action == VMDiscard:
		// The discard has no text and no selection.
	case f.assigns() && slices.Contains([]string{"down", "tab"}, k.String()):
		f.project = min(f.project+1, len(f.projects)-1)
	case f.assigns() && slices.Contains([]string{"up", "shift+tab"}, k.String()):
		f.project = max(f.project-1, min(0, len(f.projects)-1))
	case k.String() == "backspace":
		if r := []rune(*text); len(r) > 0 {
			*text = string(r[:len(r)-1])
		}
	case k.String() == "ctrl+u":
		*text = ""
	case k.Text != "" && len([]rune(*text)) < 64:
		*text += auditstats.Clean(k.Text)
	}
	return nil
}

// changeVM gives the confirmed change to the source.
func (m *Model) changeVM() tea.Cmd {
	f := m.form
	f.busy, f.err = true, ""
	if f.action == deviceRemove {
		return m.removeDevice(f.oldName)
	}
	c := VMChange{Action: f.action, World: f.world, NodeID: f.nodeID}
	name := f.oldName
	if f.action == VMDiscard {
		name = f.nodeID
	}
	if f.assigns() {
		c.Name, c.Project, name = f.name, f.projectName(), f.name
	}
	return func() tea.Msg {
		ended, err := m.opts.Source.ChangeVM(context.Background(), c)
		return vmChangedMsg{change: c, name: name, ended: ended, err: err}
	}
}

// vmChanged handles the answer of the daemon. After an error the dialog
// stays with the text of the human.
func (m *Model) vmChanged(msg vmChangedMsg) tea.Cmd {
	if msg.err != nil {
		if m.form != nil {
			m.form.busy, m.form.err = false, msg.err.Error()
		}
		return nil
	}
	m.form = nil
	what := map[string]string{VMAdmit: "admitted in", VMUpdate: "changed in", VMRemove: "removed from", VMDiscard: "rejected in"}[msg.change.Action]
	m.message = fmt.Sprintf("%s is %s %s.", msg.name, what, msg.change.World)
	if msg.change.Action == VMUpdate || msg.change.Action == VMRemove {
		m.message += " Ended sessions: " + strconv.Itoa(msg.ended) + "."
	}
	return m.worlds()
}

// formProjects is the number of projects that the dialog shows at a time.
const formProjects = 4

// formLines renders the dialog. The verified facts stand apart from the
// name that the node claims (D4, D87).
func (m *Model) formLines(w int) []string {
	f := m.form
	vw := max(w-17, 10)
	field := func(label, value string) string {
		return "  " + m.th.Label.Render(pad(label, 13)) + " " + cut(value, vw)
	}
	entry := func(label, value string) string {
		return "  " + m.th.Label.Render(pad(label, 13)) + " " + cut(value, vw-1) + "█"
	}
	head := func(text string) string { return m.th.Title.Render(ansi.Truncate(" "+text, w, "…")) }
	attempt := func() string {
		const layout = "2006-01-02 15:04:05"
		if !f.until.IsZero() {
			return "  " + m.th.CautionText.Render("Rejected until "+f.until.In(m.opts.Location).Format(layout))
		}
		return field("First attempt", f.firstSeen.In(m.opts.Location).Format(layout))
	}
	var lines []string
	switch f.action {
	case VMDiscard:
		lines = append(lines, head("REJECT A VM"), "", field("World", f.world), field("Node ID", f.nodeID), field("Tags", dash(strings.Join(f.tags, ", "))),
			attempt(), field("Claimed name", dash(f.claimed)), "",
			cut(" The VM does not wait again for 24 hours. It stays in the list as rejected,", w),
			cut(" and you can still admit it. A restart of the daemon forgets the rejection.", w))
	case VMAdmit:
		lines = append(lines, head("ADMIT A VM"), "", head("VERIFIED BY THE DAEMON"), field("World", f.world),
			field("Node ID", f.nodeID+"  (counts only in "+f.world+")"), field("Tags", dash(strings.Join(f.tags, ", "))),
			attempt(),
			head("CLAIMED BY THE NODE, NOT VERIFIED"), field("Name", dash(f.claimed)), "",
			m.th.Muted.Render(cut(" Compare the node ID with the admin console of the tailnet.", w)))
	case VMUpdate:
		lines = append(lines, head("VM "+auditstats.Clean(f.oldName)), "", field("World", f.world), field("Node ID", f.nodeID), "")
	case VMRemove:
		lines = append(lines, head("REMOVE "+auditstats.Clean(f.oldName)), "", field("World", f.world), field("Node ID", f.nodeID), field("Project", f.oldProj), "",
			cut(" The removal ends the sessions and the grants of the VM at once.", w),
			cut(" Remove the node also in the admin console of the tailnet.", w), "",
			cut(" Type the name of the VM to remove it.", w), entry("Name", f.typed))
	case deviceRemove:
		lines = append(lines, head("REMOVE "+auditstats.Clean(f.oldName)), "", field("Fingerprint", groups(f.fingerprint)), field("Node ID", f.nodeID), "",
			cut(" The removal works at once. It ends each grant that the device approved.", w),
			cut(" Grants from the Mac stay. A delivered value stays with the agent.", w),
			cut(" Remove the node also in the admin console of the tailnet.", w), "",
			cut(" Type the name of the device to remove it.", w), entry("Name", f.typed))
	}
	if f.assigns() {
		lines = append(lines, entry("Name in a38", f.name))
		top := clampInt(f.project-formProjects+1, 0, max(len(f.projects)-formProjects, 0))
		for i := top; i < min(top+formProjects, len(f.projects)); i++ {
			label, mark := "", "( ) "
			if i == top {
				label = "Project"
			}
			if i == f.project {
				mark = "(•) "
			}
			lines = append(lines, field(label, mark+f.projects[i]))
		}
		if n := len(f.projects) - formProjects; n > 0 {
			lines = append(lines, m.th.Muted.Render(fmt.Sprintf("                %d of %d projects shown", formProjects, len(f.projects))))
		}
		if len(f.projects) == 0 {
			lines = append(lines, field("Project", "none: the world lists no project in the configuration"))
		}
	}
	if f.action == VMUpdate {
		lines = append(lines, "", head("CHANGES"))
		if f.ready() {
			if f.name != f.oldName {
				lines = append(lines, cut("  name: "+f.oldName+" → "+f.name, w))
			}
			if f.projectName() != f.oldProj {
				lines = append(lines, cut("  project: "+f.oldProj+" → "+f.projectName(), w))
			}
			lines = append(lines, cut("  The change ends the sessions and the grants of the VM.", w))
		} else {
			lines = append(lines, "  none")
		}
	}
	lines = append(lines, "")
	switch {
	case f.busy && f.action == VMDiscard:
		lines = append(lines, m.th.Muted.Render(" Asking the daemon …"))
	case f.busy:
		lines = append(lines, m.th.Muted.Render(" The daemon writes the configuration …"))
	case f.err != "":
		lines = append(lines, " "+m.th.BadText.Render(cut(f.err, w-2)))
	case f.ready():
		verb := map[string]string{VMAdmit: "admit", VMUpdate: "save", VMRemove: "remove", deviceRemove: "remove", VMDiscard: "reject"}[f.action]
		lines = append(lines, " "+m.th.Strong.Render("ctrl+s "+verb)+m.th.Muted.Render("   esc cancel"))
	default:
		need := map[string]string{VMAdmit: "type a name and select a project", VMUpdate: "no change", VMRemove: "type the name", deviceRemove: "type the name"}[f.action]
		lines = append(lines, " "+m.th.Muted.Render("ctrl+s locked: "+need+"   esc cancel"))
	}
	return lines
}
