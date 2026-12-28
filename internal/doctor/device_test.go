package doctor

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
)

// F33, D105: the doctor has one line for the node of the approval, and none
// without the section in the configuration.
func TestDeviceCheck(t *testing.T) {
	on := &config.Config{DeviceApproval: &config.DeviceApproval{Port: 8439}}
	untagged := &config.Config{DeviceApproval: &config.DeviceApproval{Port: 8439, NodeOwner: config.NodeOwnerUser}}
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
		// T95 (step 5)
		{"joined with the tag", on, &protocol.WorldStatus{State: protocol.WorldJoined, Owner: "tag"}, true, "joined, node with tag:a38-host; devices"},
		{"joined without a tag", untagged, &protocol.WorldStatus{State: protocol.WorldJoined, Owner: "user"}, true, "joined, node of the user without a tag; devices"},
		{"not joined, key with the tag", on, &protocol.WorldStatus{State: protocol.WorldNotJoined}, false, "auth key for one use with tag:a38-host"},
		{"not joined, key without a tag", untagged, &protocol.WorldStatus{State: protocol.WorldNotJoined}, false, "auth key for one use without a tag"},
		{"old configuration in the daemon", untagged, &protocol.WorldStatus{State: protocol.WorldJoined, Owner: "tag"}, false, "restart the daemon"},
		{"unknown to the daemon", on, nil, false, "restart the daemon"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := deviceCheck{env: auditEnv{}}.Run(context.Background(), &State{Config: tt.cfg, Status: &protocol.StatusResult{DeviceNode: tt.node}})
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

// auditEnv is a system with the entries of an audit log.
type auditEnv struct {
	SystemEnv
	entries []audit.Entry
	err     error
}

func (e auditEnv) DeviceEvents(context.Context, string) ([]audit.Entry, error) {
	return e.entries, e.err
}

// RI24: a device of the configuration without a confirmation in the audit log
// is a finding. A process of the user can write the entry into the file.
func TestDeviceCheckConfirmation(t *testing.T) {
	known := config.Device{Name: "geraet-a", Key: []byte("a"), PlainKey: []byte("b"), ConfirmedWith: config.ConfirmedTouchID}
	foreign := config.Device{Name: "geraet-b", Key: []byte("c"), PlainKey: []byte("d"), ConfirmedWith: config.ConfirmedTouchID}
	test := config.Device{Name: "geraet-c", Key: []byte("e"), PlainKey: []byte("f"), ConfirmedWith: config.ConfirmedNone}
	var confirmed audit.Entry
	confirmed.Type, confirmed.Result.Detail = audit.EventDeviceConfirmed, "confirmed with touch_id"
	confirmed.Device = &audit.Device{KeyFingerprint: device.DeviceFingerprint(known.Key, known.PlainKey)}
	for _, tt := range []struct {
		name    string
		devices []config.Device
		env     auditEnv
		want    string // empty: no finding
	}{
		{"confirmed", []config.Device{known}, auditEnv{entries: []audit.Entry{confirmed}}, ""},
		{"with the fake backend", []config.Device{test}, auditEnv{}, ""},
		{"not confirmed", []config.Device{known, foreign}, auditEnv{entries: []audit.Entry{confirmed}}, "geraet-b"},
		// The check of the audit file reports a log that nobody can read.
		{"no audit log", []config.Device{known}, auditEnv{err: errors.New("test")}, ""},
	} {
		st := &State{Config: &config.Config{DeviceApproval: &config.DeviceApproval{Devices: tt.devices}},
			Status: &protocol.StatusResult{DeviceNode: &protocol.WorldStatus{State: protocol.WorldJoined}}}
		got := deviceCheck{env: tt.env}.Run(context.Background(), st)
		if tt.want == "" {
			if len(got) != 1 || !got[0].OK {
				t.Errorf("%s: %+v, want one line without a finding", tt.name, got)
			}
			continue
		}
		if len(got) != 2 || !got[0].OK || got[1].OK || !strings.Contains(got[1].Finding, tt.want) || strings.Contains(got[1].Finding, "geraet-a") ||
			!strings.Contains(got[1].NextStep, "a38 device remove") {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
}
