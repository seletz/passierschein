package auditstats

import (
	"testing"

	"github.com/seletz/passierschein/internal/audit"
)

// RI24, D120: only a confirmation in the audit log proves the enrolment. It
// counts for one key, for one way and until the removal.
func TestDeviceConfirmed(t *testing.T) {
	entry := func(kind audit.EventType, fp, detail string) audit.Entry {
		var e audit.Entry
		e.Type, e.Device, e.Result.Detail = kind, &audit.Device{KeyFingerprint: fp}, detail
		return e
	}
	confirmed := entry(audit.EventDeviceConfirmed, "a", "confirmed with touch_id")
	removed := entry(audit.EventDeviceRemoved, "a", "")
	for _, tt := range []struct {
		name    string
		entries []audit.Entry
		want    bool
	}{
		{"empty log", nil, false},
		{"confirmed", []audit.Entry{confirmed, {}, entry(audit.EventDecision, "a", "")}, true},
		{"another device", []audit.Entry{entry(audit.EventDeviceConfirmed, "b", "confirmed with touch_id")}, false},
		{"only registered", []audit.Entry{entry(audit.EventDeviceRegistered, "a", "")}, false},
		{"confirmed another way", []audit.Entry{entry(audit.EventDeviceConfirmed, "a", "confirmed with none")}, false},
		{"removed later", []audit.Entry{confirmed, removed}, false},
		{"another device removed later", []audit.Entry{confirmed, entry(audit.EventDeviceRemoved, "b", "")}, true},
		{"enrolled again", []audit.Entry{confirmed, removed, confirmed}, true},
	} {
		if got := DeviceConfirmed(tt.entries, "a", "touch_id"); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
