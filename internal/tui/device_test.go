package tui

import (
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
)

// D119, UC24: the detail of an entry names the place of the decision and the
// device, and the search finds the device.
func TestDeviceInDetail(t *testing.T) {
	e := execEntries()[0]
	e.Device = &audit.Device{DecidedVia: audit.DecidedDevice, Name: "geraet-beispiel", NodeID: "nBeispiel1CNTRL", KeyFingerprint: "00ff", Binding: "{}", Signature: []byte{1}, NoticeSentAt: 1765962000e9}
	mac := execEntries()[0]
	mac.Device = &audit.Device{DecidedVia: audit.DecidedMac}
	for _, tt := range []struct {
		entry audit.Entry
		want  []string
	}{
		{e, []string{"Decided on   a device", "Device       geraet-beispiel", "Node ID      nBeispiel1CNTRL", "Fingerprint  00ff", "Notice sent  2025-12-17"}},
		{mac, []string{"Decided on   the Mac"}},
	} {
		entries := []audit.Entry{tt.entry}
		m := newModel(entries, intact(entries), 100, 60, auditstats.Range30Days)
		m.Update(keyMsg("2"))
		m.Update(keyMsg("enter"))
		s := screen(m)
		for _, want := range tt.want {
			if !strings.Contains(s, want) {
				t.Errorf("no %q in detail:\n%s", want, s)
			}
		}
	}
	if !matchText(e, "GERAET-beispiel") || matchText(mac, "geraet-beispiel") {
		t.Error("the search does not find the device")
	}
}
