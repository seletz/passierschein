package tui

import (
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/session"
)

// D90: the search finds an entry by its world and by its VM.
func TestSearchFindsVM(t *testing.T) {
	e := audit.Entry{Seq: 1, Event: audit.Event{Type: audit.EventRequest, Verified: session.Facts{SessionID: "s-1",
		Origin: session.OriginVM, World: "welt-a", NodeID: "nBeispiel1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent"}}}}
	for _, q := range []string{"welt-a", "vm-beispiel", strings.ToLower("nBeispiel1CNTRL")} {
		if !matchText(e, q) {
			t.Errorf("the search for %q finds nothing", q)
		}
	}
}

// T59, D90: the detail pane names the way, the world, the VM, the node ID
// and the tags. It shows no user and no process: the daemon does not know
// them in a VM.
func TestVMInDetail(t *testing.T) {
	e := execEntries()[0]
	e.Verified = session.Facts{SessionID: "s-1", Origin: session.OriginVM, Project: "beispielprojekt", World: "welt-a",
		NodeID: "nBeispiel1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent", "tag:beispiel"}}
	entries := []audit.Entry{e}
	m := newModel(entries, intact(entries), 100, 60, auditstats.Range30Days)
	m.Update(keyMsg("2"))
	m.Update(keyMsg("enter"))
	s := screen(m)
	for _, want := range []string{"Origin       vm, way tailnet", "World        welt-a", "VM           vm-beispiel", "Node ID      nBeispiel1CNTRL", "Tags         tag:agent, tag:beispiel"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in detail:\n%s", want, s)
		}
	}
	if strings.Contains(s, "user 0") {
		t.Errorf("the detail shows an unknown user:\n%s", s)
	}
}
