//go:build darwin

package main

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tui"
)

// T57 (step 7), F29: a38 tui gets the worlds from the daemon and gives a
// change to it. The change is in the configuration, and a refusal of the
// daemon reaches the human.
func TestTUIWorlds(t *testing.T) {
	w := newTwoWorlds(t)
	ctx := context.Background()
	vm := w.nets["welt-a"].Node(t, "vm-neu", "tag:agent")
	id := nodeID(t, vm)
	if _, err := w.request(t, vm, w.address["welt-a"], "beispiel"); protocol.CodeOf(err) != protocol.CodePeerRejected {
		t.Fatalf("error = %v, want peer_rejected", err)
	}
	af := auditFlags{configPath: w.config}
	worlds, change := af.worldsSource()
	if worlds == nil || change == nil {
		t.Fatal("no source for the worlds")
	}
	got, err := worlds(ctx)
	if err != nil || len(got) != 2 {
		t.Fatalf("worlds = %+v, %v", got, err)
	}
	a := got[0]
	if a.Name != "welt-a" || a.State != protocol.WorldJoined || a.Address != w.address["welt-a"] ||
		!reflect.DeepEqual(a.Environments, []string{"dev"}) || !reflect.DeepEqual(a.Projects, []string{"beispielprojekt"}) ||
		len(a.Waiting) != 1 || a.Waiting[0].NodeID != id || len(a.Admitted) != 1 || a.Admitted[0].Name != "vm-beispiel" {
		t.Errorf("welt-a = %+v", a)
	}
	if _, err := change(ctx, tui.VMChange{Action: tui.VMDiscard, World: "welt-a", NodeID: id}); err != nil {
		t.Fatal(err)
	}
	if got, err = worlds(ctx); err != nil || len(got[0].Waiting) != 0 || len(got[0].Rejected) != 1 ||
		got[0].Rejected[0].NodeID != id || got[0].Rejected[0].Until.IsZero() {
		t.Errorf("after the discard: %+v, %v", got, err)
	}
	c := tui.VMChange{Action: tui.VMAdmit, World: "welt-a", NodeID: id, Name: "vm-neu", Project: "fremdprojekt"}
	if _, err := change(ctx, c); err == nil || !strings.Contains(err.Error(), "project") {
		t.Errorf("error = %v, want a refusal of the project", err)
	}
	c.Project = "beispielprojekt"
	if _, err := change(ctx, c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.file(t), id) {
		t.Error("the configuration does not hold the VM")
	}
	if _, err := w.request(t, vm, w.address["welt-a"], "beispiel"); err != nil {
		t.Errorf("the admitted VM got no value: %v", err)
	}
	if n, err := change(ctx, tui.VMChange{Action: tui.VMRemove, World: "welt-a", NodeID: id}); err != nil || n != 1 {
		t.Errorf("removal = %d, %v; want 1 ended session", n, err)
	}
}

// F29: without a world, a38 tui has no source for the tab.
func TestTUIWithoutWorlds(t *testing.T) {
	path, _, _ := writeConfig(t)
	if worlds, change := (&auditFlags{configPath: path}).worldsSource(); worlds != nil || change != nil {
		t.Error("a source without a world")
	}
}
