package doctor

import (
	"context"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
)

// F33, D105: the doctor has one line for the node of the approval, and none
// without the section in the configuration.
func TestDeviceCheck(t *testing.T) {
	on := &config.Config{DeviceApproval: &config.DeviceApproval{Port: 8439}}
	many := &config.Config{DeviceApproval: &config.DeviceApproval{Devices: []config.Device{{Name: "g1"}, {Name: "g2"}, {Name: "g3"}, {Name: "g4"}}}}
	for _, tt := range []struct {
		name string
		cfg  *config.Config
		node *protocol.WorldStatus
		ok   bool
		want string // empty: no line
	}{
		{"off", &config.Config{}, nil, false, ""},
		{"joined", on, &protocol.WorldStatus{State: protocol.WorldJoined, Address: "100.64.0.2", Port: 8439}, true, "joined, 100.64.0.2:8439; devices 0 (enrol one: a38 device enrol)"},
		{"with devices", many, &protocol.WorldStatus{State: protocol.WorldJoined}, true, "joined; devices 4 (g1, g2, g3, …)"},
		{"starting", on, &protocol.WorldStatus{State: protocol.WorldStarting}, true, "starting"},
		{"not joined", on, &protocol.WorldStatus{State: protocol.WorldNotJoined}, false, "a38 device join"},
		{"error", on, &protocol.WorldStatus{State: protocol.WorldError, Reason: "The node did not start."}, false, "The node did not start."},
		{"unknown to the daemon", on, nil, false, "restart the daemon"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := deviceCheck{}.Run(context.Background(), &State{Config: tt.cfg, Status: &protocol.StatusResult{DeviceNode: tt.node}})
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("results = %+v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].OK != tt.ok {
				t.Fatalf("results = %+v", got)
			}
			text := strings.Join([]string{got[0].Detail, got[0].Finding, got[0].Cause, got[0].NextStep}, " | ")
			if !strings.Contains(text, tt.want) {
				t.Errorf("no %q in %q", tt.want, text)
			}
		})
	}
}
