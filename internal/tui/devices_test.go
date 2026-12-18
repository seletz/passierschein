package tui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/clock"
)

const (
	fingerprintA = "3f7a91c25d0e48b6a1f4c7029be8d513"
	fingerprintB = "00112233445566778899aabbccddeeff"
)

// decisions returns entries of the device A: a denial, then a request with an
// approval and a denial for a part of it, then an approval on the Mac.
func decisions() []audit.Entry {
	entry := func(seq uint64, kind audit.EventType, request string, d audit.Device) audit.Entry {
		e := execEntries()[0]
		e.Seq, e.Type, e.Result, e.Device, e.Time = seq, kind, audit.Result{RequestID: request}, &d, now.Add(time.Duration(seq)*time.Minute-time.Hour)
		e.Verified.Project = "beispielprojekt"
		return e
	}
	a := audit.Device{DecidedVia: audit.DecidedDevice, Name: "geraet-beispiel", KeyFingerprint: fingerprintA, Binding: "{}", Signature: []byte{1}}
	return []audit.Entry{
		entry(1, audit.EventDenial, "r1", a), entry(2, audit.EventDecision, "r2", a), entry(3, audit.EventDenial, "r2", a),
		confirmedEntry(4),
		entry(5, audit.EventDecision, "r3", audit.Device{DecidedVia: audit.DecidedMac}),
	}
}

// confirmedEntry is the confirmation of the device A.
func confirmedEntry(seq uint64) audit.Entry {
	e := execEntries()[0]
	e.Seq, e.Type, e.Time = seq, audit.EventDeviceConfirmed, now.Add(time.Duration(seq)*time.Minute-time.Hour)
	e.Result, e.Device = audit.Result{Detail: "confirmed with touch_id"}, &audit.Device{Name: "geraet-beispiel", KeyFingerprint: fingerprintA}
	return e
}

type devicesModel struct {
	*Model
	list    DeviceList
	removed []string
	answer  DeviceRemoval
	err     error
}

func newDevicesModel(t *testing.T, w, h int, worlds bool) *devicesModel {
	t.Helper()
	dm := &devicesModel{answer: DeviceRemoval{EndedGrants: 2}, list: DeviceList{State: "joined", Address: "100.64.0.2:8439", Devices: []Device{
		{Name: "geraet-beispiel", NodeID: "nBeispiel1CNTRL", Fingerprint: fingerprintA, ConfirmedWith: "touch_id"},
		{Name: "tablet-beispiel", NodeID: "nBeispiel2CNTRL", Fingerprint: fingerprintB, ConfirmedWith: "none"},
	}}}
	src := Source{Name: "audit.db",
		Devices: func(context.Context) (DeviceList, error) { return dm.list, nil },
		RemoveDevice: func(_ context.Context, name string) (DeviceRemoval, error) {
			dm.removed = append(dm.removed, name)
			return dm.answer, dm.err
		}}
	if worlds {
		src.Worlds = func(context.Context) ([]World, error) { return testWorlds(), nil }
	}
	dm.Model = New(Options{Source: src, Clock: clock.NewFake(now), Location: time.UTC, Range: auditstats.Range30Days})
	entries := decisions()
	dm.Update(loadedMsg{entries: entries})
	dm.Update(verifiedMsg{v: intact(entries)})
	dm.Update(dm.devices()())
	dm.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return dm
}

func (dm *devicesModel) typed(keys ...string) {
	for _, k := range keys {
		_, cmd := dm.Update(keyMsg(k))
		if cmd == nil {
			continue
		}
		if msg, ok := cmd().(deviceRemovedMsg); ok {
			if _, cmd = dm.Update(msg); cmd != nil {
				dm.Update(cmd())
			}
		}
	}
}

func (dm *devicesModel) want(t *testing.T, texts ...string) {
	t.Helper()
	s := screen(dm.Model)
	for _, w := range texts {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in\n%s", w, s)
		}
	}
}

// F34, UC24: the tab shows each device with its name, its fingerprint and its
// last decision. Its number depends on the tab of the worlds.
func TestDevicesTab(t *testing.T) {
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		dm := newDevicesModel(t, size[0], size[1], false)
		dm.want(t, "4 devices")
		dm.typed("4")
		dm.want(t, "[4 devices]", "joined", "100.64.0.2:8439", "geraet-beispiel", "3f7a 91c2 5d0e 48b6 a1f4 c702 9be8 d513", "approved",
			"tablet-beispiel", "0011 2233 4455 6677 8899 aabb ccdd eeff", "none", "nBeispiel1CNTRL", "Touch ID on the Mac", "project beispielprojekt", "1/2/3/4 view")
		checkSize(t, screen(dm.Model), size[0], size[1])
		for line := range strings.Lines(screen(dm.Model)) {
			if strings.TrimSpace(line) == "-" {
				t.Error("a dash stands for a finding that is not there")
			}
		}
		dm.typed("down")
		dm.want(t, "nBeispiel2CNTRL", "valid only with the fake backend", "none in this audit log")
		dm.typed("?")
		dm.want(t, "keys: devices", "remove the device")
		checkSize(t, screen(dm.Model), size[0], size[1])
	}
	dm := newDevicesModel(t, 120, 36, true)
	dm.typed("5")
	dm.want(t, "4 worlds", "[5 devices]", "1/2/3/4/5 view")
	dm.typed("tab")
	dm.want(t, "[1 overview]")
	dm.typed("shift+tab")
	dm.want(t, "[5 devices]")
	dm.typed("shift+tab")
	dm.want(t, "[4 worlds")
}

// RI24: the configuration says "touch_id", but the audit log holds no
// confirmation. The tab does not claim Touch ID.
func TestDeviceWithoutConfirmation(t *testing.T) {
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		dm := newDevicesModel(t, size[0], size[1], false)
		dm.Update(loadedMsg{entries: decisions()[:3]})
		dm.typed("4")
		dm.want(t, "NOT PROVEN", "no confirmation in this audit log")
		if strings.Contains(screen(dm.Model), "Touch ID on the Mac") {
			t.Error("the tab claims Touch ID")
		}
		checkSize(t, screen(dm.Model), size[0], size[1])
	}
}

// F34: the last decision is that of the device, not one on the Mac, and an
// approval counts more than the denial of a part of the same request.
func TestLastDecision(t *testing.T) {
	m := newDevicesModel(t, 100, 30, false).Model
	if e := m.lastDecision(fingerprintA); e == nil || e.Seq != 2 {
		t.Errorf("last decision = %+v, want entry 2", e)
	}
	if e := m.lastDecision(fingerprintB); e != nil {
		t.Errorf("last decision of a device without one = %+v", e)
	}
	later := decisions()[0]
	later.Seq, later.Result.RequestID = 6, "r4"
	m.entries = append(m.entries, later)
	if e := m.lastDecision(fingerprintA); e == nil || e.Seq != 6 {
		t.Errorf("last decision = %+v, want the later denial of another request", e)
	}
	mac := *later.Device
	mac.DecidedVia = audit.DecidedMac
	m.entries[len(m.entries)-1].Device = &mac
	if e := m.lastDecision(fingerprintA); e == nil || e.Seq != 2 {
		t.Errorf("last decision = %+v, want none from the Mac", e)
	}
	m.entries = m.entries[:1]
	if e := m.lastDecision(fingerprintA); e == nil || decisionWord(e) != "denied" {
		t.Errorf("last decision = %+v, want the denial", e)
	}
}

// D131: without the approval on a device, the view has no tab for it.
func TestNoDevicesTab(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("5")
	wm.want(t, "[1 overview]")
	if s := screen(wm.Model); strings.Contains(s, "devices") {
		t.Errorf("screen:\n%s", s)
	}
}

// UC24, D120: the removal names its effect and needs the name of the device. No
// single key removes a device.
func TestRemoveDevice(t *testing.T) {
	dm := newDevicesModel(t, 80, 24, false)
	dm.typed("4", "enter")
	dm.want(t, "REMOVE geraet-beispiel", "3f7a 91c2", "nBeispiel1CNTRL", "at once", "ends each grant", "admin console", "ctrl+s locked", "› device")
	checkSize(t, screen(dm.Model), 80, 24)
	dm.typed("enter", "ctrl+s", "ctrl+d")
	dm.typed(letters("geraet-beispie")...)
	dm.typed("enter", "ctrl+s")
	if len(dm.removed) != 0 {
		t.Fatalf("a removal without the whole name: %v", dm.removed)
	}
	dm.err = errors.New("the daemon refuses")
	dm.typed("l", "ctrl+s")
	dm.want(t, "the daemon refuses")
	if dm.form == nil {
		t.Fatal("the dialog closed after an error")
	}
	dm.err, dm.list.Devices = nil, dm.list.Devices[1:]
	dm.typed("ctrl+s")
	if !reflect.DeepEqual(dm.removed, []string{"geraet-beispiel", "geraet-beispiel"}) || dm.form != nil {
		t.Errorf("removed = %v, form = %+v", dm.removed, dm.form)
	}
	dm.want(t, "geraet-beispiel is removed. Ended grants: 2.")
	if len(dm.deviceList.Devices) != 1 {
		t.Error("the view did not ask the daemon again")
	}
	dm.typed("enter", "q", "esc")
	if dm.form != nil || len(dm.removed) != 2 {
		t.Errorf("esc: form = %+v, removed = %v", dm.form, dm.removed)
	}
	dm.answer.Finding = "The running daemon does not accept the device any more, but the configuration still names the device."
	dm.typed("enter")
	dm.typed(letters("tablet-beispiel")...)
	dm.typed("ctrl+s")
	dm.want(t, "still names the device.")
	dm.typed("1", "4")
	dm.want(t, "still names the device.")
	checkSize(t, screen(dm.Model), 80, 24)
}

// F34: the tab names a node that does not run, an empty list and a daemon that
// does not answer.
func TestDevicesStates(t *testing.T) {
	dm := newDevicesModel(t, 100, 30, false)
	dm.typed("4")
	dm.Update(devicesMsg{list: DeviceList{State: "not_joined", Reason: "The node has no state."}})
	dm.want(t, "NOT JOINED", "The node has no state.", "a38 device enrol")
	dm.typed("enter")
	if dm.form != nil {
		t.Error("a dialog without a device")
	}
	dm.Update(devicesMsg{err: errors.New("no daemon\x1b[31m")})
	dm.want(t, "daemon does not answer")
	if s := screen(dm.Model); strings.Contains(s, "\x1b[31m") {
		t.Error("the view shows a control character")
	}
}
