package tui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/clock"
)

// testWorlds returns two worlds. Only welt-a has VMs.
func testWorlds() []World {
	return []World{
		{Name: "welt-a", State: "joined", Address: "100.64.0.1", Environments: []string{"dev", "test"}, Projects: []string{"beispielprojekt", "anderesprojekt"},
			Waiting:  []WaitingVM{{NodeID: "nBeispiel2CNTRL", ClaimedName: "vm-neu\x1b[31m.beispiel.ts.net", Tags: []string{"tag:agent"}, FirstSeen: now.Add(-time.Minute)}},
			Admitted: []AdmittedVM{{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel", Project: "beispielprojekt"}},
			Rejected: []RejectedVM{{NodeID: "nBeispiel3CNTRL", ClaimedName: "vm-fremd\x1b[31m", Tags: []string{"tag:agent"}, Until: now.Add(5 * time.Hour)}}},
		{Name: "welt-b", State: "not_joined", Reason: "The world has no state.", Environments: []string{"dev", "prod"}},
	}
}

// worldsModel is a view with the worlds and a record of the changes.
type worldsModel struct {
	*Model
	changes []VMChange
	err     error
}

func newWorldsModel(t *testing.T, w, h int) *worldsModel {
	t.Helper()
	wm := &worldsModel{}
	wm.Model = New(Options{
		Source: Source{Name: "audit.db",
			Worlds:   func(context.Context) ([]World, error) { return testWorlds(), nil },
			ChangeVM: func(_ context.Context, c VMChange) (int, error) { wm.changes = append(wm.changes, c); return 1, wm.err }},
		Clock: clock.NewFake(now), Location: time.UTC, Range: auditstats.Range30Days,
	})
	entries := demo(t)
	wm.Update(loadedMsg{entries: entries})
	wm.Update(verifiedMsg{v: intact(entries)})
	wm.Update(wm.worlds()())
	wm.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return wm
}

// typed presses each key and runs the command of the last one, so that a
// change reaches the source.
func (wm *worldsModel) typed(keys ...string) {
	for _, k := range keys {
		_, cmd := wm.Update(keyMsg(k))
		if cmd == nil {
			continue
		}
		if msg, ok := cmd().(vmChangedMsg); ok {
			wm.Update(msg)
		}
	}
}

func letters(s string) []string { return strings.Split(s, "") }

// want fails if the screen does not hold a text.
func (wm *worldsModel) want(t *testing.T, texts ...string) {
	t.Helper()
	s := screen(wm.Model)
	for _, w := range texts {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in\n%s", w, s)
		}
	}
}

// T57 (step 2 and 7), F29: the tab shows each world with its state and
// environments, and the VMs of the selected world. A waiting VM is named in
// the tab of each view.
func TestWorldsTab(t *testing.T) {
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		wm := newWorldsModel(t, size[0], size[1])
		wm.want(t, "4 worlds (1 waiting)")
		wm.typed("4")
		wm.want(t, "[4 worlds", "WORLDS", "welt-a", "joined", "dev, test (cmd)", "welt-b", "NOT JOINED", "VMS of welt-a",
			"WAITING", "nBeispiel2CNTRL", "vm-neu", "(claimed)", "admitted", "nBeispiel1CNTRL", "vm-beispiel", "beispielprojekt", "REJECTED", "nBeispiel3CNTRL", "vm-fremd")
		checkSize(t, screen(wm.Model), size[0], size[1])
		wm.typed("right")
		wm.want(t, "VMS of welt-b", "no VM", "The world has no state.", "dev, prod (cmd)")
	}
}

// F29: without a world in the configuration, the view has no tab for it.
func TestNoWorldsTab(t *testing.T) {
	m := newModel(demo(t), intact(demo(t)), 100, 30, auditstats.Range30Days)
	press(m, "4")
	if s := screen(m); strings.Contains(s, "worlds") || !strings.Contains(s, "[1 overview]") {
		t.Errorf("screen:\n%s", s)
	}
	press(m, "shift+tab")
	if m.view != viewSessions {
		t.Errorf("view = %d, want the sessions", m.view)
	}
}

// T57 (step 7), D87: the dialog separates the facts from the name that the
// node claims. No single key admits a VM: the human types the name and
// selects the project first.
func TestAdmitDialog(t *testing.T) {
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		wm := newWorldsModel(t, size[0], size[1])
		wm.typed("4", "enter")
		wm.want(t, "ADMIT A VM", "VERIFIED", "welt-a", "nBeispiel2CNTRL", "tag:agent", "CLAIMED BY THE NODE, NOT VERIFIED", "vm-neu", "ctrl+s locked", "admin console")
		checkSize(t, screen(wm.Model), size[0], size[1])
		wm.typed("enter", "ctrl+s", "y")
		wm.typed("ctrl+s")
		if len(wm.changes) != 0 {
			t.Fatalf("a change without a project: %+v", wm.changes)
		}
		wm.typed("backspace")
		wm.typed(letters("vm-neu")...)
		wm.typed("down", "down", "up")
		wm.want(t, "(•) beispielprojekt", "( ) anderesprojekt", "ctrl+s admit")
		wm.typed("ctrl+s")
		want := []VMChange{{Action: VMAdmit, World: "welt-a", NodeID: "nBeispiel2CNTRL", Name: "vm-neu", Project: "beispielprojekt"}}
		if !reflect.DeepEqual(wm.changes, want) {
			t.Errorf("changes = %+v, want %+v", wm.changes, want)
		}
		if wm.form != nil {
			t.Error("the dialog is open after the admission")
		}
		wm.want(t, "vm-neu is admitted")
	}
}

// F29: the keys of the view have no effect in the dialog, and esc closes it
// without a change.
func TestAdmitDialogCancel(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("4", "enter", "q", "1", "?")
	if wm.form == nil || wm.form.name != "q1?" {
		t.Fatalf("form = %+v; want the dialog with the text", wm.form)
	}
	wm.typed("esc")
	if wm.form != nil || len(wm.changes) != 0 {
		t.Errorf("form = %+v, changes = %+v", wm.form, wm.changes)
	}
}

// T57 (step 7), F29: the form shows each change before the human saves it.
func TestUpdateForm(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("4", "down", "enter")
	wm.want(t, "VM vm-beispiel", "nBeispiel1CNTRL", "CHANGES", "none")
	wm.typed("ctrl+s")
	if len(wm.changes) != 0 {
		t.Fatalf("a save without a change: %+v", wm.changes)
	}
	wm.typed("2", "down")
	wm.want(t, "name: vm-beispiel → vm-beispiel2", "project: beispielprojekt → anderesprojekt", "ends the sessions")
	wm.err = errors.New("the configuration file changed since the daemon read it")
	wm.typed("ctrl+s")
	wm.want(t, "the configuration file changed since the daemon read it")
	if wm.form == nil {
		t.Fatal("the form closed after an error")
	}
	wm.err = nil
	wm.typed("ctrl+s")
	want := VMChange{Action: VMUpdate, World: "welt-a", NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel2", Project: "anderesprojekt"}
	if len(wm.changes) != 2 || wm.changes[1] != want || wm.form != nil {
		t.Errorf("changes = %+v, form = %+v", wm.changes, wm.form)
	}
}

// T57 (step 7), F29: the removal names its effect and needs the name of the
// VM.
func TestRemoveForm(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("4", "down", "enter", "ctrl+d")
	wm.want(t, "REMOVE vm-beispiel", "ends the sessions", "admin console", "Type the name")
	wm.typed("enter")
	wm.typed(letters("vm-beispie")...)
	wm.typed("enter", "ctrl+s")
	if len(wm.changes) != 0 {
		t.Fatalf("a removal without the whole name: %+v", wm.changes)
	}
	wm.typed("l", "ctrl+s")
	want := []VMChange{{Action: VMRemove, World: "welt-a", NodeID: "nBeispiel1CNTRL"}}
	if !reflect.DeepEqual(wm.changes, want) {
		t.Errorf("changes = %+v, want %+v", wm.changes, want)
	}
}

// F29: an error of the daemon is on the tab; the old list does not stay.
func TestWorldsError(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("4")
	wm.Update(worldsMsg{err: errors.New("no daemon\x1b[31m")})
	wm.want(t, "daemon does not answer")
	if s := screen(wm.Model); strings.Contains(s, "vm-beispiel ") || strings.Contains(s, "\x1b[31m") {
		t.Errorf("screen:\n%s", s)
	}
}

// D139, F29: the human discards a waiting VM from its dialog. One key is
// not enough, and esc leaves the VM as it is.
func TestDiscardForm(t *testing.T) {
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		wm := newWorldsModel(t, size[0], size[1])
		wm.typed("4", "enter")
		wm.want(t, "reject the VM")
		wm.typed("ctrl+d")
		wm.want(t, "REJECT A VM", "welt-a", "nBeispiel2CNTRL", "24 hours", "ctrl+s reject")
		checkSize(t, screen(wm.Model), size[0], size[1])
		if len(wm.changes) != 0 {
			t.Fatalf("a discard after one key: %+v", wm.changes)
		}
		wm.typed("esc")
		if wm.form != nil || len(wm.changes) != 0 {
			t.Fatalf("after esc: form = %+v, changes = %+v", wm.form, wm.changes)
		}
		wm.typed("enter", "ctrl+d", "x", "enter")
		if len(wm.changes) != 0 {
			t.Fatalf("a discard without ctrl+s: %+v", wm.changes)
		}
		wm.typed("ctrl+s")
		want := []VMChange{{Action: VMDiscard, World: "welt-a", NodeID: "nBeispiel2CNTRL"}}
		if !reflect.DeepEqual(wm.changes, want) || wm.form != nil {
			t.Errorf("changes = %+v, want %+v; form = %+v", wm.changes, want, wm.form)
		}
		wm.want(t, "nBeispiel2CNTRL is rejected in welt-a")
	}
}

// D139: a rejected VM stays on the tab with the end of the rejection, and
// the human can still admit it. A second discard has no effect.
func TestAdmitRejectedVM(t *testing.T) {
	wm := newWorldsModel(t, 100, 30)
	wm.typed("4", "down", "down", "enter")
	wm.want(t, "ADMIT A VM", "nBeispiel3CNTRL", "Rejected until", "CLAIMED BY THE NODE, NOT VERIFIED", "vm-fremd")
	if s := screen(wm.Model); strings.Contains(s, "reject the VM") {
		t.Errorf("the dialog offers a second discard:\n%s", s)
	}
	wm.typed("ctrl+d")
	wm.typed(letters("vm-drei")...)
	wm.typed("down", "ctrl+s")
	want := []VMChange{{Action: VMAdmit, World: "welt-a", NodeID: "nBeispiel3CNTRL", Name: "vm-drei", Project: "beispielprojekt"}}
	if !reflect.DeepEqual(wm.changes, want) {
		t.Errorf("changes = %+v, want %+v", wm.changes, want)
	}
}
