package doctor

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
)

// F29: the doctor has one line for each world: the state of the node, the
// number of the VMs and the environments. A waiting VM is a note. A world
// that is not joined is a finding with the next step.
func TestWorldCheck(t *testing.T) {
	cfg := &config.Config{Worlds: []config.World{{Name: "welt-a", Environments: []config.Environment{config.EnvDev, config.EnvTest}}}}
	vms := []protocol.WorldVMs{{World: "welt-a", Admitted: []protocol.AdmittedVM{{NodeID: "nBeispiel1CNTRL"}}}}
	waiting := []protocol.WorldVMs{{World: "welt-a", Waiting: []protocol.WaitingVM{{NodeID: "nBeispiel2CNTRL"}}}}
	for _, tt := range []struct {
		name   string
		status []protocol.WorldStatus
		vms    []protocol.WorldVMs
		err    error
		ok     bool
		note   bool
		want   []string
	}{
		{"joined", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldJoined, Address: "100.64.0.1", Port: 8438}}, vms, nil, true, false,
			[]string{"joined, 100.64.0.1:8438", "1 VM admitted", "environments dev, test"}},
		{"waiting VM", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldJoined}}, waiting, nil, true, true, []string{"0 VMs admitted, 1 waiting", "a38 world vms"}},
		{"starting", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldStarting}}, vms, nil, true, true, []string{"starting"}},
		{"not joined", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldNotJoined, Reason: "No state."}}, vms, nil, false, false, []string{"not joined", "No state.", "a38 world join welt-a"}},
		{"error", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldError, Reason: "The node did not start."}}, vms, nil, false, false, []string{"The node did not start.", "log of the daemon"}},
		{"unknown to the daemon", nil, nil, nil, false, false, []string{"does not know the world", "restart the daemon"}},
		{"no list", []protocol.WorldStatus{{Name: "welt-a", State: protocol.WorldJoined}}, nil, errors.New("timeout"), true, true, []string{"VMs unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := worldCheck{func(context.Context, string) ([]protocol.WorldVMs, error) { return tt.vms, tt.err }}
			got := c.Run(context.Background(), &State{Config: cfg, Status: &protocol.StatusResult{Worlds: tt.status}})
			if len(got) != 1 || got[0].Check != "world welt-a" || got[0].OK != tt.ok || got[0].Note != tt.note {
				t.Fatalf("results = %+v", got)
			}
			text := strings.Join([]string{got[0].Detail, got[0].Finding, got[0].Cause, got[0].NextStep}, " | ")
			for _, w := range tt.want {
				if !strings.Contains(text, w) {
					t.Errorf("no %q in %q", w, text)
				}
			}
		})
	}
	c := worldCheck{func(context.Context, string) ([]protocol.WorldVMs, error) {
		t.Error("asked the daemon")
		return nil, nil
	}}
	if got := c.Run(context.Background(), &State{Config: &config.Config{}, Status: &protocol.StatusResult{}}); len(got) != 0 {
		t.Errorf("results without a world = %+v", got)
	}
}
