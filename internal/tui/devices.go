package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
)

// DeviceList is the content of the view "devices" (F34). It comes from the
// daemon.
type DeviceList struct {
	// State is the state of the node of the approval: joined, starting,
	// not_joined or error.
	State string
	// Reason is the finding in one sentence. It is empty for a joined node.
	Reason string
	// Address is the address of the node with its port.
	Address string
	// Devices lists the confirmed devices.
	Devices []Device
}

// Device is a device of the human that approves requests.
type Device struct {
	Name, NodeID string
	// Fingerprint covers both public keys of the device.
	Fingerprint string
	// ConfirmedWith is touch_id, or none for a test with the fake backend.
	ConfirmedWith string
}

// DeviceRemoval is the answer of the daemon to a removal.
type DeviceRemoval struct {
	// EndedGrants is the number of grants that the device approved.
	EndedGrants int
	// Finding is set if the configuration still names the device.
	Finding string
}

// deviceRemove is the action of the dialog that removes a device.
const deviceRemove = "remove_device"

// Messages of the devices.
type (
	devicesMsg struct {
		list DeviceList
		err  error
	}
	deviceRemovedMsg struct {
		name    string
		removal DeviceRemoval
		err     error
	}
)

// devices asks for the devices. It returns nil without the source.
func (m *Model) devices() tea.Cmd {
	if m.opts.Source.Devices == nil {
		return nil
	}
	return func() tea.Msg {
		l, err := m.opts.Source.Devices(context.Background())
		return devicesMsg{l, err}
	}
}

// groups returns a fingerprint in groups of four digits, as the approval app
// and the device show it.
func groups(fingerprint string) string {
	var out []string
	for f := fingerprint; f != ""; {
		n := min(4, len(f))
		out, f = append(out, f[:n]), f[n:]
	}
	return strings.Join(out, " ")
}

// lastDecision returns the entry of the last decision of the device in the
// audit log, or nil. A request can have an approval and a denial for a part
// of it: then the approval counts.
func (m *Model) lastDecision(fingerprint string) *audit.Entry {
	var last *audit.Entry
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := &m.entries[i]
		d := e.Device
		if d == nil || d.DecidedVia != audit.DecidedDevice || d.KeyFingerprint != fingerprint ||
			(e.Type != audit.EventDecision && e.Type != audit.EventDenial) {
			continue
		}
		if last != nil && e.Result.RequestID != last.Result.RequestID {
			break
		}
		if last = e; e.Type == audit.EventDecision {
			break
		}
	}
	return last
}

// decisionWord names the result of a decision.
func decisionWord(e *audit.Entry) string {
	if e.Type == audit.EventDecision {
		return "approved"
	}
	return "denied"
}

// deviceLines renders the view: the node and the devices above, the details of
// the selected device below.
func (m *Model) deviceLines(w, h int) []string {
	switch {
	case !m.devicesLoaded:
		return []string{"", m.th.Muted.Render(" Asking the daemon …")}
	case m.devicesErr != nil:
		return []string{"", m.th.BadText.Render(" The daemon does not answer."), " " + cut(m.devicesErr.Error(), w-2), "",
			m.th.Muted.Render(" Start the daemon, then press r.")}
	}
	list := m.deviceList
	lines := []string{" " + m.th.Label.Render("NODE ") + m.stateCell(list.State, 10) + " " + cut(dash(list.Address), 40)}
	if list.Reason != "" {
		lines = append(lines, " "+m.th.BadText.Render(cut(list.Reason, w-2)))
	}
	// The finding of a removal stays until the next removal: a restart of the
	// daemon would bring the device back.
	if m.deviceFinding != "" {
		for _, l := range wrap(m.deviceFinding, w-2, 4) {
			lines = append(lines, " "+m.th.BadText.Render(l))
		}
	}
	lines = append(lines, "", m.title(" DEVICES", len(list.Devices) == 0))
	if len(list.Devices) == 0 {
		return append(lines, m.th.Muted.Render(" No device. Enrol one with: a38 device enrol"))
	}
	lines = append(lines, m.th.Label.Render(" "+pad("NAME", 17)+" "+pad("FINGERPRINT", 39)+" "+pad("LAST DECISION", 20)))
	const details = 6 // the rows below the list
	visible := max(h-len(lines)-details, 1)
	top := clampInt(m.deviceCursor-visible+1, 0, max(len(list.Devices)-visible, 0))
	for i := top; i < min(top+visible, len(list.Devices)); i++ {
		d := list.Devices[i]
		decided := "none"
		if e := m.lastDecision(d.Fingerprint); e != nil {
			decided = e.Time.In(m.opts.Location).Format("01-02 15:04") + " " + decisionWord(e)
		}
		row := pad(d.Name, 17) + " " + pad(groups(d.Fingerprint), 39) + " " + pad(decided, 20)
		if i == m.deviceCursor {
			lines = append(lines, m.selected(row, w))
			continue
		}
		lines = append(lines, " "+row)
	}
	d := list.Devices[clampInt(m.deviceCursor, 0, len(list.Devices)-1)]
	field := func(label, value string) string {
		return " " + m.th.Label.Render(pad(label, 14)) + " " + cut(value, max(w-17, 10))
	}
	confirmed := "Touch ID on the Mac"
	switch {
	case d.ConfirmedWith != "touch_id":
		confirmed = "nothing: valid only with the fake backend"
	case !auditstats.DeviceConfirmed(m.entries, d.Fingerprint, d.ConfirmedWith):
		// The text of the configuration alone proves nothing (RI24).
		confirmed = "NOT PROVEN: no confirmation in this audit log"
	}
	last := "none in this audit log"
	if e := m.lastDecision(d.Fingerprint); e != nil {
		last = fmt.Sprintf("%s  %s  project %s", e.Time.In(m.opts.Location).Format("2006-01-02 15:04:05"), decisionWord(e), dash(e.Verified.Project))
	}
	return append(lines, "", m.title(" "+cut(d.Name, 40), false), field("Node ID", dash(d.NodeID)), field("Confirmed with", confirmed), field("Last decision", last))
}

// openDeviceForm opens the removal of the device at the cursor. The dialog
// keeps its own copy, so that a reload does not change what the human removes.
func (m *Model) openDeviceForm() {
	if len(m.deviceList.Devices) == 0 || m.opts.Source.RemoveDevice == nil {
		return
	}
	d := m.deviceList.Devices[clampInt(m.deviceCursor, 0, len(m.deviceList.Devices)-1)]
	m.form = &vmForm{action: deviceRemove, oldName: d.Name, nodeID: d.NodeID, fingerprint: d.Fingerprint}
}

// removeDevice gives the confirmed removal to the source.
func (m *Model) removeDevice(name string) tea.Cmd {
	return func() tea.Msg {
		r, err := m.opts.Source.RemoveDevice(context.Background(), name)
		return deviceRemovedMsg{name, r, err}
	}
}

// deviceRemoved handles the answer of the daemon. After an error the dialog
// stays open.
func (m *Model) deviceRemoved(msg deviceRemovedMsg) tea.Cmd {
	if msg.err != nil {
		if m.form != nil {
			m.form.busy, m.form.err = false, msg.err.Error()
		}
		return nil
	}
	m.form = nil
	m.message, m.msgErr = fmt.Sprintf("%s is removed. Ended grants: %d.", auditstats.Clean(msg.name), msg.removal.EndedGrants), false
	m.deviceFinding = auditstats.Clean(msg.removal.Finding)
	return m.devices()
}
